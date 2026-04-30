# GORM Users CRUD

Учебный REST-сервис на Go для работы с пользователями, городами и погодой через `GORM` и `PostgreSQL` с JWT-аутентификацией.

## Что внутри
- JWT auth: register/login + middleware
- роли пользователей: `user`, `admin`
- защищённые endpoint'ы через `Authorization: Bearer <token>`
- `chi` как HTTP router
- `GORM` как ORM
- PostgreSQL
- soft delete через `gorm.DeletedAt`
- AutoMigrate для таблиц `users`, `cities`, `users_cities`, `weather_history`
- `docker-compose` для локального запуска PostgreSQL

## REST API
- Публичные:
  - `POST /api/v1/auth/register` — регистрация пользователя (bcrypt hash + unique email)
  - `POST /api/v1/auth/login` — логин, выдаёт `access_token` (JWT)
- Защищённые (JWT, `user_id` берётся из токена):
  - `GET /api/v1/users/me` — данные текущего пользователя
  - `POST /api/v1/cities` — добавить город текущему пользователю
  - `GET /api/v1/cities` — список городов текущего пользователя
  - `DELETE /api/v1/cities/{city_id}` — удалить город у текущего пользователя
  - `GET /api/v1/weather` — получить текущую погоду по городам пользователя
  - `GET /api/v1/weather/history` — история запросов погоды текущего пользователя
- Только для `admin`:
  - `GET /api/v1/users` — список пользователей
  - `GET /api/v1/users/{id}` — пользователь по id
  - `DELETE /api/v1/users/{id}` — удалить пользователя (soft delete)
- `GET /health` — healthcheck

## Поток запроса
`Request -> AuthMiddleware -> Handler -> Service -> Repository`

`AuthMiddleware`:
1. читает `Authorization` header
2. валидирует JWT (signature + `exp`)
3. парсит claims (`user_id`, `email`, `role`, `exp`)
4. кладёт пользователя в `context`

## Структура проекта
```text
cmd/api/main.go
internal/config
internal/database
internal/dto
internal/handler
internal/middleware
internal/model
internal/repository
internal/service
db/init
```

## Подготовка окружения
1. Скопируй `.env.example` в `.env`
2. Укажи JWT настройки:
   - `JWT_SECRET` (обязателен)
   - `JWT_TTL_MIN` (время жизни access token в минутах)
3. Подними PostgreSQL:
```bash
docker compose up -d
```
4. Установи зависимости:
```bash
go mod tidy
```
5. Запусти сервис:
```bash
go run ./cmd/api
```

## Примеры запросов

### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email":"user@example.com",
    "password":"secret123",
    "first_name":"John",
    "last_name":"Doe",
    "role":"user"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email":"user@example.com",
    "password":"secret123"
  }'
```

### Получение `users/me` (JWT required)
```bash
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer <access_token>"
```

### Добавить город текущему пользователю
```bash
curl -X POST http://localhost:8080/api/v1/cities \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token>" \
  -d '{
    "city_id": 1
  }'
```

### Admin-only: список пользователей
```bash
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <admin_access_token>"
```

## Особенности реализации
- Пароли не хранятся в plain text, используются bcrypt hash
- JWT secret берётся из env (`JWT_SECRET`)
- Валидируются подпись и срок жизни токена (`exp`)
- Для поля `email` добавлен уникальный индекс для не удалённых записей (`deleted_at IS NULL`)
- Soft delete реализован через `gorm.DeletedAt`
