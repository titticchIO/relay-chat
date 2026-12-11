# Relay Chat

Full-stack web messaging application built with **Go**, **SQLite**, and **Vue 3**, containerized with **Docker** and **Nginx**.

## Features

- **Username-based login & profile management**: automatic sign-in/sign-up by username, editable username with uniqueness check, profile photo upload, and session logout.
- **Private & group conversations**: create 1-on-1 chats or group chats, list conversations ordered by latest activity, rename groups, update group avatars, add members, view member lists, and leave groups.
- **Rich messaging**: send text and/or image attachments (JPEG, PNG, GIF, WebP), reply to specific messages with inline previews, forward messages across conversations, delete your own messages, and track read receipts (`✓` / `✓✓`).
- **Message reactions**: add, switch, remove, and inspect emoji reactions per message.
- **Live updates**: periodic client polling synchronized across tabs and paused automatically while a browser tab is hidden.

## Architecture

```text
Browser (Vue 3 SPA)
   │
   ▼ :5173
Nginx (Dockerfile.frontend)
   ├── Static assets (/ -> dist/)
   └── Reverse proxy (/session/, /me/, /users, /storage/)
          │
          ▼ :3000
Go API Server (Dockerfile.backend)
   ├── HTTP handlers & validation (service/api)
   ├── Persistence layer (service/database -> SQLite WAL)
   └── Media storage (storage/)
```

## Quick Start (Docker Compose)

```bash
docker compose up --build
```

- **Frontend**: `http://localhost:5173`
- **Backend API**: `http://localhost:3000`
- **Liveness probe**: `http://localhost:3000/liveness`

Persistent volumes (`db_data`, `storage_data`) keep the SQLite database and uploaded images across container restarts.

## Local Development

### Backend (Go)

```bash
CFG_DB_FILENAME=./relay-chat.db go run ./cmd/webapi
```

### Frontend (Vue 3 + Vite)

```bash
cd webui
yarn install
yarn dev
```

Vite proxies `/session`, `/me`, `/users`, `/storage`, and `/liveness` to `http://localhost:3000`.

## API Specification

The REST API contract is documented in OpenAPI 3.0 format in [`doc/api.yaml`](doc/api.yaml).

## Project Layout

```text
cmd/
  webapi/          # Server entry point, configuration, CORS, graceful shutdown
  healthcheck/     # Standalone HTTP liveness probe binary
doc/
  api.yaml         # OpenAPI 3.0 specification
service/
  api/             # HTTP router, handlers, DTOs, validation
  database/        # SQLite schema, queries, transactions, default asset seeding
  globaltime/      # Time helper for testable timestamps
storage/
  standard/        # Default user and group avatars
webui/
  nginx.conf       # Reverse proxy and SPA fallback config
  src/             # Vue 3 views, components, router, Axios client
```
