# OneWeave Example Monorepo

Temporary reference monorepo demonstrating valid OneWeave `oneweave/v1alpha` workspace and service manifests (`weave-workspace.yaml`, `weave.yaml`, `openapi.yaml`), liveness/readiness probes, dummy REST endpoints, and production-ready non-root Dockerfiles for:

- **Go** (`services/go-example`)
- **Node.js** (`services/node-example`)
- **Python** (`services/python-example`)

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
    └── python-example/
        ├── weave.yaml
        ├── openapi.yaml
        ├── Dockerfile
        ├── .dockerignore
        ├── requirements.txt
        └── app.py
```

## Endpoints (all services)

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/live` | Liveness and startup probe |
| `GET` | `/health` | Readiness probe |
| `GET` | `/v1/hello` | Dummy public endpoint (returns service info & correlation ID) |
| `POST` | `/v1/echo` | Dummy public endpoint (echoes JSON payload) |

All services listen on `PORT` (default `8080`) and propagate `X-Correlation-ID`.

## Local Run

```bash
# Go
cd services/go-example && go run .

# Node.js
cd services/node-example && node server.js

# Python
cd services/python-example && python app.py
```

## Docker Build

Each Dockerfile uses its own service directory as the build context:

```bash
docker build -t go-example:1.0.0 -f services/go-example/Dockerfile services/go-example
docker build -t node-example:1.0.0 -f services/node-example/Dockerfile services/node-example
docker build -t python-example:1.0.0 -f services/python-example/Dockerfile services/python-example
```
