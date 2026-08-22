# LLD_OO Transport Intelligence

LLD_OO is a Go service for coordinated rail, road, waterway, aviation and parcel operations. It manages route plans, capacity reservations, telemetry, incidents, audit events and operator sessions through a transactional SQLite store.

## Run

`GOTOOLCHAIN=local go run ./cmd/server` starts the HTTP API on `:8080`. Set `LLDOO_DB` to change the database path.

The service exposes readiness, authenticated dispatch operations, incident intake and graceful worker shutdown.



## Durable workflow boundaries

Operational workflow services under `internal/workflows` depend on repository contracts. Their SQLite adapters share the versioned schema in `internal/storage/workflowdb`; authoritative workflow state, histories, leases, claims, outcomes and receipts are never held in process maps. The adapters use transactions and database uniqueness for atomic batch changes and competing ownership.
