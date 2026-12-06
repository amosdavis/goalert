# Development Setup

This guide assumes you have the following commands installed and available in your environment:

- `go` (>= 1.21)
- `node` (>= 18)
- `make`

**Note**: GoAlert's `go.mod` requires `go 1.26.0`. From Go 1.21 onwards, Go
downloads and uses the toolchain version named in `go.mod` automatically, so
Go 1.21 is the minimum you need installed — but the latest is recommended. CI
pins the toolchain with `go-version-file: go.mod`, so the version that matters
is the one in `go.mod`, not the one in this document.

`docker` is **not** needed for `make start`, `make check`, `make test`, or the
browser and smoke suites. It is only used by `make build-env-test-all` (the
containerized full-test run) and by the `container-*` release targets.

## Quick Start

To start the development environment, execute:

```bash
make start
```

Once the server is up, you can access the GoAlert UI at [http://localhost:3030](http://localhost:3030). Log in using the default credentials:

- **Username**: `admin`
- **Password**: `admin123`

> **Security Note**: The default credentials are intended for development purposes only. If your development environment is accessible over a network, it's recommended to change the password to prevent unauthorized access.

In development mode, you'll see a `Dev` item in the navigation bar. It links to the local Prometheus UI and GraphQL explorer, serves pprof, and offers one-click config for pointing the server at the local OIDC test server.

## VSCode Configuration

Nothing to do. `make vscode` used to install the Yarn SDK for VSCode so that the editor would resolve Yarn Plug'n'Play dependencies; GoAlert now resolves JS dependencies from `node_modules` via npm, so the target only prints that it is no longer necessary.

## External Traffic

To test features that require external callbacks (e.g., webhooks from third-party services), you'll need a publicly accessible URL that points to your local development server.

Start the development environment with the `PUBLIC_URL` environment variable set:

```bash
make start PUBLIC_URL=https://localdev.example.com
```

### Using `ngrok` to Expose Your Local Server

To expose your local server to the internet, you can use a tool like `ngrok`. First, ensure `ngrok` is installed on your system. Then, add the following line to your `Procfile.local`:

```bash
ngrok: ngrok http 3030
```

This configuration starts `ngrok` automatically when you run `make start`, creating a public URL that tunnels to your local server. The public URL provided by `ngrok` will look something like `https://abcd1234.ngrok.io`.

## Storage

`make start` keeps GoAlert's data in a Delta table in `bin/dev-storage` (`file://`, see [storage-backends.md](./storage-backends.md)). The first `make start` creates it with `make dev-storage`, which also adds the login `admin/admin123`. To start over with an empty GoAlert, stop it and delete the directory:

```bash
rm -rf bin/dev-storage
```

There is no Postgres any more, and no generator of random sample data yet (`make regendb` and its `SIZE` went with Postgres).

## Testing

### Browser Tests

Playwright uses a file-backed Delta table in `bin/integration-storage`; `make reset-integration` recreates it and adds the test logins. Cypress runs `devtools/cyserver`, which keeps its Delta table in memory and provides the fixture and clock controls used by the tests. Neither suite needs an external database.

GoAlert uses Playwright for automated browser testing. You can start Playwright in one of the following modes:

- **Start the Playwright UI**:

  ```bash
  make playwright-ui
  ```

  This command opens the Playwright Test Runner UI, allowing you to run and debug tests interactively.

- **Run All Tests in Headless Mode**:

  ```bash
  make playwright-run
  ```

  This command runs all Playwright tests in headless mode, suitable for continuous integration pipelines or automated testing scenarios.

### Running Smoke Tests

A suite of functional and behavioral tests are maintained for the backend code. These tests cover various APIs and behaviors of the GoAlert server component.

Run the full suite of smoke tests with:

```bash
make test-smoke
```

> **Note**: These tests keep their data in memory; they need no database.

### Running Unit Tests

#### Go Unit Tests

All Go unit tests can be run with:

```bash
make test-unit
```

To run tests for a specific package or file, you can use the `go test` command directly:

```bash
go test ./path/to/package -v
```

#### UI Unit Tests

UI unit tests are located alongside the components they test, with the same filename appended with `.test.js`.

To run all UI unit tests independently of the Go unit tests, use:

```bash
make jest
```

To run tests in watch mode, which re-runs tests when files change, use:

```bash
make jest JEST_ARGS=--watch
```

To run a specific test file:

```bash
make jest JEST_ARGS=path/to/your.test.js
```

### Generating Test Coverage Reports

To generate test coverage reports for UI tests, run:

```bash
make jest JEST_ARGS=--coverage
```

## Additional Information

### Environment Variables

Some environment variables can affect the behavior of the development environment:

- **`PUBLIC_URL`**: Sets the publicly accessible URL for your local server. Useful for testing integrations that require callbacks from external services.

### Prerequisites

Ensure that your system meets the following requirements:

- **Operating System**: macOS, Linux, or Windows. The Go code builds natively on
  Windows, so WSL2 is optional; what Windows needs is `make` plus a POSIX shell
  for the Makefile recipes.
- **Go**: Download from [Go's official website](https://golang.org/dl/)
- **Node.js**: Install from [Node.js official website](https://nodejs.org/en/download/)
- **Make**: Typically pre-installed on macOS and Linux. For Windows, Git for
  Windows supplies both `make` and `sh`; [GNU Make for Windows](http://gnuwin32.sourceforge.net/packages/make.htm)
  or WSL2 also work.
- **Docker** (optional): Install from [Docker's official website](https://www.docker.com/get-started)
  only if you intend to run `make build-env-test-all` or build the containers.

### Troubleshooting

#### Common Issues

- **Port Conflicts**: If you receive errors about ports already in use, ensure that no other services are running on the required ports (e.g., 3030 for the GoAlert server).
- **`make` Recipes Fail on Windows**: The Makefile uses POSIX shell builtins (`test`, `mkdir -p`, `rm -rf`). Run `make` from a shell that provides them, such as Git Bash, rather than `cmd.exe`.

#### Getting Help

If you encounter issues not covered in this guide, consider reaching out via:

- **GitHub Issues**: [GoAlert GitHub Repository](https://github.com/target/goalert/issues)
- **Community Slack**: Join the GoAlert community on Slack for real-time assistance, [more info here.](https://github.com/target/goalert?tab=readme-ov-file#contact-us)
