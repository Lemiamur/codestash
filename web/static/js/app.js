// --- API Client ---
const api = {
    _getHeaders: () => {
        const headers = { 'Content-Type': 'application/json' };
        const token = localStorage.getItem('authToken');
        if (token) {
            headers['Authorization'] = `Bearer ${token}`;
        }
        return headers;
    },
    _handleResponse: async (response) => {
        if (!response.ok) {
            const error = await response.json().catch(() => ({ error: 'Произошла неизвестная ошибка' }));
            throw new Error(error.error || response.statusText);
        }
        const text = await response.text();
        return text ? JSON.parse(text) : {};
    },
    get: async function(endpoint) {
        const response = await fetch(`/api${endpoint}`, { method: 'GET', headers: this._getHeaders() });
        return this._handleResponse(response);
    },
    post: async function(endpoint, body) {
        const response = await fetch(`/api${endpoint}`, { method: 'POST', headers: this._getHeaders(), body: JSON.stringify(body) });
        return this._handleResponse(response);
    },
    put: async function(endpoint, body) {
        const response = await fetch(`/api${endpoint}`, { method: 'PUT', headers: this._getHeaders(), body: JSON.stringify(body) });
        return this._handleResponse(response);
    },
    delete: async function(endpoint) {
        const response = await fetch(`/api${endpoint}`, { method: 'DELETE', headers: this._getHeaders() });
        return this._handleResponse(response);
    },
};

