# Auth Service

Сервис аутентификации и авторизации для Poll-platform

## Features

- Регистрация пользователей с валидацией пароля
- JWT токены (Access + Refresh)
- Обновление токенов через Refresh Token
- Валидация токенов для других сервисов
- Blacklist токенов при logout
- Сессии в Redis

## Quick Start

### 1. Configuration

cd services/auth-service
cp .env.example .env

Edit `.env` and set your JWT secrets:

JWT_ACCESS_SECRET=your-secret-here
JWT_REFRESH_SECRET=your-secret-here


### 2. Install Dependencies

make deps

### 3. Start Database Services

docker-compose up -d postgres redis

### 4. Apply Migrations

make migrate-install

export DB_URL="postgresql://postgres:postgres@localhost:5432/auth_service?sslmode=disable"
make migrate-up

### 5. Run Service

make run
Service runs on `localhost:50051`

## Docker

Build and run with Docker:
make docker-build
make docker-run

## Testing

Run tests:
make test

Run linter:
make lint

## API Examples

### Register User

grpcurl -plaintext -d '{
"login": "user@example.com",
"password": "krutoiparol777",
"name": "Kakoito Chel"
}' localhost:50051 auth.AuthService/Register

### Login

grpcurl -plaintext -d '{
"login": "user@example.com",
"password": "krutoiparol777"
}' localhost:50051 auth.AuthService/Login

### Validate Token

grpcurl -plaintext -d '{
"access": "your-jwt-token"
}' localhost:50051 auth.AuthService/Validate

### Refresh Token

grpcurl -plaintext -d '{
"refresh": "your-refresh-token"
}' localhost:50051 auth.AuthService/Refresh

## Redis Keys

### Sessions

Key: session:{user_id}:{refresh_token}
Value: JSON (Session object)
TTL: 7 days

### Token Blacklist

Key: blacklist:{access_token}
Value: "1"
TTL: Token expiration time

## Configuration

All configuration via environment variables:

### Server

- `SERVER_HOST` - Server host (default: 0.0.0.0)
- `SERVER_PORT` - Server port (default: 50051)

### Database

- `DB_HOST` - PostgreSQL host
- `DB_PORT` - PostgreSQL port
- `DB_USER` - Database user
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name
- `DB_SSLMODE` - SSL mode

### Redis

- `REDIS_HOST` - Redis host
- `REDIS_PORT` - Redis port
- `REDIS_PASSWORD` - Redis password
- `REDIS_DB` - Redis database number

### JWT

- `JWT_ACCESS_SECRET` - Access token secret
- `JWT_REFRESH_SECRET` - Refresh token secret
- `JWT_ACCESS_TTL` - Access token lifetime (default: 15m)
- `JWT_REFRESH_TTL` - Refresh token lifetime (default: 168h)

## Development

### Available Make Commands

make help # Show all commands
make build # Build application
make run # Run application
make test # Run tests
make test-unit # Run unit tests
make lint # Run linter
make fmt # Format code
make deps # Install dependencies
make docker-build # Build Docker image
make docker-run # Run in Docker
make migrate-up # Apply migrations
make migrate-down # Rollback migrations
make clean # Clean generated files

### Generate JWT Secret

openssl rand -base64 64

### Create New Migration

make migrate-create NAME=add_email_column

## Security

### Password Requirements

- Минимум 8 символов
- Максимум 72 символа
- Должно содержать заглавную букву
- Должно содержать строчную букву
- Должно содержать цифру
- Должно содержать специальный символ

### JWT Tokens

- Access token: 15 minutes lifetime
- Refresh token: 7 days lifetime
- Tokens are invalidated on logout
- Blacklist prevents reuse of invalidated tokens

## TODO

- [ ] Добавить логирование (structured logging)
- [ ] Добавить метрики (Prometheus)
- [ ] Написать integration тесты
- [ ] Добавить rate limiting
- [ ] Добавить восстановление пароля
- [ ] Добавить tracing (OpenTelemetry)