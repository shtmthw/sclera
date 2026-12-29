# Sclera

A self-hosted AI chat site written in Go. Users sign up, log in, and chat with local LLMs that can search the web. No web framework, no ORM, no paid AI API.

## Features

- **Chat with local models:** pick Gemma (`gemma3:12b`) or GPT-OSS (`gpt-oss:20b`), both served by Ollama.
- **Live web search:** models can query a private SearXNG instance when a question needs current information.
- **Accounts:** sign up, log in, update, and delete, with bcrypt-hashed passwords and a 7-day JWT in an HttpOnly cookie.
- **Password reset by email:** 6-digit codes sent through Resend, valid for 5 minutes and 5 attempts.
- **Rate limiting:** an atomic Redis token bucket, keyed by user ID when logged in and by IP otherwise.

## Stack

| Part | Tech |
| --- | --- |
| Server | Go 1.26, `net/http` |
| Frontend | [templ](https://templ.guide), compiled into the binary |
| Data | PostgreSQL (pgx), Redis |
| AI | Ollama, SearXNG |
| Hosting | Docker, Kubernetes, nginx, GitHub Actions |

```
browser → nginx → Sclera (2–10 pods) → PostgreSQL · Redis · Ollama · SearXNG · Resend
```

## Setup

You need Go, Docker, a Kubernetes cluster, and Ollama.

1. Set these variables:

   | Variable | Purpose |
   | --- | --- |
   | `DATABASE_URL` | PostgreSQL connection string |
   | `POSTGRES_PASSWORD` | Password for the Compose database |
   | `JWT_SECRET` | Signs login tokens. Export it as a real environment variable; `.env` is loaded too late for it |
   | `REDIS_ADDR` | Redis `host:port` |
   | `RESEND_API_KEY` | Sends password reset emails |
   | `SEARXNG_BASE_URL` | SearXNG URL |

2. Replace the LAN address `192.168.0.103` in `compose.yml` and `k8s/external-services.yaml` with your own host's. In the latter, also match the SearXNG port to the one Compose publishes (`8080`). Ollama must be reachable from the pods at `host.docker.internal:11434`.

3. Start the backing services, create the schema, and pull the models:

   ```sh
   docker network create sclera-network
   docker compose up -d --wait
   docker compose exec -T database psql -U matthew -d scleraDatabase < migrations/000001_create_users_table.up.sql
   ollama pull gemma3:12b && ollama pull gpt-oss:20b
   ```

4. Run `kubectl apply -f k8s/namespace.yaml`, create the `sclera-secrets` secret (command in `.github/workflows/cd.yml`), then run `kubectl apply -k k8s/`. nginx listens on NodePort `30081`; the sign-up page is `/newUser` and the chat is `/ScleraChat`.

The server only accepts requests that come through a proxy in `10.244.0.0/16` (set in `cmd/server/main.go`). Calling it directly returns `403`.

## Development

```sh
templ generate ./...                # after editing any .templ file
go build -o tmp/main ./cmd/server   # or run `air` for live reload
go test -race ./...
golangci-lint run ./...
```

## Deployment

Pushes to `main` run CI: lint, vulnerability scan, tests, build. Pushing a `vX.Y.Z` tag also builds the Docker image, publishes it as `matthew552/sclera`, and rolls it out to Kubernetes.

## Layout

```
cmd/server/      entrypoint
internal/        routes, middleware, auth, handlers, rate limiter, LLM clients
tempFrontend/    templ pages
migrations/      SQL schema
k8s/             manifests and autoscaling
```
