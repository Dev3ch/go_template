# dev3ch / go-ws-template

Template oficial de dev3ch para servicios Go de WebSockets y alta concurrencia. Complementa el backend Django — Go solo maneja conexiones WS, broadcasting en tiempo real y validación del JWT emitido por Django.

## Uso

### Opción A — gonew (recomendado, requiere Go 1.21+)

```bash
go install golang.org/x/tools/cmd/gonew@latest
gonew github.com/dev3ch/go-ws-template example.com/mi-servicio-ws
```

### Opción B — GitHub Template

```bash
# 1. "Use this template" en GitHub → github.com/dev3ch/go-ws-template
# 2. git clone del repo generado
# 3. Renombrar el módulo:
go mod edit -module example.com/mi-servicio-ws
```

## Estructura

```
cmd/
└── server/
    └── main.go              # Entry point, wiring de dependencias

internal/
├── config/
│   └── config.go            # Carga desde env vars (godotenv + viper)
├── domain/
│   └── message.go           # Entidad Message (sin deps externas)
├── infrastructure/
│   ├── http/
│   │   ├── router.go        # chi router con middleware
│   │   └── middleware/
│   │       └── auth.go      # JWT validation (mismo secret que Django)
│   ├── ws/
│   │   ├── hub.go           # Hub con Redis Pub/Sub
│   │   ├── client.go        # Client (read/write pump)
│   │   └── handler.go       # HTTP → WS upgrade
│   └── redis/
│       └── client.go        # go-redis setup

Dockerfile                        # Multi-stage, imagen final ~15MB
docker-compose.yml                # Local: go-ws + redis (red de Django)
docker-compose.development.yml    # Development/staging
.envs/
├── .local/
│   └── .go                  # Variables locales (se puede commitear)
├── .development/
│   └── .go                  # Development/staging (NO commitear)
└── .production/             # NUNCA commitear
    └── .go
.air.toml                    # Hot reload para desarrollo local
```

## Qué hace este servicio — y qué NO hace

| Responsabilidad | Quién |
|-----------------|-------|
| Conexiones WebSocket y broadcasting | **Go (este servicio)** |
| Validación del JWT | **Go (este servicio)** |
| Migraciones de base de datos | Django |
| Creación de tablas | Django |
| Lógica de negocio e inserción de data | Django |
| Emisión de JWT | Django (`simple-jwt`) |
| Gestión de usuarios | Django (`app_user`) |
| Admin / backoffice | Django (`Unfold`) |

> Go NO tiene base de datos propia. Django es el único dueño de PostgreSQL.

## Auth JWT compartido con Django

Go no emite tokens — solo valida el JWT emitido por Django con el mismo `JWT_SECRET`.

```go
// internal/infrastructure/http/middleware/auth.go
// Lee JWT_SECRET desde env var
// Compatible con simple-jwt HS512
```

## WebSocket Hub con Redis Pub/Sub

Patrón completo incluido:
- `Hub` — registro/baja de clients, broadcast
- `Client` — `readPump` y `writePump` con goroutines
- Redis Pub/Sub — escala a múltiples instancias
- Upgrade HTTP → WS con validación de origin

## Docker

### Local (`docker-compose.yml`)
Se conecta a la red externa de Django. Sin postgres propio.

```yaml
services:
  go-ws:
    build: .
    ports: ["8080:8080"]
    env_file: .envs/.local/.go
    networks:
      - project_network     # Red externa del docker-compose de Django

  redis:
    image: redis:7-alpine
    networks:
      - project_network

networks:
  project_network:
    external: true          # Creada por Django
```

### Development (`docker-compose.development.yml`)
Usa imagen del ECR con variables de entorno de staging.

### Production
ECS Fargate vía ECR — no se usa docker-compose.

## Variables de entorno

```env
PORT=8080
JWT_SECRET=<mismo secret que Django>
REDIS_URL=redis://redis:6379/0
ALLOWED_ORIGINS=http://localhost:3000
```

## Mantenerse actualizado

```bash
go get -u ./...
go mod tidy
go build ./...
```
