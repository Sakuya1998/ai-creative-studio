# Go Control Plane

The M1 service skeleton uses Chi for routing and `net/http` for serving requests. Environment variables provide startup configuration. See [ADR-0013](../../docs/adr/ADR-0013-go-control-plane-http-and-configuration.md). Build and start it from `apps/control` with the Go toolchain pinned in [Contract Conformance CI](../../.github/workflows/contracts.yml).

```sh
go build -o control ./cmd/control
CONTROL_HTTP_ADDR=127.0.0.1:8080 ./control
```

On PowerShell, use `go build -o control.exe ./cmd/control`, set `$env:CONTROL_HTTP_ADDR = '127.0.0.1:8080'`, and run `./control.exe`.

`CONTROL_HTTP_ADDR` is required and takes a `host:port` address with a numeric port. A missing or invalid address, or a failure to bind, exits with an error before serving. Use `127.0.0.1` for local development.

| Endpoint | Behavior |
|---|---|
| `GET /healthz` or `HEAD /healthz` | Returns `200` while the HTTP process responds, even if a dependency check fails. |
| `GET /readyz` or `HEAD /readyz` | Returns `200` once serving and all registered required dependency checks pass. Returns `503` while starting or draining, or when a registered check is missing, fails, or exceeds the shared one-second timeout. |

The standalone skeleton serves health endpoints with zero external dependencies. As a required integration is added at the composition root (`cmd/control`), provide its readiness callback to `controlplane.New` and honor the callback's context deadline.

On `SIGINT` or `SIGTERM`, the server takes readiness down, stops accepting new connections, and lets in-flight requests finish for up to ten seconds. It closes outstanding connections if the drain deadline expires.

Run `go test ./...` from this directory to verify configuration, health and shutdown behavior, and the existing contracts.
