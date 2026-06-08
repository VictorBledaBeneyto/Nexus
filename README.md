# Nexus

Plataforma de mensajería en tiempo real de nivel producción — workspaces, canales, hilos, reacciones, presencia e indicadores de escritura.

**Stack:** Go 1.22 · React 18 · TypeScript · Tailwind CSS · PostgreSQL 16 · Redis 7 · WebSocket

---

## Arquitectura

```
                         ┌──────────────────────────────────────┐
                         │           nexus-server (Go)          │
  Browser  ──HTTP──▶     │                                       │
  (React)  ──WS───▶      │  chi Router ──▶ Hub (goroutine)       │
                         │                   │                   │
                         │            MessageHandler             │
                         │              (Router)                 │
                         │                   │                   │
                         │            MessageService             │
                         │              │        │               │
                         │           Persist   Publish           │
                         │            (PG)    (Redis)            │
                         └────────────┬────────────┬────────────┘
                                      │            │
                              ┌───────▼──┐  ┌──────▼──────────┐
                              │PostgreSQL│  │   Redis 7        │
                              │ (estado) │  │   Pub/Sub        │
                              └──────────┘  └──────┬──────────┘
                                                   │
                         ┌─────────────────────────▼───────────┐
                         │      nexus-server (réplica)         │
                         │   Redis subscriber ──▶ Hub ──▶ WS   │
                         └─────────────────────────────────────┘
```

**Decisiones clave de diseño:**

| Área | Decisión | Por qué |
|------|----------|---------|
| Hub WebSocket | Goroutine única dueña del mapa `rooms` — cero mutexes | Concurrencia idiomática en Go |
| Fan-out | Una sola suscripción Redis por canal por instancia | Evita N conexiones Redis |
| Wire format | JSON (structs compatibles con proto) | Portabilidad; un cambio para binary protobuf |
| Paginación | Keyset `(created_at, id)` | O(1) a millones de filas |
| Presencia | Redis Sorted Sets con score = Unix timestamp | Sweeper en 60 s, margen de 90 s |
| Estado frontend | Zustand + persist en localStorage | Sin boilerplate, reconexión automática |

---

## Estructura del proyecto

```
nexus/
├── cmd/
│   ├── server/          Entrypoint HTTP + WebSocket
│   ├── migrate/         CLI de migraciones
│   └── loadtest/        Harness de carga concurrente
├── internal/
│   ├── auth/            JWT (HMAC-SHA256), middleware
│   ├── broker/          Redis Pub/Sub (fan-out)
│   ├── channel/         Dominio canal (model/service/handler/repo)
│   ├── config/          Config desde env vars con validación
│   ├── message/         Dominio mensaje (send/edit/delete/react/search)
│   ├── notification/    Notificaciones in-app
│   ├── presence/        Online/offline + typing (Redis)
│   ├── storage/         Uploads S3-compatible
│   ├── user/            Dominio usuario (registro/login/perfil)
│   ├── websocket/       Hub, Client, Router, métricas Prometheus
│   └── workspace/       Dominio workspace (crear/invitar/listar)
├── pkg/
│   ├── proto/           Tipos de mensajes WebSocket (JSON/protobuf)
│   ├── logger/          Wrapper de zap (JSON prod / pretty dev)
│   ├── telemetry/       OpenTelemetry → Jaeger
│   └── validator/       Validaciones comunes
├── web/                 Frontend React
│   ├── src/
│   │   ├── api/         Cliente REST tipado
│   │   ├── components/
│   │   │   ├── auth/    Login y registro
│   │   │   ├── channel/ Vista de canal + panel de hilos
│   │   │   ├── layout/  AppShell, Sidebar, WorkspaceSetup, SearchModal
│   │   │   ├── message/ MessageList, MessageInput, MessageItem,
│   │   │   │            ThreadPanel, TypingIndicator
│   │   │   └── ui/      Avatar, Button, Input
│   │   ├── hooks/       useWebSocket, useTyping
│   │   ├── stores/      authStore, chatStore (Zustand)
│   │   └── types/       Tipos TypeScript compartidos
│   ├── package.json
│   ├── vite.config.ts
│   └── tailwind.config.js
├── migrations/          SQL (golang-migrate)
├── docker/              Dockerfile, Prometheus, Grafana provisioning
├── docker-compose.yml
└── Makefile
```

