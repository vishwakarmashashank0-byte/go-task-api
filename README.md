# Go Task API

An advanced-level **learning project** — I am currently learning backend development, so this is honest practice code, not a production service. Data is in memory and resets on restart.

## Features

- JWT auth concept: `POST /api/auth/login` issues an HS256 token; writes require `Authorization: Bearer <token>`
- Validation: title 3–100 chars, `priority` in `low|medium|high` (422 with details)
- Pagination & search: `GET /api/tasks?q=learn&page=1&limit=5&done=false`
- Consistent error handling: `{ "error": { "code", "message", "details" } }`
- Frontend UI in [`frontend/index.html`](frontend/index.html): login, search, pagination, add/delete
- Tests in [`main_test.go`](main_test.go)

## Architecture

```
frontend/index.html --fetch + Bearer JWT--> main.go (net/http, stdlib only)
                                              |- signJWT / verifyJWT (crypto/hmac)
                                              |- validateTask()
                                              |- in-memory tasks + sync.Mutex
```

## Run

```bash
go run main.go
# http://localhost:8081/health
```

Demo login: `demo@example.com` / `demo1234`. Set `JWT_SECRET` and `PORT` via environment in real deployments.

## API

| Method | Path | Auth |
|---|---|---|
| GET | `/health` | No |
| POST | `/api/auth/login` | No |
| GET | `/api/tasks?q=&page=&limit=&done=` | No |
| GET | `/api/tasks/{id}` | No |
| POST | `/api/tasks` | Yes |
| PUT | `/api/tasks/{id}` | Yes |
| DELETE | `/api/tasks/{id}` | Yes |

## Tests

```bash
go test ./...
```

## Learning next

- Chi/Gin router, database with sqlc/GORM, hashed passwords
- Refresh tokens, middleware logging, deployment with HTTPS

Part of my [backend-learning-projects](https://github.com/vishwakarmashashank0-byte/backend-learning-projects) series.
