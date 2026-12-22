# ADR-0013 ? Go Control Plane HTTP routing and configuration

- Status: Accepted
- Date: 2026-12-22

## Context

The initial M1 Go service skeleton used `net/http`, `http.ServeMux`, and a required `CONTROL_HTTP_ADDR` environment variable. The upcoming identity and internal APIs need route groups with different authentication and authorization middleware. The service currently has a single configuration source. [Go Control Plane](../../apps/control/README.md) ? [Internal API contract](../contracts/m0.3.8-internal-api-openapi.md)

## Decision

- Use Chi v5 (`github.com/go-chi/chi/v5`) for HTTP routing and route-group middleware. Keep `net/http` as the server and use standard `http.Handler` interfaces for handlers and middleware. Keep request validation aligned with the API contract. [Chi documentation](https://github.com/go-chi/chi)
- Read configuration from environment variables at startup. Decode values into the typed `Config` and validate required values before opening the HTTP listener. Adopt Viper or another configuration library only if a future decision calls for multiple configuration sources.

## Alternatives considered

- `http.ServeMux` covers the health endpoints in the current skeleton. Chi adds route groups and scoped middleware for the upcoming APIs.
- Gin provides a framework-specific handler context and request binding. Chi fits the project's standard HTTP handler interfaces and contract-based validation.
- Viper can merge multiple configuration sources. Startup parsing from environment variables is sufficient for the current deployments.

## Consequences

The M1 service uses Chi for `/healthz` and `/readyz`. Both probes support `GET` and `HEAD`. `go.mod` pins Chi and `go.sum` records its module checksums.