---

## Requisitos previos

| Herramienta | Versión |
|-------------|---------|
| Go | 1.22+ |
| Node.js | 20+ |
| npm | 10+ |
| Docker + Docker Compose | cualquier versión reciente |
| protoc | 24+ *(opcional — solo para `make proto`)* |
| wscat | cualquier *(opcional — tests manuales WS)* |
| golangci-lint | v1.60+ *(opcional — `make lint`)* |

---

## Inicio rápido

```bash
git clone <repo-url>
cd nexus

# Dependencias Go
go mod download && go mod tidy

# Dependencias frontend
cd web && npm install && cd ..

# Levantar infraestructura completa (Postgres, Redis, Jaeger, Prometheus, Grafana)
make dev

# Aplicar migraciones (una vez que postgres esté healthy)
make migrate-up

# Frontend dev server (en otra terminal)
cd web && npm run dev
```

Abrir **http://localhost:3001** → registrar cuenta → crear workspace → chatear.

---

## Flujo de usuario

```
/auth  ──registro──▶  /setup  ──crear workspace + canales──▶  /app
/auth  ──login──────────────────────────────────────────────▶  /app
```

1. **`/auth`** — Login o registro. Tras registrarse redirige a `/setup`.
2. **`/setup`** — Onboarding en 2 pasos: nombre del workspace y canales iniciales (`#general`, `#random`).
3. **`/app`** — Vista principal: sidebar + canal activo + panel de hilos.

---

## Variables de entorno (backend)

| Variable | Requerida | Default | Descripción |
|----------|-----------|---------|-------------|
| `DATABASE_URL` | Si | — | DSN PostgreSQL, ej. `postgres://user:pass@host/db?sslmode=disable` |
| `REDIS_URL` | Si | — | URL Redis, ej. `redis://localhost:6379` |
| `JWT_SECRET_KEY` | Si | — | Clave HMAC para firmar JWT — mín. 32 bytes aleatorios en prod |
| `STORAGE_BUCKET` | Si | — | Nombre del bucket S3-compatible para adjuntos |
| `STORAGE_ENDPOINT` | Si | — | Endpoint S3, ej. `http://localhost:9000` |
| `SERVER_PORT` | | `8080` | Puerto de escucha HTTP/WebSocket |
| `LOG_LEVEL` | | `info` | `debug` (pretty), `info`, `warn`, `error` |
| `OTLP_ENDPOINT` | | `localhost:4317` | OTLP gRPC para trazas Jaeger |
| `MAX_MESSAGE_SIZE` | | `4096` | Longitud máxima del contenido en bytes |
| `MAX_ATTACHMENT_SIZE` | | `10485760` | Tamaño máximo de adjunto (10 MB) |
| `CORS_ORIGINS` | | `*` | Orígenes CORS permitidos separados por coma |

### Variables de entorno (frontend)

| Variable | Default | Descripción |
|----------|---------|-------------|
| `VITE_WS_URL` | `ws://localhost:8080/ws` | URL del servidor WebSocket |

---

## API REST

Todas las respuestas usan este envelope:
```json
{ "data": <T>, "error": null }
{ "data": null, "error": { "code": "...", "message": "..." } }
```

### Auth *(sin token)*

| Método | Ruta | Descripción |
|--------|------|-------------|
| `POST` | `/api/v1/auth/register` | Registrar nueva cuenta |
| `POST` | `/api/v1/auth/login` | Login → access token (24 h) + refresh token (30 días) |
| `POST` | `/api/v1/auth/refresh` | Nuevo access token con refresh token |
| `POST` | `/api/v1/auth/logout` | Cerrar sesión |

