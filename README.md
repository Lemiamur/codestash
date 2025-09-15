# CodeStash

CodeStash - это полнофункциональный backend-сервис для управления код-сниппетами с поддержкой регистрации и аутентификации пользователей, тегов, избранного и поиска.

## Возможности

- Регистрация и аутентификация пользователей (JWT)
- Создание, чтение, обновление и удаление код-сниппетов
- Тегирование сниппетов
- Добавление сниппетов в избранное
- Поиск сниппетов по содержимому
- RESTful API

## Технологии

- Go (Golang)
- Gin Web Framework
- PostgreSQL
- GORM ORM
- JWT для аутентификации
- bcrypt для хеширования паролей

## Установка

1. Убедитесь, что у вас установлен Go 1.21 или выше
2. Клонируйте репозозиторий:
   ```
   git clone <repository-url>
   cd codestash
   ```
3. Установите зависимости:
   ```
   go mod tidy
   ```
4. Создайте базу данных PostgreSQL
5. Настройте файл `.env` с параметрами подключения к базе данных и другими конфигурациями. Необходимо указать:
   - `DB_HOST` - хост базы данных
   - `DB_PORT` - порт базы данных
   - `DB_USER` - пользователь базы данных
   - `DB_PASSWORD` - пароль пользователя базы данных
   - `DB_NAME` - название базы данных
   - `JWT_SECRET` - секретный ключ для JWT (должен быть сложным и уникальным)
   - `PORT` - порт сервера (по умолчанию 8080)
   - `ALLOWED_ORIGINS` - разрешенные CORS origins (оставьте пустым для разрешения всех origins)

## Запуск

### Локальный запуск

```
go run cmd/main.go
```

Сервер будет запущен на порту, указанном в файле `.env` (по умолчанию 8080).

### Запуск с помощью Docker

```
docker-compose up
```

Это запустит приложение и базу данных PostgreSQL в контейнерах Docker.

### Запуск в режиме разработки с Docker

```
docker-compose up --build
```

## Docker

The application can be run using Docker containers. The following files are provided:

- `Dockerfile` - For building the application image
- `docker-compose.yml` - For running the application with PostgreSQL database
- `.dockerignore` - For excluding unnecessary files from the Docker build

### Building the Docker image

```
docker build -t codestash .
```

### Running with Docker Compose

```
docker-compose up
```

This will start both the application and the PostgreSQL database.

## Тестирование

### Backend тестирование

```
make test
```

или

```
go test -v ./...
```

### Frontend тестирование

```
npm test
```

### Запуск всех тестов

На Windows:
```
test-all.bat
```

На Unix/Linux/macOS:
```
./test-all.sh
```

## API Documentation

API documentation is available in Swagger format:
- [Swagger JSON](docs/swagger.json)
- [Swagger UI](docs/swagger.yaml) (coming soon)

## API Endpoints

### Публичные endpoints

- `POST /api/v1/register` - Регистрация нового пользователя
- `POST /api/v1/login` - Вход пользователя

### Защищенные endpoints

#### Пользователи
- `GET /api/v1/profile` - Получение профиля пользователя
- `PUT /api/v1/profile` - Обновление профиля пользователя

#### Сниппеты
- `POST /api/v1/snippets` - Создание нового сниппета
- `GET /api/v1/snippets` - Получение всех сниппетов
- `GET /api/v1/snippets/:id` - Получение сниппета по ID
- `PUT /api/v1/snippets/:id` - Обновление сниппета
- `DELETE /api/v1/snippets/:id` - Удаление сниппета
- `GET /api/v1/search?q=query` - Поиск сниппетов

#### Теги
- `POST /api/v1/tags` - Создание нового тега
- `GET /api/v1/tags` - Получение всех тегов
- `GET /api/v1/tags/:id` - Получение тега по ID
- `GET /api/v1/tags/name/:name` - Получение тега по имени
- `PUT /api/v1/tags/:id` - Обновление тега
- `DELETE /api/v1/tags/:id` - Удаление тега

#### Избранное
- `POST /api/v1/favorites/:snippet_id` - Добавление сниппета в избранное
- `DELETE /api/v1/favorites/:snippet_id` - Удаление сниппета из избранного
- `GET /api/v1/favorites` - Получение избранных сниппетов пользователя
- `GET /api/v1/favorites/:snippet_id` - Проверка, находится ли сниппет в избранном

## Структура проекта

```
codestash/
├── cmd/
│   └── main.go          # Точка входа в приложение
├── configs/
│   └── config.go        # Конфигурация приложения
├── internal/
│   ├── app/
│   │   └── database.go  # Инициализация базы данных
│   ├── handlers/
│   │   ├── user_handlers.go
│   │   ├── snippet_handlers.go
│   │   ├── tag_handlers.go
│   │   └── favorite_handlers.go
│   ├── middleware/
│   │   └── auth.go      # Middleware для аутентификации
│   ├── models/
│   │   ├── user.go
│   │   ├── snippet.go
│   │   ├── tag.go
│   │   ├── snippet_tag.go
│   │   └── user_favorite.go
│   ├── repository/
│   │   ├── user_repository.go
│   │   ├── snippet_repository.go
│   │   ├── tag_repository.go
│   │   └── favorite_repository.go
│   ├── service/
│   │   ├── user_service.go
│   │   ├── snippet_service.go
│   │   ├── tag_service.go
│   │   └── favorite_service.go
│   └── utils/
│       ├── logger.go    # Инициализация логгера
│       ├── password.go  # Хеширование паролей
│       └── jwt.go       # Работа с JWT
├── migrations/          # Миграции базы данных
├── docs/                # Документация
├── .env                 # Конфигурационный файл
├── go.mod               # Зависимости Go
└── README.md            # Этот файл
```

## Лицензия

MIT