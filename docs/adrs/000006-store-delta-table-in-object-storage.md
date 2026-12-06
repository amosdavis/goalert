# Store the Delta table in an object store, and remove PostgreSQL

- Status: accepted
- Date: 2026-11-27

**Acceptance Criteria**:

- Clear Consensus: Simple Majority of requested reviewers AND no rejections

Technical Story: commit `3d694b541` ("all: remove Postgres, Slack and the 2026-11-27 features (F56-F65)"), rebased as `f77495390`; design and phases in [../filestore-plan.md](../filestore-plan.md); what each table is for in [../filestore-inventory.md](../filestore-inventory.md); the rules the storage follows in [../filestore-failure-modes.md](../filestore-failure-modes.md)

## Context and Problem Statement

GoAlert stored all of its data in PostgreSQL, with River for background jobs, behind a hand-rolled seam. Running several pods meant several pods sharing one database, and the parts that mattered — transaction atomicity, duplicate pages, upgrades mid-flight — were inferred from PostgreSQL's behaviour rather than written down. The question this ADR answers, in the words of the plan that replaced it: can one Delta table in object storage replace PostgreSQL, and what does PostgreSQL give up?

## Decision Drivers

- Concern C5, data survives a backend change: the store should be a deployment choice made by URL, not a code choice.
- Concern C9, a new storage backend needs no change to the engine or the API.
- Concern C1, concurrent pods do not lose or reorder writes.
- Concern C7, every failure mode is written down before it happens — F-numbers, not defaults from a dependency.
- Every pod can run the whole system, so pods can be started, stopped, scaled and upgraded without a lock step (S4).

## Considered Options

- Keep PostgreSQL, and make the multi-pod story work on top of it.
- A hand-rolled store over object storage: tables, indexes and transactions written in Go on a file or object layer.
- A Delta table in object storage: one Delta table per GoAlert, buckets and Firestore behind one object-store port.

## Decision Outcome

Chosen option: "A Delta table in object storage", accepted 2026-11-27, because it is the only option in which the database behaviour GoAlert depends on is written down as rules (F1–F65) instead of assumed, and the choice of where the data lives becomes a URL (`--storage-objects`: `dir://`, `firestore://`, or an S3-style bucket) rather than a build. A Delta commit is atomic within one table, so one table is what makes each GoAlert transaction atomic (F2); every pod holds the whole state in memory and follows the log; a write loses to another pod's commit and simply runs again (F3, F4).

### Positive Consequences

- One table is one Delta table under one prefix, so any Spark reader can open it: `SELECT alerts.* FROM goalert WHERE tbl = 'alerts'`, and GoAlert ships the view definitions.
- The storage backend is a deployment choice, not a code choice (concerns C5 and C9); `storagebackend` picks it by URL and the conformance suites (`objstoretest`, `chunkstoretest`, `tablelogtest`, `backendtest`) run against each backend.
- The failure modes are enumerated and cited from code: F1–F65 in filestore-failure-modes.md, so "what happens when" is a lookup, not a guess.
- New stores and the engine no longer import a driver: the ports are `objstore.Store` and `tablelog.Log`, and nothing in the stores, the engine or the API changes to add a backend.

### Negative Consequences

- Atomicity, races and retries move into the storage layer: `_delta_log/<N>.json` is written create-if-absent (F6), transactions are batched and re-queued around a lost commit (F15), and `txn.Retry` re-runs a transaction function that does no I/O (F3, F4). That code did not exist before and is the highest-risk part of the system.
- PostgreSQL, River and Slack were removed in the same move (`3d694b541`: 1057 files, 5548 insertions, 93649 deletions), so the upgrade path had to be measured by smoke tests rather than migrations (F56–F65; what went is listed in filestore-failure-modes.md).
- The move happened before its record: this ADR is written from the plan and the commit log, not from a contemporaneous decision document — which is why it exists.

## Pros and Cons of the Options

### Keep PostgreSQL

- ✅ Good, because the seams already existed: transactions, constraints and job scheduling were proven.
- ❌ Bad, because every pod then depended on one database whose failure semantics were assumed, not written; several pods contended on one lock-stepped schema.
- ❌ Bad, because the backend was fixed in code — changing it meant a new driver and new stores.

### A hand-rolled store over object storage

- ✅ Good, because it keeps no external table format: no Parquet, no Delta protocol reader and writer versions to track (F19, F35).
- ❌ Bad, because every behaviour PostgreSQL provided — atomic commits, cascades, unique indexes, now() — had to be reinvented in Go and then re-described as failure modes anyway.
- ❌ Bad, because Spark could not read it, and the inventory of database behaviour would still have to move into Go, just without the format that carries it.

### A Delta table in object storage

- ✅ Good, because a Delta commit is atomic within one table, which is exactly one GoAlert transaction (F2).
- ✅ Good, because the log (`_delta_log/`) is the source of truth and checkpoints bound catch-up; a new pod loads the newest checkpoint and follows the log.
- ✅ Good, because Spark reads the table directly, and GoAlert ships view definitions per logical table.
- ❌ Bad, because the storage layer now owns commit races, batching and conflicts (F6, F15, F40), which the failure-modes document must answer one by one.
- ❌ Bad, because the table format imposes settings on the bucket — private, no lifecycle rule over live objects, no retention policy — which `CheckSettings` and the startup self-test now enforce (F33, F34).

## Implementation

- Phases 0 and 1 were the harness and the in-memory core, both done before the switchover: the 141 top-level smoke tests became backend-neutral, and `filestore/` holds typed tables, secondary and unique indexes, copy-on-write views, one writer and deterministic apply (F25).
- Phase 2 replaced the transaction seam: `txn.Tx` and `txn.DB.Run`, functions that may re-run (F4), and every transaction that did I/O near the seam resolved its destinations first.
- Phase 3 ported the stores, leaf packages first, each with `DefineDeltaTables` and a Delta implementation selected behind the store's existing methods; `deltastores` assembles every store and foreign key.
- Phases 4–6 landed with the same move: the engine and jobs on the Delta backend (one commit per cycle, F15), several pods on one table (`backendtest.RunUnreliable`: three pods, three writers each, 10% and 30% request failure), then removal — no `*sql.DB`, pgx, River, migrations or switchover (the 2026-11-26 entry in filestore-plan.md).
- The port list is `objstore.Store`, `objstore/chunkstore.RecordStore` and `tablelog.Log`; `storagebackend.RegisterObjects` and `RegisterLog` wire a driver for its URLs.

## Links

- Design and phases: [../filestore-plan.md](../filestore-plan.md)
- Table inventory: [../filestore-inventory.md](../filestore-inventory.md)
- Failure modes F1–F65: [../filestore-failure-modes.md](../filestore-failure-modes.md)
- Backend choice and the add-a-backend procedure: [../storage-backends.md](../storage-backends.md)
- Depends on: ADR-000002, sqlc for table accessors, which the Delta stores still use for types (F56 keeps hand-written types in `gadb/values.go`)
- Governance: [../architecture/traceability.md](../architecture/traceability.md) — concerns C1, C5, C7, C9 point here