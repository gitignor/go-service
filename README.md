# Go Service

## Overview

Small Go HTTP service prepared for containerized deployment.

## Requirements

### Local development
- Go 1.19+

### Containerization
- Docker

## Runtime configuration

The service is configured through environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8000` | HTTP listen port |
| `RESPONSE_MESSAGE` | `Service request succeeded!` | Response body for `GET /` |
| `ALLOW_ORIGIN` | `*` | Value for `Access-Control-Allow-Origin` |

## Endpoints

| Method | Path | Response |
|--------|------|----------|
| `GET` | `/` | configured response message |
| `GET` | `/health` | `ok` |
| `GET` | `/ready` | `ready` |

## Local build

```bash
go build -o service main.go
```

## Local run

```bash
./service
```

## Local run with custom configuration

```bash
PORT=9000 RESPONSE_MESSAGE="Custom response" ALLOW_ORIGIN="https://example.com" ./service
```

## Run without build

```bash
go run main.go
```

## Docker build

```bash
docker build -t go-service .
```

## Docker run

```bash
docker run --rm -p 8000:8000 go-service
```

## Docker run with custom configuration

```bash
docker run --rm \
  -p 9000:9000 \
  -e PORT=9000 \
  -e RESPONSE_MESSAGE="Custom response" \
  -e ALLOW_ORIGIN="https://example.com" \
  go-service
```

## Test endpoints

### Root endpoint

```bash
curl -i http://localhost:8000/
```

Expected:
- HTTP 200
- configured response body

### Health endpoint

```bash
curl -i http://localhost:8000/health
```

Expected:
- HTTP 200
- body `ok`

### Ready endpoint

```bash
curl -i http://localhost:8000/ready
```

Expected:
- HTTP 200
- body `ready`

### Method validation

```bash
curl -i -X POST http://localhost:8000/
```

Expected:
- HTTP 405

### CORS preflight

```bash
curl -i -X OPTIONS http://localhost:8000/ \
  -H "Origin: https://example.com" \
  -H "Access-Control-Request-Method: GET"
```

Expected:
- HTTP 204
- CORS headers present

## Logging

Each request is logged with:
- HTTP method
- request path
- response status code
- request duration

Example:

```text
method=GET path=/ status=200 duration=1.2ms
```

## Graceful shutdown

The service handles `SIGINT` and `SIGTERM`:
- stops accepting new traffic
- allows in-flight requests to finish within timeout
- exits cleanly

## Containerization

The Docker image uses:
- multi-stage build
- compiled Go binary
- small final image
- non-root runtime user

## Project files

```text
.
├── main.go
├── go.mod
├── Dockerfile
├── .dockerignore
└── README.md
```

## AI usage disclosure

AI tools were used to review structure and implementation approach.

Manual work included:
- application implementation
- runtime configuration
- logging
- graceful shutdown
- Dockerization
- testing and verification