### Usuarios *(JWT requerido)*

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/api/v1/users/me` | Perfil del usuario autenticado |

### Workspaces

| Método | Ruta | Descripción |
|--------|------|-------------|
| `POST` | `/api/v1/workspaces` | Crear workspace |
| `GET` | `/api/v1/workspaces/:id` | Detalle del workspace |
| `GET` | `/api/v1/workspaces/:id/members` | Listar miembros (paginado) |
| `POST` | `/api/v1/workspaces/:id/members` | Invitar miembro por user ID |

### Canales

| Método | Ruta | Descripción |
|--------|------|-------------|
| `POST` | `/api/v1/workspaces/:id/channels` | Crear canal (public/private/dm) |
| `GET` | `/api/v1/workspaces/:id/channels` | Listar canales visibles para el usuario |
| `GET` | `/api/v1/channels/:id` | Detalle del canal |
| `POST` | `/api/v1/channels/:id/join` | Unirse a canal público |
| `POST` | `/api/v1/channels/:id/leave` | Abandonar canal |
| `POST` | `/api/v1/channels/:id/members` | Invitar a canal privado |

### Mensajes

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/api/v1/channels/:id/messages` | Historial (keyset pagination, 50 por página) |
| `GET` | `/api/v1/messages/:id/thread` | Respuestas del hilo |
| `POST` | `/api/v1/messages/:id/reactions` | Añadir reacción emoji |
| `DELETE` | `/api/v1/messages/:id/reactions/:emoji` | Eliminar reacción emoji |
| `GET` | `/api/v1/workspaces/:id/search?q=texto` | Búsqueda full-text (PostgreSQL tsvector) |

### Observabilidad

| Ruta | Descripción |
|------|-------------|
| `GET /health` | Health check → `{"status":"ok"}` |
| `GET /metrics` | Métricas Prometheus |

---

## WebSocket

Conexión: `GET /ws?token=<access_token>`

Todos los frames son JSON. Schema en [`pkg/proto/pulsar.proto`](pkg/proto/pulsar.proto).

### Cliente → Servidor

| Campo | Descripción |
|-------|-------------|
| `send_message` | Nuevo mensaje o respuesta en hilo (`thread_parent_id`) |
| `edit_message` | Editar mensaje propio (ventana de 15 min) |
| `delete_message` | Borrar mensaje (soft delete) |
| `add_reaction` | Añadir reacción emoji |
| `remove_reaction` | Quitar reacción emoji |
| `typing_start` | Usuario comenzó a escribir |
| `typing_stop` | Usuario dejó de escribir |
| `mark_read` | Actualizar cursor de lectura |
| `join_channel` | Suscribirse al stream de eventos del canal |
| `leave_channel` | Desuscribirse del canal |

### Servidor → Cliente

| Campo | Descripción |
|-------|-------------|
| `message_created` | Nuevo mensaje persistido |
| `message_edited` | Mensaje editado |
| `message_deleted` | Mensaje borrado |
| `reaction_added` | Reacción añadida |
| `reaction_removed` | Reacción eliminada |
| `typing_indicator` | Usuario escribiendo / paró de escribir |
| `presence_update` | Usuario conectado / desconectado |
| `channel_joined` | Confirmación de suscripción al canal |
| `error` | Error estructurado `{ code, message }` |
| `ack` | Confirmación de mensaje persistido `{ message_id, timestamp }` |

**Ejemplo — enviar mensaje:**
```json
{
  "trace_id": "abc-123",
  "send_message": { "channel_id": "<uuid>", "content": "Hola equipo" }
}
```

**Ejemplo — ACK recibido:**
```json
{
  "trace_id": "abc-123",
  "ack": { "message_id": "<uuid>", "timestamp": 1720000000000 }
}
```

---

## Frontend

```
http://localhost:3001
```

### Pantallas

| Ruta | Componente | Descripción |
|------|-----------|-------------|
| `/auth` | `AuthPage` | Login y registro con validación |
| `/setup` | `WorkspaceSetup` | Onboarding en 2 pasos (workspace + canales) |
| `/app` | `AppShell` | Vista principal de chat |

### Funcionalidades

