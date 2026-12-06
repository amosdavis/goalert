# Architecture Decision Records

Decisions are recorded here as MADR documents, using
[template.md](template.md). The index exists because five ADRs with no index is
five ADRs nobody finds — ISO/IEC/IEEE 42020 7.4.4 k) treats the decisions about
an architecture as work products to be managed, and 7.3 asks that they be kept
in a repository that enables auditing and reuse.

Add a row when you add a file. Do not renumber: the number is the reference.

## Index

| | Decision | Status | Date | Affects |
| --- | --- | --- | --- | --- |
| [000001](000001-migrate-to-typescript.md) | Migrate from JavaScript to TypeScript | accepted | 2022 | `web/src/app` |
| [000002](000002-implement-sqlc-for-database-queries.md) | Adopt `sqlc` for database queries | accepted | 2023 | `gadb`, `txn` |
| [000003](000003-integrate-playwright-testing.md) | Migrate from Cypress to Playwright | accepted | 2024 | `web/src/cypress`, `playwright.config.ts` |
| [000004](000004-adopt-urql-for-graphql-over-apollo.md) | Use URQL rather than Apollo for GraphQL | accepted | 2023 | `web/src/app` |
| [000005](000005-api-key-architecture.md) | API key architecture for system integrations | accepted | 2023-07-20 | `apikey`, `integrationkey`, `keyring`, `permission` |
| [000006](000006-store-delta-table-in-object-storage.md) | Store the Delta table in an object store, and remove PostgreSQL | accepted | 2026-11-27 | `filestore`, `txn`, `objstore`, `gadb`, `deltalog`, `deltatable` |

## Status

Follow the template: `draft`, `proposed`, `accepted`, `deprecated`,
`rejected`, or `superseded by [xxx](yyyymmdd-xxx.md)`. Capitalisation does not
matter, but *the status line must be present* — an ADR with no status cannot be
told from an accepted one, which is the whole reason to keep them.

Write the status in lowercase to match the template and four of the six
existing records.

## Writing one

1. Copy `template.md` to `NNNNNN-short-title.md`, zero-padded to six digits.
2. Fill in **Context and Problem Statement** as a question a reader could
   answer, and **Decision Drivers** — the forces, not the options.
3. List every option considered, including the one you did not pick, with its
   pros and cons. An ADR with one option records a preference, not a decision.
4. State **Acceptance Criteria** and the Technical Story, as the template asks.
5. Add the row above, and link the ADR from the view it changes — see
   [../architecture/traceability.md](../architecture/traceability.md).

Superseding is a new file, not an edit: mark the old one
`superseded by [000007](000007-….md)` and leave its reasoning readable.

## What belongs here, and what does not

An ADR is for a decision a later contributor would otherwise re-litigate.
Cross-cutting choices that shape every view — layering, the storage model, the
phased feature process — belong in [../architecture/](../architecture/README.md)
instead, and are cited from here rather than duplicated.

One candidate remains — write it when someone next touches it:

- **Firestore as an object store, and when it is the right choice.**
  `../storage-backends.md` is an options table with no recorded decision, yet
  `--storage-objects` accepts `firestore://` and the conformance suite runs
  against it. A reader cannot tell whether Firestore is supported, preferred, or
  tolerated. Its neighbours are now recorded in ADR-000006; write it as
  ADR-000007.

The other two candidates were written when the record was opened:

- **The Delta table in an object store, and the removal of Postgres** — now
  [000006](000006-store-delta-table-in-object-storage.md). The plan argued the
  design; the decision is now recorded, and the ADR says what Postgres gave up
  and which phases were still open when the move happened.
- **Delta over a hand-rolled store** — the argument survives as the middle
  option in ADR-000006, since the record absorbed the hand-rolled candidate
  rather than adding a separate document.
