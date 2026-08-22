# LLD_OO Transport Intelligence

LLD_OO is a Go service for coordinated rail, road, waterway, aviation, cold-chain and parcel operations. It manages route plans, capacity reservations, telemetry, incidents, audit events and operator sessions through transactional SQLite stores.

## Run

`GOTOOLCHAIN=local go run ./cmd/server` starts the HTTP API on `:8080`. Set `LLDOO_DB` to change the database path.

The service exposes readiness, authenticated dispatch operations, incident intake and graceful worker shutdown.

## Operational domains

- Road network alerts atomically create recipient deliveries and roadside lamp commands, then fence each delivery attempt with a renewable claim token before recording retry or acknowledgement state.
- Rail intrusion monitoring joins sensor observations into durable detections and leases escalation delivery to workers with per-claim fencing tokens.
- Port coordination prevents berth overlap and advances ordered crane work before vessel departure.
- Parcel hub intake reserves a sorting lane, claims each parcel before routing, records per-parcel outcomes and releases the lane only after the batch settles.
- Cold-chain monitoring records signed telemetry, opens and recovers temperature excursions, and blocks custody transfer until quality disposition.
- Multimodal journeys reserve capacity across every leg in one transaction, enforce connection order and compensate unused holds on cancellation.

Each domain owns explicit migrations, foreign keys, unique constraints and indexes. Expiring outbox, scheduler, parcel-routing, road-delivery and rail-escalation claims carry random fencing tokens so a stale execution cannot acknowledge a later claim that reused the same worker name. Integration tests use temporary SQLite databases and cover rollback, optimistic conflicts, state restoration after reopening a store, worker retry boundaries and invalid transitions.

## Verification

Run `GOTOOLCHAIN=local go test ./... -count=1`, `GOTOOLCHAIN=local go test -race ./... -count=1`, `GOTOOLCHAIN=local go vet ./...` and `GOTOOLCHAIN=local go build ./...` before deployment. The root `Dockerfile` builds the `cmd/server` entry point and persists the primary API database beneath `/var/lib/lldoo`.


## Durable workflow boundaries

The operational modules under `internal/workflows` combine domain-specific admission policies with repository contracts and SQLite adapters. Each public workflow validates actor role, scheduling, capacity and required transport attributes before it reaches a durable lifecycle boundary. Authoritative states, histories, leases, claims, outcomes and receipts live in SQLite; in-process maps are limited to cloned request metadata or read caches.