- Login / registro con validación en cliente
- Onboarding guiado al registrarse (workspace + canales iniciales)
- Sidebar estilo Slack con lista de canales y estado de presencia
- Crear canal directamente desde el sidebar (formulario inline)
- Mensajes en tiempo real via WebSocket nativo
- Indicador de escritura animado (3 puntos rebotando)
- Panel lateral de hilos — responder sin salir del canal
- Reacciones emoji con añadir / quitar desde toolbar hover
- Editar mensaje propio con indicador `(edited)`
- Búsqueda full-text con `Cmd/Ctrl+K` — al pulsar un resultado salta directamente al mensaje y lo resalta
- Avatar con iniciales y color determinista por nombre
- Reconexión automática con backoff exponencial (hasta 8 intentos)
- Sesión persistida en localStorage (Zustand persist)

### Componentes UI

| Componente | Descripción |
|-----------|-------------|
| `Avatar` | Iniciales + color determinista + punto de estado online/offline |
| `Button` | Variantes `primary`, `ghost`, `danger` con spinner de carga |
| `Input` | Label accesible + mensaje de error |

---

## Fan-out con dos instancias

```bash
# Instancia A — puerto 8080
SERVER_PORT=8080 DATABASE_URL=... REDIS_URL=... JWT_SECRET_KEY=... \
  STORAGE_BUCKET=x STORAGE_ENDPOINT=x go run ./cmd/server

# Instancia B — puerto 8081
SERVER_PORT=8081 DATABASE_URL=... REDIS_URL=... JWT_SECRET_KEY=... \
  STORAGE_BUCKET=x STORAGE_ENDPOINT=x go run ./cmd/server

# Frontend apuntando a instancia A
VITE_WS_URL=ws://localhost:8080/ws npm run dev --prefix web
```

Un mensaje enviado desde un cliente conectado a la instancia A aparece en los clientes de la instancia B gracias a Redis Pub/Sub.

---

## Load test

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -d '{"email":"alice@example.com","password":"password1"}' | jq -r '.data.access_token')

go run ./cmd/loadtest \
  -url ws://localhost:8080/ws \
  -token "$TOKEN" \
  -clients 500 \
  -channel <channel-uuid> \
  -duration 60s
```

Salida cada 10 segundos:
```
[stats] sent=4982 errors=0 p50=2ms p95=9ms p99=21ms
[final] total_sent=29900 total_errors=0 error_rate=0.00%
```

Benchmarks de serialización y Hub:
```bash
make bench
```

---

## Migraciones

```bash
make migrate-up    # aplicar todas las pendientes
make migrate-down  # revertir la última

# Ver versión actual
DATABASE_URL=... go run ./cmd/migrate version
```

| Migración | Descripción |
|-----------|-------------|
| `001_init` | Schema completo: users, workspaces, channels, messages, reactions, attachments |
| `002_full_text_search` | Columna `tsvector` generada + índice GIN |
| `003_search_simple_config` | Cambia la configuración FTS de `english` a `simple` para soporte multiidioma |

---

## Observabilidad

| Servicio | URL |
|----------|-----|
| Frontend | http://localhost:3001 |
| API / WS | http://localhost:8080 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 — `admin / admin` |
| Jaeger UI | http://localhost:16686 |
| Métricas | http://localhost:8080/metrics |

### Métricas Prometheus

| Métrica | Tipo | Descripción |
|---------|------|-------------|
| `pulsar_ws_connections_active` | Gauge | Conexiones WebSocket activas |
| `pulsar_messages_sent_total` | Counter | Mensajes enviados, etiquetado por `channel_type` |
| `pulsar_message_delivery_duration_seconds` | Histogram | Latencia end-to-end |
| `pulsar_redis_pubsub_lag_seconds` | Histogram | Lag Redis publish → entrega local |

---

## Comandos

```bash
# Desarrollo
make dev              # docker compose up con hot reload
cd web && npm run dev # frontend en http://localhost:3001

# Build
make build            # compila binarios en bin/
cd web && npm run build  # bundle de producción en web/dist/

# Tests
make test             # go test ./... -race -count=1
make test-integration # tests de integración (requiere Docker)
make bench            # benchmarks con -benchmem

# Base de datos
make migrate-up       # aplicar migraciones pendientes
make migrate-down     # revertir última migración

# Calidad de código
make lint             # golangci-lint ./...
make proto            # regenerar Go desde pulsar.proto (requiere protoc)
make clean            # eliminar bin/
```
