# LLD_OO Transport Intelligence

LLD_OO is a Go service for coordinated rail, road, waterway, aviation and parcel operations. It manages route plans, capacity reservations, telemetry, incidents, audit events and operator sessions through a transactional SQLite store.

## Run

`GOTOOLCHAIN=local go run ./cmd/server` starts the HTTP API on `:8080`. Set `LLDOO_DB` to change the database path.

The service exposes readiness, authenticated dispatch operations, incident intake and graceful worker shutdown.

