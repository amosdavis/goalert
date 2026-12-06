# Contributing to GoAlert

We welcome feature requests, bug reports and contributions for code and documentation.

## Reporting Issues

Reporting bugs can be done in the GitHub [issue tracker](https://github.com/target/goalert/issues). Please search for existing issues first to help prevent duplicates.

Please include the version (`goalert version`) with new bug reports.

## Code Contribution

GoAlert is already used in production environments, so any new changes/features/functionality must, where possible:

- Not alter existing behavior without an explicit config change
- Co-exist with older versions without disruption
- Must have a safe way to disable/roll-back

It should always be safe to roll out a new version of GoAlert into an existing environment/deployment without downtime.

As an example, a change to how data is stored must be readable by the version before it, which may still be running (docs/filestore-failure-modes.md, F19 and F30).

Before placing a change, read [the architecture description](./docs/architecture/): it names the stakeholders and concerns
([stakeholders.md](./docs/architecture/stakeholders.md)), the viewpoint and view that cover each of them
([viewpoints.md](./docs/architecture/viewpoints.md)), and where a concern is answered in code
([traceability.md](./docs/architecture/traceability.md)). A new Go package has to pick a layer, and an import
that points outward has to be a recorded deviation ([dependency-rules.md](./docs/architecture/dependency-rules.md));
`go test ./docs/architecture/` fails on either.

## Pull Requests

Patches are welcome, but we ask that any significant change start as an [issue](https://github.com/target/goalert/issues/new) in the tracker, preferably before work is started.

More information is available for [complex features](./docs/complex-features.md).

Be sure to run `make check` and `make test` before opening a PR to catch common errors.

### UI Change Guidelines

- Complex logic should be broken out with corresponding unit tests (we use [Jest](https://jestjs.io/docs/en/using-matchers)) into the same directory. For example: [util.tsx](./web/src/app/rotations/util.tsx) and [util.test.ts](./web/src/app/rotations/util.test.ts).
- New functionality should have an integration test (we use [Cypress](https://docs.cypress.io/guides/getting-started/writing-your-first-test.html#Write-a-simple-test) for these) testing the happy-path at a minimum. Examples [here](./web/src/cypress/e2e/sidebar.cy.ts), and [more information here](./web/src/cypress/README.md).
- React components should follow React idioms and use common prop names. They are typed with TypeScript (`react/prop-types` is off in [eslint.config.mjs](./eslint.config.mjs)), so declare props with a `type`/`interface` rather than prop-types. See [ADR-000001](./docs/adrs/000001-migrate-to-typescript.md).

### Backend Change Guidelines

- Use unit tests as a tool to validate complex logic. For [example](./util/timeutil/weekdayfilter_test.go).
- New functionality should have a behavioral smoke test at a minimum. For [example](./test/smoke/simplenotification_test.go). Documentation on our smoke test framework can be found [here](./test/smoke/README.md).
- Go code should [follow best practices](https://golang.org/doc/effective_go.html), exported functions/methods should be commented, etc..
- A new Go package has to declare the layer it belongs to, and an import that points outward from that layer has to be a recorded deviation. Both are checked by `go test ./docs/architecture/`. See [dependency-rules.md](./docs/architecture/dependency-rules.md).

## Testing

GoAlert utilizes several types of testing as tools for different purposes:

- Unit tests are used for complicated logic and exhaustive edge-case testing and benchmarking. They live with the code being tested:
  - For backend code, a `_test.go` version of a file will contain relevant unit tests. More info [here](https://pkg.go.dev/testing).
  - For UI code, a `.test.ts` version of a file will contain relevant unit tests. More info [here](https://jestjs.io/docs/getting-started).
- Smoke tests (in `test/smoke`) are used to ensure main functionality and things like behavioral compatibility with future versions & storage format changes. These focus on hard guarantees like deliverability and preserving intent as the application and datastore evolves and changes over time.
- Layer/traceability checks (`docs/architecture`) are not behavioral: they fail when a package's imports cross its declared layer boundary without a recorded deviation, or when a declared deviation stops being used. Run with `make check-layers`.
- Integration tests validate happy-path flows end-to-end, plus any important/common error scenarios; they are focused on UX and high-level functionality. There are two suites:
  - [Playwright](./playwright.config.ts) specs under `test/integration` (`*.spec.ts`).
  - [Cypress](./web/src/cypress/README.md) specs under `web/src/cypress/e2e` (`*.cy.ts`).

  Note that only `.github/workflows/test.yml` runs on pull requests, and its Playwright/Cypress steps are gated on `dispatch`; a PR gets neither suite until they are un-gated. `make test-integration` runs both locally.
