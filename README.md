# LLD_OO Transport Intelligence

LLD_OO is a Go service for coordinated rail, road, waterway, aviation and parcel operations. It manages route plans, capacity reservations, telemetry, incidents, audit events and operator sessions through a transactional SQLite store.

## Run

`GOTOOLCHAIN=local go run ./cmd/server` starts the HTTP API on `:8080`. Set `LLDOO_DB` to change the database path.

The service exposes readiness, authenticated dispatch operations, incident intake and graceful worker shutdown.



## Durable workflow boundaries

The operational modules under `internal/workflows` combine domain-specific admission policies with repository contracts and SQLite adapters. Each public workflow validates actor role, scheduling, capacity and required transport attributes before it reaches a durable lifecycle boundary. Authoritative states, histories, leases, claims, outcomes and receipts live in SQLite; in-process maps are limited to cloned request metadata or read caches.
