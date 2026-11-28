# Agent Instructions for anypay-cli

This repository is a monorepo containing both the Go CLI (canonical) and TypeScript CLI (legacy).

## Repository Structure

- `go/` - Go CLI implementation (primary)
- `ts/` - TypeScript CLI (npm package `@anypay/cli`)
- `.github/workflows/` - CI for both implementations
- `.goreleaser.yaml` - Go release configuration

## Important Notes

1. **The Go CLI is the canonical implementation.** New features and fixes should be added to the Go CLI unless specifically requested for the TypeScript CLI.

2. **History note:** The private repositories `anypay/anypay-golang` and `anypay/anypay-cli-go` could not be imported due to access restrictions. This is documented in the initial PR.

3. **Credentials file:** Both CLIs use `~/.anypay/auth.json` for authentication. The file format is compatible between both implementations.

## Verify CI Locally Before Pushing

**CRITICAL:** Before ANY push (including the first), run ALL CI checks locally:

### Go CI Checks

```bash
cd go

# Download dependencies
go mod download

# Run go vet
go vet ./...

# Install and run staticcheck
go install honnef.co/go/tools/cmd/staticcheck@latest
staticcheck ./...

# Run tests with race detector
go test -race -count=1 ./...

# Verify build
go build ./...
```

### TypeScript CI Checks

```bash
cd ts

# Install dependencies
npm ci

# Run linter
npm run lint

# Build
npm run build

# Run tests
npm test
```

**Only push after ALL checks pass locally.** Never push with known failures. Never weaken tests or lint rules to get green.

## Development Workflow

1. Create a feature branch with the pattern: `cursor/<descriptive-name>-e6d5`
2. Make changes
3. Run all CI checks locally (see above)
4. Commit and push only after everything passes
5. Create PR with detailed description

## Testing

### Go Tests

- Located in `go/internal/*/` as `*_test.go` files
- Use `httptest` for mocking API endpoints
- Never hit production APIs in unit tests
- Run with: `go test ./...`

### TypeScript Tests

- Located in `ts/test/`
- Use Mocha test framework
- Run with: `npm test`

## Common Tasks

### Adding a new Go command

1. Create command file in `go/internal/cmd/`
2. Register command in `go/internal/cmd/root.go`
3. Add API client method if needed in `go/internal/api/`
4. Write tests in corresponding `*_test.go` file
5. Update README with new command

### Releasing Go CLI

1. Tag with semantic version: `git tag v0.1.0`
2. Push tag: `git push origin v0.1.0`
3. GitHub Actions will run GoReleaser automatically

### Publishing TypeScript CLI

The TypeScript CLI is published from the `ts/` directory:

```bash
cd ts
npm version patch  # or minor/major
npm publish
```

## Exit Codes

The Go CLI uses specific exit codes:

- 0: Success
- 1: Usage/validation error
- 2: Authentication error
- 3: API error
- 4: Network/websocket failure
- 5: Not found (404)

## API Endpoints

- Default API: `https://api.anypayx.com`
- Default WebSocket: `wss://wss.anypayx.com`
- Override with `--api-base` / `ANYPAY_API_BASE`

## Unverified Endpoints

The following endpoints are marked as unverified (may not exist on current server):

- `/v1/api/account/payments` (from v1.0.0, host changed from api.anypayinc.com)
- `/v1/api/account/events` (from v1.0.0, host changed from api.anypayinc.com)

These are implemented with configurable hosts and clear error messages.
