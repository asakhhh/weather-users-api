# GORM Users CRUD

Учебный REST-сервис на Go для работы с пользователями через `GORM` и `PostgreSQL`.

## Что внутри
- REST CRUD для сущности `users`
- `chi` как HTTP router
- `GORM` как ORM
- PostgreSQL
- soft delete через `gorm.DeletedAt`
- AutoMigrate для таблицы `users`
- `docker-compose` для локального запуска PostgreSQL

## REST API
- `POST /api/v1/users` — создать пользователя
- `GET /api/v1/users` — получить список пользователей
- `GET /api/v1/users/{id}` — получить пользователя по id
- `PUT /api/v1/users/{id}` — обновить пользователя
- `DELETE /api/v1/users/{id}` — удалить пользователя (soft delete)
- `GET /health` — healthcheck

## Почему это похоже на нормальный REST-дизайн
- используются существительные, а не глаголы в URL
- коллекция: `/users`
- один ресурс: `/users/{id}`
- корректные HTTP-методы: `POST`, `GET`, `PUT`, `DELETE`
- корректные HTTP-коды: `201`, `200`, `204`, `400`, `404`, `409`, `500`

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
2. Подними PostgreSQL:
```bash
docker compose up -d
```
3. Установи зависимости:
```bash
go mod tidy
```
4. Запусти сервис:
```bash
go run ./cmd/api
```

## Примеры запросов

### Создание пользователя
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email":"admin@example.com",
    "password_hash":"$2a$10$examplehash",
    "first_name":"Admin",
    "last_name":"User",
    "is_active":true
  }'
```

### Получение списка пользователей
```bash
curl http://localhost:8080/api/v1/users
```

### Получение пользователя по id
```bash
curl http://localhost:8080/api/v1/users/1
```

### Обновление пользователя
```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "email":"admin.updated@example.com",
    "password_hash":"$2a$10$newhash",
    "first_name":"Admin",
    "last_name":"Updated",
    "is_active":true
  }'
```

### Удаление пользователя
```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

## Особенности реализации
### Soft delete
При удалении запись не удаляется физически. `GORM` проставляет `deleted_at`, а обычные запросы автоматически не возвращают удалённые записи.

### Уникальность email
Для поля `email` добавлен уникальный индекс только для активных записей с условием `deleted_at IS NULL`.

### Что можно улучшить
- добавить `PATCH`
- вынести миграции в `golang-migrate`
- добавить unit/integration tests
- добавить логирование через `zap`
- добавить конфигурацию graceful shutdown
- хешировать пароль на уровне сервиса, а не принимать `password_hash` извне
