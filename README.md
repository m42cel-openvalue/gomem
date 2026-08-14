# gomem

Small Go service for testing Kubernetes memory limits. It keeps an in-process allocation alive until the next POST replaces it.
It can also run a bounded CPU load burst on a single thread.

## API

- `GET /healthz` returns a simple health response.
- `GET /memory` returns the currently retained byte count.
- `POST /memory` replaces the retained allocation with the requested size.
- `POST /cpu?exponent=<n>` runs CPU-bound work and returns the applied load settings.

OpenAPI spec: `openapi.json`

Example payloads:

```json
{"bytes": 104857600}
```

```json
{"size": "256Mi"}
```

Canonical `size` suffixes are Kubernetes-style binary units: `Ki`, `Mi`, and `Gi`.

The parser also accepts `B`, `KB`, `KiB`, `MB`, `MiB`, `GB`, and `GiB`.

## Run locally

```sh
go run .
```

Start with a default allocation:

```sh
INITIAL_MEMORY=256Mi go run .
```

Set 256 MiB:

```sh
curl -X POST http://localhost:8080/memory \
  -H 'Content-Type: application/json' \
  -d '{"size":"256Mi"}'
```

Shrink to 64 MiB:

```sh
curl -X POST http://localhost:8080/memory \
  -H 'Content-Type: application/json' \
  -d '{"size":"64Mi"}'
```

Clear the allocation:

```sh
curl -X POST http://localhost:8080/memory \
  -H 'Content-Type: application/json' \
  -d '{"bytes":0}'
```

Run a small CPU burst:

```sh
curl -X POST 'http://localhost:8080/cpu?exponent=22'
```

Run a larger CPU burst:

```sh
curl -X POST 'http://localhost:8080/cpu?exponent=24'
```

`exponent` controls the total loop count as `2^exponent`.

## Docker

Build the image:

```sh
docker build -t gomem:latest .
```

Run the container:

```sh
docker run --rm -p 8080:8080 gomem:latest
```

Start the container with a default allocation:

```sh
docker run --rm -p 8080:8080 -e INITIAL_MEMORY=256Mi gomem:latest
```

The runtime image includes `curl`, so you can exec into the container and call the API from inside if needed.