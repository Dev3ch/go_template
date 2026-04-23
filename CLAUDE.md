# go-ws-template — Contexto para Claude Code

## Propósito

Servicio Go especializado en WebSockets y alta concurrencia. Complementa el backend Django — Go solo maneja conexiones WS, broadcasting en tiempo real y validación del JWT emitido por Django.

## Stack

- Go 1.23
- chi (HTTP router)
- gorilla/websocket (WebSocket)
- go-redis/v9 (Redis Pub/Sub)
- golang-jwt/jwt v5 (validación JWT HS512 de Django)
- zap (logging estructurado)
- viper + godotenv (configuración)
- air (hot reload en desarrollo)

## Arquitectura

```
cmd/server/main.go              ← entry point, wiring de dependencias
internal/
├── config/config.go            ← lectura de env vars
├── domain/                     ← entidades puras, sin deps externas
│   ├── message.go              ← Message (entidad central)
│   └── user.go                 ← User (solo user_id del JWT)
└── infrastructure/
    ├── http/
    │   ├── router.go           ← chi router + middlewares
    │   └── middleware/auth.go  ← valida JWT HS512 de Django
    ├── ws/
    │   ├── hub.go              ← gestión de clientes + Redis Pub/Sub
    │   ├── client.go           ← readPump / writePump por goroutine
    │   └── handler.go          ← HTTP → WS upgrade
    └── redis/client.go         ← conexión Redis
```

## Regla más importante

**Go NO emite JWT, NO hace migraciones, NO inserta data de negocio.**
Solo: recibir WS, validar JWT, broadcast con Redis Pub/Sub.

| Responsabilidad | Django | Go |
|----------------|--------|-----|
| Emitir JWT | ✅ | ❌ |
| Migraciones | ✅ | ❌ |
| CRUD / lógica | ✅ | ❌ |
| WebSockets | ❌ | ✅ |
| Broadcast tiempo real | ❌ | ✅ |

## JWT compartido con Django

El `JWT_SECRET` en `.envs/.local/.go` debe ser **exactamente igual** al secret configurado
en `SIMPLE_JWT` del backend Django. Si difieren, todos los tokens serán rechazados.

## Comandos frecuentes

```bash
# Desarrollo con hot reload
air -c .air.toml

# Build
go build -o server ./cmd/server

# Tests
go test ./...

# Linting
golangci-lint run

# Docker local (conecta a la red de Django)
docker-compose up --build

# Actualizar dependencias
go get -u ./...
go mod tidy
go build ./...
```

## Variables de entorno

- `.envs/.local/.go` — local, se puede commitear
- `.envs/.development/.go` — staging, NO commitear
- `.envs/.production/.go` — producción, NUNCA commitear

## Agregar un endpoint nuevo

1. Agregar la entidad en `internal/domain/` si aplica
2. Agregar el handler en `internal/infrastructure/http/`
3. Registrar la ruta en `internal/infrastructure/http/router.go`
4. Si requiere auth, usar el grupo protegido con `middleware.Auth`