// --- Application Logic ---
document.addEventListener("DOMContentLoaded", () => {
    const app = document.getElementById("app");

    const state = {
        token: localStorage.getItem("authToken"),
        user: JSON.parse(localStorage.getItem("user")), // user: { username, role }
    };

    const navigateTo = (url) => {
        history.pushState(null, null, url);
        router();
    };

    const pathToRegex = path => new RegExp("^" + path.replace(/\//g, "\\/").replace(/:\w+/g, "(.+)") + "$");

    const getParams = match => {
        const values = match.result.slice(1);
        const keys = Array.from(match.route.path.matchAll(/:(\w+)/g)).map(result => result[1]);
        return Object.fromEntries(keys.map((key, i) => [key, values[i]]));
    };

    const router = async () => {
        // Определяем маршруты в порядке от наиболее специфичных к наиболее общим
        const userRoutes = [
            { path: "/dashboard", view: DashboardPage },
            { path: "/snippet/new", view: SnippetFormPage },
            { path: "/snippet/edit/:id", view: SnippetFormPage },
        ];
        const adminRoutes = [ { path: "/admin", view: AdminPage } ];
        const supportRoutes = [ { path: "/support", view: SupportPage } ];
        const ownerRoutes = [ { path: "/owner", view: OwnerPage } ];

        // Публичные маршруты, особенно с параметрами, должны идти последними
        const publicRoutes = [
            { path: "/", view: HomePage },
            { path: "/login", view: LoginPage },
            { path: "/register", view: RegisterPage },
            { path: "/snippet/:id", view: SnippetDetailPage }, // Самый общий маршрут, проверяется в последнюю очередь
        ];

        let availableRoutes = [];

        // Сначала добавляем маршруты для аутентифицированных пользователей
        if (state.token) {
            availableRoutes.push(...userRoutes);
            if (state.user?.role === 'owner') {
                availableRoutes.push(...adminRoutes, ...supportRoutes, ...ownerRoutes);
            } else if (state.user?.role === 'admin') {
                availableRoutes.push(...adminRoutes);
            } else if (state.user?.role === 'support_engineer') {
                availableRoutes.push(...supportRoutes);
            }
        }
        
        // В конце добавляем публичные маршруты
        availableRoutes.push(...publicRoutes);
        
        const potentialMatches = availableRoutes.map(route => ({
            route: route,
            result: location.pathname.match(pathToRegex(route.path))
        }));

        let match = potentialMatches.find(potentialMatch => potentialMatch.result !== null);

        if (!match) {
            // Четко определенный fallback для несуществующих страниц
            match = { route: { path: "/", view: HomePage }, result: [location.pathname] };
            navigateTo("/");
        }

        const view = new match.route.view(getParams(match));
        app.innerHTML = `<main class="main-content">${await view.render()}</main>`;
        if (view.afterRender) await view.afterRender();
    };

    window.addEventListener("popstate", router);
    
    document.body.addEventListener('click', e => {
        const link = e.target.closest("[data-link]");
        if (link) {
            e.preventDefault();
            navigateTo(link.getAttribute("href"));
        }
    });

    const renderHeader = () => {
        let header = document.querySelector('.header');
        if (!header) {
            header = document.createElement('header');
            header.className = 'header';
            document.body.prepend(header);
        }

        let navLinks = '';
        if (state.token && state.user) {
            navLinks += `<a href="/dashboard" data-link>Привет, ${state.user.username}</a>`;
            if (state.user.role === 'owner') {
                 navLinks += `<a href="/owner" data-link>Аналитика</a>`;
                 navLinks += `<a href="/admin" data-link>Админ</a>`;
            } else if (state.user.role === 'admin') {
                navLinks += `<a href="/admin" data-link>Админ-панель</a>`;
            }
            navLinks += `<a href="/snippet/new" class="btn-primary" data-link>Создать сниппет</a>
                         <button id="logout-btn">Выйти</button>`;
        } else {
            navLinks = `<a href="/login" data-link>Войти</a>
                        <a href="/register" class="btn-primary" data-link>Регистрация</a>`;
        }

        header.innerHTML = `
            <div class="container header-content">
                <a href="/" class="logo" data-link>Code<span>Stash</span></a>
                <nav class="nav">${navLinks}</nav>
            </div>
        `;
        
        const logoutBtn = header.querySelector('#logout-btn');
        if (logoutBtn) {
            logoutBtn.addEventListener('click', (e) => {
                e.preventDefault();
                localStorage.removeItem("authToken");
                localStorage.removeItem("user");
                state.token = null;
                state.user = null;
                renderHeader();
                navigateTo("/");
            });
        }
    };

    class AbstractView {
        constructor(params) { this.params = params; }
        setTitle(title) { document.title = title; }
        async render() { return ""; }
        async afterRender() {}
        showLoading(selector) {
            document.querySelector(selector).innerHTML = `<div class="loader-container"><div class="loader"></div></div>`;
        }
        showMessage(selector, message, isError = true) {
             document.querySelector(selector).innerHTML = `<p class="message ${isError ? 'message-error' : 'message-success'}">${message}</p>`;
        }
    }

    class HomePage extends AbstractView {
        constructor(params) { super(params); this.setTitle("CodeStash - Главная"); this.snippets = []; }
        async render() {
            return `
                <div class="container">
                    <div class="page-header">
                        <h1>Публичные сниппеты</h1>
                        <form id="search-form" class="search-form">
                            <input type="text" name="query" placeholder="Название, код...">
                            <input type="text" name="language" placeholder="Язык...">
                            <input type="text" name="tag" placeholder="Тег...">
                            <button type="submit">Найти</button>
                        </form>
                    </div>
                    <div id="snippets-grid" class="snippets-grid"></div>
                </div>`;
        }
        async afterRender() {
            this.showLoading('#snippets-grid');
            try {
                this.snippets = await api.get('/snippets') || [];
                this.renderSnippets(this.snippets);
            } catch (error) {
                this.showMessage('#snippets-grid', 'Не удалось загрузить сниппеты.');
            }
            
            document.getElementById('search-form').addEventListener('submit', async (e) => {
                e.preventDefault();
                this.showLoading('#snippets-grid');
                const formData = new FormData(e.target);
                const query = `query=${formData.get('query')}&language=${formData.get('language')}&tag=${formData.get('tag')}`;
                try {
                    const results = await api.get(`/snippets/search?${query}`);
                    this.renderSnippets(results);
                } catch(error) {
                    this.showMessage('#snippets-grid', 'Ошибка при поиске.');
                }
            });
        }
        renderSnippets(snippets) {
            const grid = document.getElementById('snippets-grid');
            if (!snippets || snippets.length === 0) {
                grid.innerHTML = `<p>Сниппеты не найдены.</p>`;
                return;
            }
            grid.innerHTML = snippets.map(s => {
                const tagsHTML = s.tags && s.tags.length > 0
                    ? `<div class="card-tags">${s.tags.map(t => `<span class="tag">${t.tagName}</span>`).join('')}</div>`
                    : '';
                return `
                <a href="/snippet/${s.id}" class="snippet-card" data-link>
                    <div class="card-header"><h3>${s.title}</h3><span class="card-lang">${s.language}</span></div>
                    <p class="card-description">${s.description || 'Нет описания'}</p>
                    ${tagsHTML}
                    <div class="card-footer"><span>Автор: ${s.user?.username || 'Неизвестен'}</span></div>
                </a>`
            }).join('');
        }
    }

    class SnippetDetailPage extends AbstractView {
        constructor(params) { super(params); this.setTitle("Просмотр сниппета"); }
        async render() {
            return `<div class="container" id="snippet-detail"></div>`;
        }
        async afterRender() {
            this.showLoading('#snippet-detail');
            try {
                const snippet = await api.get(`/snippets/${this.params.id}`);
                this.setTitle(snippet.title);

                let actionButtons = '';
                if (state.token) {
                    actionButtons += `<button id="add-to-collection-btn" class="btn btn-accent" style="width: auto; margin-top: 1.5rem;">В избранное</button>`;
                }
                if (state.user && (state.user.username === snippet.user.username || ['admin', 'owner'].includes(state.user.role))) {
                     actionButtons += `<a href="/snippet/edit/${snippet.id}" class="btn" style="width: auto; margin-top: 1.5rem; margin-left: 1rem;" data-link>Редактировать</a>`;
                }

                const tagsHTML = snippet.tags && snippet.tags.length > 0
                    ? `<div class="snippet-tags">${snippet.tags.map(t => `<span class="tag">${t.tagName}</span>`).join('')}</div>`
                    : '';

                document.getElementById('snippet-detail').innerHTML = `
                    <div class="snippet-detail-container">
                        <a href="/" class="btn-back" data-link>&larr; Назад к списку</a>
                        <header class="snippet-header">
                            <h1>${snippet.title}</h1>
                            <div class="snippet-meta"><span>Язык: ${snippet.language}</span><span>Автор: ${snippet.user.username}</span></div>
                        </header>
                        ${tagsHTML}
                        <p class="snippet-description">${snippet.description || 'Нет описания.'}</p>
                        <div class="code-container">
                            <button class="copy-btn">Копировать</button>
                            <pre><code class="language-${snippet.language.toLowerCase()}">${escapeHtml(snippet.code)}</code></pre>
                        </div>
                        <div class="action-buttons">${actionButtons}</div>
                    </div>`;

                Prism.highlightAll();

                document.querySelector('.copy-btn').addEventListener('click', e => {
                    navigator.clipboard.writeText(snippet.code);
                    e.target.textContent = 'Скопировано!';
                    setTimeout(() => e.target.textContent = 'Копировать', 2000);
                });

                const addToCollectionBtn = document.getElementById('add-to-collection-btn');
                if (addToCollectionBtn) {
                    addToCollectionBtn.addEventListener('click', async (e) => {
                        try {
                            await api.post(`/collection/${this.params.id}`);
                            e.target.textContent = 'Добавлено!';
                            e.target.disabled = true;
                        } catch (err) {
                            alert("Ошибка при добавлении. Возможно, этот сниппет уже в избранном.");
                        }
                    });
                }
            } catch (error) {
                this.showMessage('#snippet-detail', `Не удалось загрузить сниппет: ${error.message}`);
            }
        }
    }

    class DashboardPage extends AbstractView {
        constructor(params) { super(params); this.setTitle("Личный кабинет"); }
        async render() {
            return `<div class="container dashboard-page" id="dashboard-content"></div>`;
        }
        async afterRender() {
            this.showLoading('#dashboard-content');
            try {
                const [profile, mySnippets, collectionData] = await Promise.all([
                    api.get('/profile'),
                    api.get('/profile/snippets'),
                    api.get('/collection')
                ]);

                document.getElementById('dashboard-content').innerHTML = `
                    <h1>Личный кабинет</h1>
                    <div class="dashboard-grid-profile">
                        <div class="dashboard-card">
                            <h2>Мои последние сниппеты</h2>
                            <div id="user-snippets-list"></div>
                        </div>
                        <div class="dashboard-card">
                            <h2>Избранное</h2>
                            <div id="collection-snippets-list"></div>
                        </div>
                         <div class="dashboard-card profile-card-dashboard">
                            <h2>Профиль</h2>
                            <div class="profile-info">
                                <p><strong>Имя:</strong> ${profile.username}</p>
                                <p><strong>Email:</strong> ${profile.email}</p>
                                <p><strong>Роль:</strong> ${profile.role}</p>
                            </div>
                        </div>
                    </div>`;

                this.renderSnippetsList(mySnippets || [], '#user-snippets-list', true);
                this.renderSnippetsList(collectionData?.Snippets || [], '#collection-snippets-list', false);

            } catch (error) {
                this.showMessage('#dashboard-content', 'Не удалось загрузить данные.');
            }
        }
        renderSnippetsList(snippets, selector, isOwn) {
            const listEl = document.querySelector(selector);
            if (!snippets || snippets.length === 0) {
                listEl.innerHTML = `<p>${isOwn ? 'У вас еще нет сниппетов.' : 'Ваше избранное пусто.'}</p>`;
                return;
            }
            listEl.innerHTML = snippets.map(s => `
                <div class="user-snippet-item">
                    <a href="/snippet/${s.id}" class="user-snippet-info" data-link>${s.title}<span>${s.language}</span></a>
                    <button class="delete-btn" data-id="${s.id}" data-type="${isOwn ? 'snippet' : 'collection'}">Удалить</button>
                </div>`).join('');
            
            listEl.querySelectorAll('.delete-btn').forEach(btn => {
                btn.addEventListener('click', async e => {
                    const id = e.target.dataset.id;
                    const type = e.target.dataset.type;
                    const confirmationText = type === 'snippet' ? 'Вы уверены, что хотите удалить этот сниппет?' : 'Удалить сниппет из избранного?';
                    
                    if (confirm(confirmationText)) {
                        try {
                            if (type === 'snippet') {
                                await api.delete(`/snippets/${id}`);
                            } else {
                                await api.delete(`/collection/${id}`);
                            }
                            router();
                        } catch (err) {
                            alert(`Ошибка удаления: ${err.message}`);
                        }
                    }
                });
            });
        }
    }

    class SnippetFormPage extends AbstractView {
        constructor(params) { 
            super(params); 
            this.isEditMode = !!this.params.id;
            this.setTitle(this.isEditMode ? "Редактирование сниппета" : "Создать новый сниппет");
        }
        async render() {
            return `
                <div class="container snippet-form-page">
                    <div class="form-card">
                        <h2>${this.isEditMode ? "Редактирование сниппета" : "Создать новый сниппет"}</h2>
                        <form id="snippet-form">
                            <div id="form-message"></div>
                            <div class="form-group"><label for="title">Название</label><input type="text" id="title" class="form-control" required></div>
                            <div class="form-group"><label for="language">Язык</label><input type="text" id="language" class="form-control" required></div>
                            <div class="form-group"><label for="tags">Теги (через запятую)</label><input type="text" id="tags" class="form-control"></div>
                            <div class="form-group"><label for="description">Описание</label><textarea id="description" class="form-control" rows="3"></textarea></div>
                            <div class="form-group"><label for="code">Код</label><textarea id="code" class="form-control" rows="10" required></textarea></div>
                            <div class="form-group" style="display: flex; align-items: center;"><input type="checkbox" id="isPublic" checked style="margin-right: 10px;"><label for="isPublic" style="margin-bottom: 0;">Сделать публичным</label></div>
                            <button type="submit" class="btn btn-accent">${this.isEditMode ? "Сохранить изменения" : "Создать"}</button>
                        </form>
                    </div>
                </div>`;
        }
        async afterRender() {
            const form = document.getElementById('snippet-form');
            if (this.isEditMode) {
                try {
                    const snippet = await api.get(`/snippets/${this.params.id}`);
                    form.title.value = snippet.title;
                    form.language.value = snippet.language;
                    form.description.value = snippet.description;
                    form.code.value = snippet.code;
                    form.isPublic.checked = snippet.isPublic;
                    form.tags.value = (snippet.tags || []).map(t => t.tagName).join(', ');
                } catch(error) {
                    this.showMessage('#form-message', 'Не удалось загрузить данные сниппета.');
                }
            }

            form.addEventListener('submit', async e => {
                e.preventDefault();
                const payload = {
                    title: form.title.value,
                    language: form.language.value,
                    description: form.description.value,
                    code: form.code.value,
                    isPublic: form.isPublic.checked,
                    tags: form.tags.value.split(',').map(t => t.trim()).filter(Boolean)
                };
                
                try {
                    let result;
                    if (this.isEditMode) {
                        result = await api.put(`/snippets/${this.params.id}`, payload);
                    } else {
                        result = await api.post('/snippets', payload);
                    }
                    navigateTo(`/snippet/${result.id}`);
                } catch (error) {
                   this.showMessage('#form-message', `Ошибка: ${error.message}`);
                }
            });
        }
    }
    
    class AdminPage extends AbstractView {
        constructor(params) { super(params); this.setTitle("Админ-панель"); }
        async render() {
            return `<div class="container admin-page" id="admin-content"><h1>Админ-панель</h1></div>`;
        }
        async afterRender() {
            this.showLoading('#admin-content');
            try {
                const [users, snippets] = await Promise.all([
                    api.get('/admin/users'),
                    api.get('/admin/snippets')
                ]);

                document.getElementById('admin-content').innerHTML = `
                    <h1>Админ-панель</h1>
                    <div class="admin-grid">
                        <div class="admin-card">
                            <h2>Управление пользователями (${users.length})</h2>
                            <div class="table-container">
                                <table class="admin-table">
                                    <thead><tr><th>ID</th><th>Имя</th><th>Email</th><th>Роль</th><th>Действие</th></tr></thead>
                                    <tbody>${users.map(u => `
                                        <tr>
                                            <td>${u.id}</td><td>${u.username}</td><td>${u.email}</td><td>${u.role}</td>
                                            <td>
                                                ${u.role !== 'owner' ? `<button class="delete-btn user-delete" data-id="${u.id}">Удалить</button>` : '<span>-</span>'}
                                            </td>
                                        </tr>`).join('')}
                                    </tbody>
                                </table>
                            </div>
                        </div>
                        <div class="admin-card">
                            <h2>Все сниппеты (${snippets.length})</h2>
                            <div class="table-container">
                                <table class="admin-table">
                                    <thead><tr><th>ID</th><th>Название</th><th>Автор</th><th>Действие</th></tr></thead>
                                    <tbody>${snippets.map(s => `
                                        <tr>
                                            <td>${s.id}</td>
                                            <td><a href="/snippet/${s.id}" data-link>${s.title}</a></td>
                                            <td>${s.user?.username || 'N/A'}</td>
                                            <td><button class="delete-btn snippet-delete" data-id="${s.id}">Удалить</button></td>
                                        </tr>`).join('')}
                                    </tbody>
                                </table>
                            </div>
                        </div>
                    </div>
                `;

                document.querySelectorAll('.user-delete').forEach(btn => {
                    btn.addEventListener('click', async e => {
                        const userId = e.target.dataset.id;
                        if (confirm(`Вы уверены, что хотите удалить пользователя с ID ${userId}?`)) {
                            try {
                                await api.delete(`/admin/users/${userId}`);
                                router();
                            } catch (err) { alert(`Ошибка: ${err.message}`); }
                        }
                    });
                });
                 document.querySelectorAll('.snippet-delete').forEach(btn => {
                    btn.addEventListener('click', async e => {
                        const snippetId = e.target.dataset.id;
                        if (confirm(`Вы уверены, что хотите удалить сниппет с ID ${snippetId}?`)) {
                            try {
                                await api.delete(`/snippets/${snippetId}`);
                                router();
                            } catch (err) { alert(`Ошибка: ${err.message}`); }
                        }
                    });
                });

            } catch(error) {
                this.showMessage('#admin-content', `Ошибка загрузки данных: ${error.message}`);
            }
        }
    }

    
    class OwnerPage extends AbstractView {
        constructor(params) { super(params); this.setTitle("Аналитика"); }
        async render() {
            return `<div class="container owner-page" id="owner-content"><h1>Аналитика проекта</h1></div>`;
        }
        async afterRender() {
            this.showLoading('#owner-content');
             try {
                const analytics = await api.get('/owner/analytics');
                document.getElementById('owner-content').innerHTML = `
                    <h1>Аналитика проекта</h1>
                    <div class="stats-grid">
                        <div class="stat-card"><h3>Всего пользователей</h3><p>${analytics.totalUsers}</p></div>
                        <div class="stat-card"><h3>Всего сниппетов</h3><p>${analytics.totalSnippets}</p></div>
                    </div>
                    <div class="dashboard-grid">
                        <div class="dashboard-card">
                            <h2>Популярные теги</h2>
                            <ul class="styled-list">${analytics.popularTags.map(t => `<li>${t.tagName} <span>(${t.count})</span></li>`).join('')}</ul>
                        </div>
                        <div class="dashboard-card">
                            <h2>Самые активные пользователи</h2>
                             <ul class="styled-list">${analytics.mostActiveUsers.map(u => `<li>${u.username} <span>(${u.snippetCount})</span></li>`).join('')}</ul>
                        </div>
                    </div>
                `;
             } catch(error) {
                this.showMessage('#owner-content', `Ошибка загрузки аналитики: ${error.message}`);
             }
        }
    }
    
    class SupportPage extends AbstractView {
         constructor(params) { super(params); this.setTitle("Панель поддержки"); }
         async render() { return `<div class="container"><p>Функционал для инженера поддержки в разработке.</p></div>`; }
    }

    class AuthView extends AbstractView {
        async handleAuth(e, authFunction, isRegister = false) {
            e.preventDefault();
            const messageDiv = document.getElementById("auth-message");
            const btn = e.target.querySelector("button");
            messageDiv.innerHTML = "";
            btn.disabled = true;
            btn.textContent = "Загрузка...";
            try {
                const payload = { username: e.target.username.value, password: e.target.password.value };
                if (isRegister) payload.email = e.target.email.value;

                const response = await authFunction(payload);

                if (isRegister) {
                    navigateTo('/login?registered=true');
                } else {
                    state.token = response.token;
                    state.user = { role: response.role, username: payload.username };
                    localStorage.setItem("authToken", state.token);
                    localStorage.setItem("user", JSON.stringify(state.user));
                    renderHeader();
                    navigateTo("/dashboard");
                }
            } catch (error) {
                messageDiv.innerHTML = `<div class="message message-error">${error.message}</div>`;
            } finally {
                btn.disabled = false;
                btn.textContent = isRegister ? "Создать аккаунт" : "Войти";
            }
        }
    }

    class LoginPage extends AuthView {
        constructor(params) { super(params); this.setTitle("Вход"); }
        async render() {
            const showSuccessMessage = location.search.includes('registered=true');
            return `
                <div class="auth-container">
                    <h1>Вход в CodeStash</h1>
                    <form id="login-form">
                        <div id="auth-message">${showSuccessMessage ? '<div class="message message-success">Регистрация успешна! Войдите в аккаунт.</div>' : ''}</div>
                        <div class="form-group"><label for="username">Имя</label><input type="text" name="username" class="form-control" required></div>
                        <div class="form-group"><label for="password">Пароль</label><input type="password" name="password" class="form-control" required></div>
                        <button type="submit" class="btn btn-accent">Войти</button>
                    </form>
                    <p class="form-switch">Нет аккаунта? <a href="/register" data-link>Зарегистрируйтесь</a></p>
                </div>`;
        }
        async afterRender() {
            document.getElementById("login-form").addEventListener("submit", e => this.handleAuth(e, p => api.post('/auth/login', p)));
        }
    }

    class RegisterPage extends AuthView {
        constructor(params) { super(params); this.setTitle("Регистрация"); }
        async render() {
            return `
                <div class="auth-container">
                    <h1>Регистрация</h1>
                    <form id="register-form">
                        <div id="auth-message"></div>
                        <div class="form-group"><label for="username">Имя</label><input type="text" name="username" class="form-control" required></div>
                        <div class="form-group"><label for="email">Email</label><input type="email" name="email" class="form-control" required></div>
                        <div class="form-group"><label for="password">Пароль (мин. 6 символов)</label><input type="password" name="password" class="form-control" required minlength="6"></div>
                        <button type="submit" class="btn btn-accent">Создать аккаунт</button>
                    </form>
                    <p class="form-switch">Уже есть аккаунт? <a href="/login" data-link>Войдите</a></p>
                </div>`;
        }
        async afterRender() {
            document.getElementById("register-form").addEventListener("submit", e => this.handleAuth(e, p => api.post('/auth/register', p), true));
        }
    }
    
    const escapeHtml = (unsafe) => {
        if (!unsafe) return '';
        return unsafe.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;").replace(/'/g, "&#039;");
    }

    renderHeader();
    router();
});