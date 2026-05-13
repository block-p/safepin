# SafePin

End-to-end encrypted secret message sharing. Messages are encrypted in the browser using AES-GCM before being sent to the server — the server never sees plaintext.

## How it works

1. User types a message and optionally sets a password, expiry time, and max views
2. Message is encrypted client-side with AES-GCM (PBKDF2 key derivation)
3. Encrypted payload is stored in PostgreSQL with a unique 8-character slug
4. Recipient opens the link — decryption happens entirely in their browser
5. After max views is reached or the link expires, the message becomes inaccessible

If no password is set (ephemeral mode), the encryption key is embedded in the URL fragment (`#key`) — it never leaves the client or reaches the server.

## Stack

- **Backend:** Go 1.26, Gin, GORM
- **Database:** PostgreSQL
- **Frontend:** Vanilla HTML/CSS/JS (Web Crypto API)
- **Reverse Proxy:** Nginx (TLS termination)

## Project structure

```
safepin/
├── cmd/main.go                  # Entry point, route registration
├── internal/
│   ├── config/                  # Env loading (godotenv)
│   ├── db/                      # GORM connection and migration
│   ├── model/                   # GORM models (Paste)
│   ├── types/                   # Request/response structs
│   ├── repository/              # DB queries (CRUD)
│   ├── service/                 # Business logic (slug generation, access checks)
│   └── handler/                 # HTTP handlers
├── frontend/templates/          # HTML templates (index, message)
├── certs/                       # TLS certificates (not tracked)
├── docker-compose.yml           # Full stack: PostgreSQL + App + Nginx
├── Dockerfile                   # Multi-stage Go build (Alpine)
└── nginx.conf                   # Reverse proxy with TLS + HTTP→HTTPS redirect
```

## Getting started

### Prerequisites

- Go 1.26+
- Docker & Docker Compose
- PostgreSQL (or use the containerized one)

### Local development

**1. Start the database**

```bash
docker compose up db -d
```

**2. Configure environment**

Create a `.env` file in the project root:

```env
dsn=host=localhost user=admin password=yourpassword dbname=gorm port=5432 sslmode=disable
```

**3. Run the server**

```bash
go run ./cmd
```

Server starts at `http://localhost:8080`.

### Production (Docker Compose)

1. Update credentials in `docker-compose.yml`
2. Replace `yourdomain.com` in `nginx.conf` with your actual domain
3. Place TLS certificates (`fullchain.pem`, `privkey.pem`) in `certs/`
4. Run:

```bash
docker compose up -d
```

This starts PostgreSQL, the Go app, and Nginx with TLS on ports 80/443.

## Routes

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/` | Create message page |
| `GET` | `/messages/:slug` | View/decrypt message page |
| `POST` | `/api/messages` | Store encrypted message |
| `GET` | `/api/messages/:slug` | Retrieve encrypted payload |

### POST `/api/messages`

```json
{
  "iv": "<base64>",
  "salt": "<base64>",
  "data": "<base64>",
  "mode": "ephemeral",
  "expires_in": 86400,
  "max_views": 1
}
```

Returns:

```json
{ "slug": "a1b2c3d4" }
```

### GET `/api/messages/:slug`

Returns:

```json
{
  "iv": "<base64>",
  "salt": "<base64>",
  "data": "<base64>",
  "mode": "ephemeral"
}
```

Returns `403` if max views reached or message expired.

## Security

- Zero-knowledge architecture — the server only stores ciphertext
- AES-256-GCM encryption with PBKDF2 key derivation (100k iterations)
- In ephemeral mode, the key lives only in the URL fragment (never sent to server)
- Messages become inaccessible after expiry or max views

## License

MIT
