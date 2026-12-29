# OneWeave Example Monorepo

Temporary reference monorepo demonstrating valid OneWeave `oneweave/v1alpha` workspace and service manifests (`weave-workspace.yaml`, `weave.yaml`, `openapi.yaml`), liveness/readiness probes, dummy REST endpoints, and production-ready non-root Dockerfiles for:

- **Go** (`services/go-example`)
- **Node.js** (`services/node-example`)
- **Python** (`services/python-example`)
- **Custom manifest path** (`services/custom-manifest-example`, Go) — manifest in a subfolder with a different name (`config/service-manifest.yaml`)
- **Custom Dockerfile path** (`services/custom-dockerfile-example`, Node.js) — Dockerfile in a subfolder with a different name (`docker/Containerfile.prod`)
- **Dev manifest in project root** (`services/dev-root-example`, Python) — `weave.dev.yaml` in the service root folder
- **Dev manifest in subfolder** (`services/dev-subfolder-example`, Go) — `weave.dev.yaml` in a subfolder (`config/weave.dev.yaml`)
- **Buildpack auto-detection (Go)** (`services/buildpack-go-example`, Go) — no `Dockerfile`, detected via `go.mod`
- **Buildpack auto-detection (Node.js)** (`services/buildpack-node-example`, Node.js) — no `Dockerfile`, detected via `package.json`
- **Event producer** (`services/event-producer-example`, Go) — declares `spec.interfaces.events.events.publishes` (`examples.item.created.v1`) so a Pub/Sub topic is created
- **Event consumer + producer** (`services/event-consumer-producer-example`, Go) — consumes `examples.item.created.v1` from `event-producer-example` and publishes `examples.item.processed.v1`

## Layout

```text
oneweave-example-monorepo/
├── weave-workspace.yaml
├── .gitignore
└── services/
    ├── go-example/
    │   ├── weave.yaml
    │   ├── openapi.yaml
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── go.mod
    │   └── main.go
    ├── node-example/
    │   ├── weave.yaml
    │   ├── openapi.yaml
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── package.json
    │   └── server.js
    ├── python-example/
    │   ├── weave.yaml
    │   ├── openapi.yaml
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── requirements.txt
    │   └── app.py
    ├── custom-manifest-example/
    │   ├── config/
    │   │   ├── service-manifest.yaml
    │   │   └── openapi.yaml
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── go.mod
    │   └── main.go
    ├── custom-dockerfile-example/
    │   ├── weave.yaml
    │   ├── openapi.yaml
    │   ├── docker/
    │   │   └── Containerfile.prod
    │   ├── .dockerignore
    │   ├── package.json
    │   └── server.js
    ├── dev-root-example/
    │   ├── weave.yaml
    │   ├── weave.dev.yaml
    │   ├── openapi.yaml
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── requirements.txt
    │   └── app.py
    ├── dev-subfolder-example/
        ├── weave.yaml
        ├── config/
        │   └── weave.dev.yaml
        ├── openapi.yaml
        ├── Dockerfile
        ├── .dockerignore
        ├── go.mod
        └── main.go
    ├── buildpack-go-example/
    │   ├── weave.yaml
    │   ├── openapi.yaml
    │   ├── go.mod
    │   └── main.go
    ├── buildpack-node-example/
    │   ├── weave.yaml
    │   ├── openapi.yaml
    │   ├── package.json
    │   └── server.js
    ├── event-producer-example/
    │   ├── weave.yaml
    │   ├── openapi.yaml
    │   ├── asyncapi.yaml
    │   ├── Dockerfile
    │   ├── .dockerignore
    │   ├── go.mod
    │   └── main.go
    └── event-consumer-producer-example/
        ├── weave.yaml
        ├── openapi.yaml
        ├── asyncapi.yaml
        ├── Dockerfile
        ├── .dockerignore
        ├── go.mod
        └── main.go
```

## Endpoints (standard services)

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/live` | Liveness and startup probe |
| `GET` | `/health` | Readiness probe |
| `GET` | `/v1/hello` | Dummy public endpoint (returns service info & correlation ID) |
| `POST` | `/v1/echo` | Dummy public endpoint (echoes JSON payload) |

### Event services

- **`event-producer-example`** — publishes `examples.item.created.v1` (`POST /v1/events`, `GET /v1/events`)
- **`event-consumer-producer-example`** — consumes `examples.item.created.v1` (`POST /events/item-created`, internal) and publishes `examples.item.processed.v1` (`GET /v1/events` shows history)

All services listen on `PORT` (default `8080`) and propagate `X-Correlation-ID`.

## Local Run

```bash
# Go
cd services/go-example && go run .
cd services/custom-manifest-example && go run .
cd services/dev-subfolder-example && go run .
cd services/buildpack-go-example && go run .
cd services/event-producer-example && go run .
cd services/event-consumer-producer-example && go run .

# Node.js
cd services/node-example && node server.js
cd services/custom-dockerfile-example && node server.js
cd services/buildpack-node-example && node server.js

# Python
cd services/python-example && python app.py
cd services/dev-root-example && python app.py
```

## Docker Build

Each Dockerfile uses its own service directory as the build context:

```bash
docker build -t go-example:1.0.0 -f services/go-example/Dockerfile services/go-example
docker build -t node-example:1.0.0 -f services/node-example/Dockerfile services/node-example
docker build -t python-example:1.0.0 -f services/python-example/Dockerfile services/python-example
docker build -t custom-manifest-example:1.0.0 -f services/custom-manifest-example/Dockerfile services/custom-manifest-example
docker build -t custom-dockerfile-example:1.0.0 -f services/custom-dockerfile-example/docker/Containerfile.prod services/custom-dockerfile-example
docker build -t dev-root-example:1.0.0 -f services/dev-root-example/Dockerfile services/dev-root-example
docker build -t dev-subfolder-example:1.0.0 -f services/dev-subfolder-example/Dockerfile services/dev-subfolder-example
docker build -t event-producer-example:0.1.0 -f services/event-producer-example/Dockerfile services/event-producer-example
docker build -t event-consumer-producer-example:0.1.0 -f services/event-consumer-producer-example/Dockerfile services/event-consumer-producer-example
```
