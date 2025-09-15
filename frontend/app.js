document.addEventListener('DOMContentLoaded', () => {
    // --- КОНФИГУРАЦИЯ ---
    const API_BASE_URL = 'http://localhost:8080/api/v1';

    // --- СОСТОЯНИЕ ПРИЛОЖЕНИЯ ---
    const state = {
        // Auth state
        token: null,
        user: null,
        // App state
        allSnippets: [],
        uniqueTags: new Set(),
        selectedTag: null,
    };

    // --- DOM ЭЛЕМЕНТЫ ---
    // Views
    const authView = document.getElementById('auth-view');
    const appView = document.getElementById('app-view');
    const detailView = document.getElementById('detail-view');
    
    // Auth Forms
    const loginForm = document.getElementById('login-form');
    const registerForm = document.getElementById('register-form');
    const showRegisterLink = document.getElementById('show-register');
    const showLoginLink = document.getElementById('show-login');
    const authMessageContainer = document.getElementById('auth-message-container');

    // App Elements
    const userInfoContainer = document.getElementById('user-info-container');
    const sidebarContainer = document.getElementById('sidebar-container');
    const searchInput = document.getElementById('search-input');
    const snippetsGrid = document.getElementById('snippets-grid');
    const messageContainer = document.getElementById('message-container');

    // --- API СЕРВИС ---
    const api = {
        async request(endpoint, options = {}) {
            const headers = { 'Content-Type': 'application/json', ...options.headers };
            if (state.token) {
                headers['Authorization'] = `Bearer ${state.token}`;
            }
            const response = await fetch(`${API_BASE_URL}${endpoint}`, { ...options, headers });
            
            const data = await response.json().catch(() => ({})); // Handle empty responses
            if (!response.ok) {
                throw new Error(data.error || `Ошибка ${response.status}`);
            }
            return data;
        },
        // Auth
        login(username, password) { return this.request('/auth/login', { method: 'POST', body: JSON.stringify({ username, password }) }); },
        register(username, email, password) { return this.request('/auth/register', { method: 'POST', body: JSON.stringify({ username, email, password }) }); },
        // Snippets
        getSnippets() { return this.request('/snippets'); },
        searchSnippets(query) { return this.request(`/search?q=${encodeURIComponent(query)}`); },
        // Tags
        getTags() { return this.request('/tags'); }
    };

    // --- УПРАВЛЕНИЕ СОСТОЯНИЕМ АУТЕНТИФИКАЦИИ ---
    function saveAuthState(token, user) {
        state.token = token;
        state.user = user;
        localStorage.setItem('authToken', token);
        localStorage.setItem('authUser', JSON.stringify(user));
    }

    function clearAuthState() {
        state.token = null;
        state.user = null;
        localStorage.removeItem('authToken');
        localStorage.removeItem('authUser');
    }

    function loadAuthState() {
        const token = localStorage.getItem('authToken');
        const user = JSON.parse(localStorage.getItem('authUser'));
        if (token && user) {
            state.token = token;
            state.user = user;
        }
    }

    // --- ЛОГИКА ОТОБРАЖЕНИЯ ---
    function updateView() {
        if (state.token) {
            authView.classList.add('hidden');
            appView.classList.remove('hidden');
            detailView.classList.add('hidden');
            userInfoContainer.classList.remove('hidden');
            userInfoContainer.innerHTML = `
                <span class="text-gray-400 mr-4">Привет, ${state.user.username}!</span>
                <button id="logout-button" class="bg-red-600 hover:bg-red-700 text-white font-bold py-2 px-4 rounded-lg text-sm transition duration-300">Выйти</button>
            `;
            document.getElementById('logout-button').addEventListener('click', handleLogout);
            loadInitialData();
        } else {
            authView.classList.remove('hidden');
            appView.classList.add('hidden');
            detailView.classList.add('hidden');
            userInfoContainer.classList.add('hidden');
        }
    }
    
    function showAuthMessage(message, isError = false) {
        authMessageContainer.textContent = message;
        authMessageContainer.className = `mt-4 text-center ${isError ? 'text-red-400' : 'text-green-400'}`;
    }

    // --- ЗАГРУЗКА ДАННЫХ ДЛЯ ПРИЛОЖЕНИЯ ---
    async function loadInitialData() {
        messageContainer.innerHTML = createMessage('Загрузка...');
        try {
            const [snippets, tags] = await Promise.all([api.getSnippets(), api.getTags()]);
            state.allSnippets = snippets || [];
            state.uniqueTags = new Set((tags || []).map(t => t.tag_name));
        } catch (error) {
            messageContainer.innerHTML = createMessage('Не удалось загрузить данные', error.message);
        } finally {
            render();
        }
    }
    
    // --- ОБРАБОТЧИКИ СОБЫТИЙ ---
    async function handleLogin(e) {
        e.preventDefault();
        showAuthMessage('Входим...', false);
        const formData = new FormData(loginForm);
        const { username, password } = Object.fromEntries(formData.entries());
        try {
            const data = await api.login(username, password);
            saveAuthState(data.token, data.user);
            updateView();
        } catch (error) {
            showAuthMessage(error.message, true);
        }
    }
    
    async function handleRegister(e) {
        e.preventDefault();
        showAuthMessage('Создаем аккаунт...', false);
        const formData = new FormData(registerForm);
        const { username, email, password } = Object.fromEntries(formData.entries());
        try {
            const data = await api.register(username, email, password);
            showAuthMessage(data.message + " Теперь вы можете войти.", false);
            registerForm.classList.add('hidden');
            loginForm.classList.remove('hidden');
            registerForm.reset();
        } catch (error) {
            showAuthMessage(error.message, true);
        }
    }
    
    function handleLogout() {
        clearAuthState();
        updateView();
    }

    // --- Шаблоны HTML ---
    const createMessage = (text, subtext = '') => `
        <div class="text-center p-10 bg-gray-800 rounded-lg">
            <p class="text-gray-400">${text}</p>
            ${subtext ? `<p class="text-gray-500 text-sm mt-2">${subtext}</p>` : ''}
        </div>`;

    const createTagButton = (tag, isSelected) => `
        <li class="mb-2">
            <button data-tag="${tag || 'all'}" class="tag-button w-full text-left px-3 py-2 rounded-md transition-colors duration-200 capitalize ${isSelected ? 'bg-cyan-600 text-white font-bold' : 'text-gray-300 hover:bg-gray-700'}">
                ${tag ? tag : 'Все теги'}
            </button>
        </li>`;
    
    const createSnippetCard = (snippet) => {
        const languageColors = {
            javascript: 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30',
            python: 'bg-blue-500/20 text-blue-400 border-blue-500/30',
            css: 'bg-indigo-500/20 text-indigo-400 border-indigo-500/30',
            sql: 'bg-pink-500/20 text-pink-400 border-pink-500/30',
            bash: 'bg-green-500/20 text-green-400 border-green-500/30',
            typescript: 'bg-sky-500/20 text-sky-400 border-sky-500/30',
            go: 'bg-sky-500/20 text-sky-400 border-sky-500/30'
        };
        const langColor = languageColors[snippet.language.toLowerCase()] || 'bg-gray-600';
        const tagsHtml = (snippet.tags || []).map(tag => `<span class="bg-gray-700 text-gray-300 text-xs font-medium px-2.5 py-1 rounded-full">#${tag}</span>`).join('');
        return `
        <div data-id="${snippet.snippet_id}" class="snippet-card bg-gray-800 rounded-lg shadow-lg p-5 flex flex-col h-full cursor-pointer transition-transform duration-200 hover:-translate-y-1 hover:shadow-cyan-500/20">
            <div class="flex justify-between items-start mb-3">
                <h3 class="text-xl font-bold text-white pr-2">${snippet.title}</h3>
                <span class="text-xs font-mono px-2 py-1 rounded-full whitespace-nowrap ${langColor}">${snippet.language}</span>
            </div>
            <p class="text-gray-400 text-sm mb-4 flex-grow">${snippet.description}</p>
            <div class="flex flex-wrap gap-2 mt-auto">${tagsHtml}</div>
        </div>`;
    };

    const escapeHtml = (unsafe) => unsafe.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;").replace(/'/g, "&#039;");

    const createSnippetDetail = (snippet) => `
        <div class="max-w-4xl mx-auto animate-fade-in">
            <button id="back-button" class="flex items-center gap-2 mb-6 text-cyan-500 hover:text-cyan-400 transition-colors">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" /></svg>
                Назад к списку
            </button>
            <div class="bg-gray-800 rounded-lg shadow-lg p-6 md:p-8">
                <h1 class="text-3xl font-bold text-white mb-2">${snippet.title}</h1>
                <p class="text-gray-400 mb-6">${snippet.description}</p>
                <div class="relative">
                    <button id="copy-button" class="absolute top-4 right-3 bg-gray-700 hover:bg-cyan-600 text-white p-2 rounded-md transition-colors duration-200 flex items-center gap-2 z-10 text-sm">
                        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" /></svg>
                        <span id="copy-button-text">Копировать код</span>
                    </button>
                    <pre class="line-numbers rounded-lg" style="max-height: 60vh; overflow: auto;"><code class="language-${snippet.language}">${escapeHtml(snippet.code)}</code></pre>
                </div>
            </div>
        </div>`;
        
    // --- ФУНКЦИИ ОТРИСОВКИ ---
    function render() {
        renderTags();
        renderSnippets();
    }

    function renderTags() {
        const sortedTags = Array.from(state.uniqueTags).sort();
        const tagsHtml = [
            createTagButton(null, state.selectedTag === null),
            ...sortedTags.map(tag => createTagButton(tag, state.selectedTag === tag))
        ].join('');
        sidebarContainer.innerHTML = `<div class="bg-gray-800 p-4 rounded-lg shadow-lg sticky top-8"><h3 class="text-lg font-semibold text-white mb-4 border-b border-gray-700 pb-2">Фильтр по тегам</h3><ul>${tagsHtml}</ul></div>`;
    }

    function renderSnippets() {
        const snippetsToRender = state.allSnippets.filter(snippet => 
            state.selectedTag === null || (snippet.tags && snippet.tags.includes(state.selectedTag))
        );
        
        messageContainer.innerHTML = '';
        if (snippetsToRender.length > 0) {
            snippetsGrid.innerHTML = snippetsToRender.map(createSnippetCard).join('');
        } else {
            snippetsGrid.innerHTML = '';
            messageContainer.innerHTML = createMessage('Сниппеты не найдены.', 'Попробуйте создать свой первый сниппет!');
        }
    }

    // --- ЛОГИКА ПРИЛОЖЕНИЯ ---
    const showListView = () => {
        detailView.classList.add('hidden');
        appView.classList.remove('hidden');
        window.scrollTo(0, 0);
    };

    const showDetailView = (snippet) => {
        detailView.innerHTML = createSnippetDetail(snippet);
        Prism.highlightAllUnder(detailView); // Важно для подсветки синтаксиса
        appView.classList.add('hidden');
        detailView.classList.remove('hidden');
        window.scrollTo(0, 0);
    };

    const debounce = (func, delay) => {
        let timeout;
        return (...args) => {
            clearTimeout(timeout);
            timeout = setTimeout(() => func.apply(this, args), delay);
        };
    };

    const performSearch = async (term) => {
        messageContainer.innerHTML = createMessage('Поиск...');
        snippetsGrid.innerHTML = '';
        try {
            const snippets = term ? await api.searchSnippets(term) : await api.getSnippets();
            state.allSnippets = snippets || [];
        } catch (error) {
            messageContainer.innerHTML = createMessage('Ошибка', error.message);
        } finally {
            render();
        }
    };
    
    const debouncedSearch = debounce(performSearch, 500);

    // --- ИНИЦИАЛИЗАЦИЯ ---
    function init() {
        // Обработчики для форм
        loginForm.addEventListener('submit', handleLogin);
        registerForm.addEventListener('submit', handleRegister);
        
        // Переключатели форм
        showRegisterLink.addEventListener('click', (e) => {
            e.preventDefault();
            loginForm.classList.add('hidden');
            registerForm.classList.remove('hidden');
            authMessageContainer.innerHTML = '';
        });
        showLoginLink.addEventListener('click', (e) => {
            e.preventDefault();
            registerForm.classList.add('hidden');
            loginForm.classList.remove('hidden');
            authMessageContainer.innerHTML = '';
        });
        
        // Обработчики для основного приложения
        searchInput.addEventListener('input', (e) => {
            state.selectedTag = null; // Сбрасываем тег при поиске
            debouncedSearch(e.target.value);
        });

        sidebarContainer.addEventListener('click', (e) => {
            const button = e.target.closest('.tag-button');
            if (!button) return;
            const tag = button.dataset.tag;
            state.selectedTag = tag === 'all' ? null : tag;
            if (searchInput.value) {
                searchInput.value = '';
                performSearch('');
            } else {
                render();
            }
        });

        snippetsGrid.addEventListener('click', (e) => {
            const card = e.target.closest('.snippet-card');
            if (!card) return;
            const snippetId = parseInt(card.dataset.id, 10);
            const snippet = state.allSnippets.find(s => s.snippet_id === snippetId);
            if (snippet) showDetailView(snippet);
        });

        detailView.addEventListener('click', (e) => {
            if (e.target.closest('#back-button')) {
                showListView();
            }
            if (e.target.closest('#copy-button')) {
                const code = detailView.querySelector('pre code').textContent;
                navigator.clipboard.writeText(code).then(() => {
                    const buttonText = document.getElementById('copy-button-text');
                    buttonText.textContent = 'Скопировано!';
                    setTimeout(() => { buttonText.textContent = 'Копировать код'; }, 2000);
                });
            }
        });
        
        // Загрузка состояния и отображение нужного экрана
        loadAuthState();
        updateView();
    }

    init();
});