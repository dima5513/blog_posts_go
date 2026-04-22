# posts-blog

Backend-API простого блога на Go: регистрация и аутентификация пользователей через JWT, CRUD постов с проверкой владельца ресурса, пагинация, Swagger-документация.

## Стек

- **Язык:** Go 1.25
- **HTTP-фреймворк:** Echo v5
- **БД:** PostgreSQL 16 (драйвер `pgx/v5`)
- **Миграции:** [`goose`](https://github.com/pressly/goose)
- **Аутентификация:** JWT (`golang-jwt/jwt/v5`) + cookie (HttpOnly)
- **Хэширование паролей:** `bcrypt` (через `golang.org/x/crypto`)
- **Валидация:** `go-playground/validator/v10`
- **Документация:** Swagger (`swaggo/swag`, `swaggo/echo-swagger`)
- **Логирование:** `log/slog`
- **Конфиг:** `.env` через `joho/godotenv`
- **Контейнеризация:** Docker / docker-compose

## Архитектура

Код организован по доменам. Каждый домен в `internal/domain/<name>` содержит слои:

```
handler  → HTTP-обработчики (DTO, коды ответов)
service  → бизнес-логика
repository → доступ к БД через generic Base
```

Общие компоненты вынесены в `internal/shared`:

- `repository/` — generic `Base[T]` с методами `Create`, `GetById`, `GetMany`, `UpdateById`, `DeleteById`, `QueryOne`, `QueryMany` и маппингом constraint-ошибок PostgreSQL
- `middleware/` — `AuthAccessGuard`, `AuthRefreshGuard`, `CheckOwner`, `ValidateDto[T]`
- `http_errors/` — унифицированные HTTP-ошибки
- `types/` — `Optional[T]` для partial update, `PaginatedParams`
- `dto/`, `validators/`, `swagger/`, `config/`, `unit_of_work/`

```
cmd/
  main.go                 # точка входа: config → db → server
internal/
  app/server/             # запуск echo, регистрация роутов
  domain/
    auth/                 # register / login / refresh
    user/                 # /me
    post/                 # CRUD + pagination + ownership
  shared/                 # переиспользуемая инфраструктура
pkg/
  database/               # инициализация pgxpool, маппинг pg-ошибок
  jwt/                    # access/refresh токены
  password-hash/          # bcrypt
  logger/
deploy/                   # Dockerfile + entrypoint (миграции + старт)
docker-compose.yml
migrations/               # goose SQL-миграции
docs/                     # сгенерированный swagger
```

## Аутентификация и авторизация

- `POST /api/auth/register` — регистрация
- `POST /api/auth/login` — выдаёт пару access/refresh в HttpOnly cookie
- `GET /api/auth/refresh` — обновление пары токенов по refresh-токену

Защищённые маршруты используют middleware:

- `AuthAccessGuard` — проверка access-токена, кладёт `*jwt.JwtClaims` в `user_claims`
- `AuthRefreshGuard` — аналогично для refresh-токена
- `CheckOwner(ownerResolver)` — сверяет `userId` из токена с владельцем ресурса по `:id`

## API

- `POST /api/auth/register`
- `POST /api/auth/login`
- `GET  /api/auth/refresh`
- `GET  /api/users/me`
- `GET  /api/posts?page=&limit=&authorId=`
- `GET  /api/posts/:id`
- `POST /api/posts`
- `PATCH /api/posts/:id`
- `DELETE /api/posts/:id`

Полная спецификация — Swagger UI по адресу `/swagger/index.html` после старта сервиса.

## Переменные окружения

Создайте `.env` в корне. Минимальный набор:

```env
COMPOSE_PROJECT_NAME=posts-blog

POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=blog

BACKEND_API_PORT=8080
BACKEND_API_PORT_EXTERNAL=8080

JWT_ACCESS_TOKEN_SECRET_KEY=change-me
JWT_REFRESH_TOKEN_SECRET_KEY=change-me-too
JWT_ACCESS_TOKEN_EXPIRES_HOURS=1
JWT_REFRESH_TOKEN_EXPIRES_DAYS=30
```

## Запуск

### Через docker-compose

```bash
docker compose --env-file=<source_to_env_file> up --build -d
```

Контейнер `backend` через `entrypoint.sh` ждёт готовности PostgreSQL, прогоняет pending-миграции через `goose` и стартует приложение.

### Локально

Требуется запущенный PostgreSQL и установленные `goose` / `swag`.

```bash
make migrate-up
go run ./cmd
```

## Makefile

```bash
make migrate-up               # применить миграции
make migrate-down             # откатить последнюю
make migrate-status           # статус миграций
make migrate-create name=foo  # создать новую миграцию
make swagger-gen              # перегенерировать swagger
```

## Схема БД

- `users(id, username UNIQUE, email UNIQUE, hash_password, created_at, updated_at)`
- `posts(id, content, author_id → users.id, created_at, updated_at)`
- Триггер `update_updated_at_column` автоматически обновляет `updated_at` при UPDATE.