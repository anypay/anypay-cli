<p align="center">
  <img src="docs/assets/banner.svg" alt="Anypay CLI — Anypay" width="100%" />
</p>

<p align="center">
  <a href="https://www.anypayx.com"><img src="https://img.shields.io/badge/Anypay-Bitcoin%20%26%20Stablecoin%20Payments-0077C0?style=for-the-badge&labelColor=161616" alt="Anypay" /></a>
  <a href="https://github.com/anypay/anypay-cli/releases"><img src="https://img.shields.io/github/v/release/anypay/anypay-cli?style=for-the-badge" alt="Release" /></a>
  <a href="https://npmjs.org/package/@anypay/cli"><img src="https://img.shields.io/npm/v/@anypay/cli.svg?style=for-the-badge" alt="npm Version" /></a>
  <a href="https://github.com/anypay/anypay-cli/blob/master/LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge" alt="MIT License" /></a>
</p>

<p align="center">
  <a href="https://www.anypayx.com">Website</a> ·
  <a href="https://www.anypayx.com/docs">Docs</a> ·
  <a href="https://api.anypayx.com/api">API</a> ·
  <a href="https://github.com/anypay">GitHub</a> ·
  <a href="https://www.npmjs.com/package/@anypay/cli">npm</a>
</p>

---

## Anypay CLI - Monorepo

This repository contains both the **canonical Go CLI** and the **legacy TypeScript CLI** for the Anypay payments platform.

### 🚀 Go CLI (Canonical)

The **Go implementation** is the **primary** and **recommended** CLI for Anypay. It is faster, more reliable, and includes all current and future features.

#### Installation

**Homebrew** (macOS/Linux):
```bash
brew install anypay/anypay/anypay
```

**Direct download** from [GitHub Releases](https://github.com/anypay/anypay-cli/releases)

**Build from source** (requires Go):
```bash
git clone https://github.com/anypay/anypay-cli.git
cd anypay-cli/go && go build -o anypay ./cmd/anypay
```

#### Quickstart

```bash
# Authenticate
anypay login --email=your-email@example.com

# Create an invoice (sends "amount" to POST /invoices)
anypay invoice create --amount 100

# Request payment for a specific coin
anypay request simple \
  --chain MATIC \
  --asset USDC \
  --to 0xYourAddress \
  --value 52.00

# Subscribe to live events
anypay subscribe app --auth-token YOUR_TOKEN
```

#### Commands

| Command | Description |
|---------|-------------|
| `anypay login` | Authenticate and save credentials |
| `anypay logout` | Remove stored credentials |
| `anypay invoice create` | Create a payment invoice |
| `anypay invoice cancel` | Cancel an invoice by UID |
| `anypay request simple` | Create a coin-specific payment request with QR code |
| `anypay subscribe app` | Stream real-time app/account events via websocket |
| `anypay subscribe invoice` | Stream events for a specific invoice |
| `anypay token` | Print the current access token |
| `anypay payments list` | List account payments (v1 endpoint) |
| `anypay events list` | List account events (v1 endpoint) |
| `anypay logs` | Stream account events (alias of subscribe app) |

Run `anypay help` or `anypay help <command>` for detailed usage.

> **Deprecated:** `anypay invoice create --value` (and `-v`) still works as an alias for `--amount`, but prints a deprecation warning. Use `--amount`.

---

### 📦 TypeScript CLI (Legacy)

The **TypeScript CLI** is still published to npm as `@anypay/cli` and remains functional for existing integrations. However, **new features and fixes will only be added to the Go CLI**.

#### Installation

```bash
npm install -g @anypay/cli
```

#### Usage

```bash
anypay-cli login --email=your-email@example.com
anypay-cli invoice create --value 100
```

See the [TypeScript README](ts/README.md) for full documentation of the legacy CLI.

---

## Monorepo Structure

```
anypay-cli/
├── go/                     # Go CLI (canonical)
│   ├── cmd/anypay/        # Main entrypoint
│   ├── internal/          # API client, config, commands, UI, websockets
│   ├── go.mod
│   └── ...
├── ts/                     # TypeScript CLI (legacy npm package)
│   ├── src/
│   ├── package.json       # @anypay/cli
│   └── ...
├── docs/                   # Shared documentation and assets
├── .github/workflows/      # CI for both Go and TypeScript
├── .goreleaser.yaml        # Go release configuration
└── README.md              # This file
```

---

## Development

### Go CLI

```bash
cd go

# Install dependencies
go mod download

# Run tests
go test ./...

# Run with race detector
go test -race ./...

# Build
go build ./cmd/anypay

# Run locally
./anypay --help
```

### TypeScript CLI

```bash
cd ts

# Install dependencies
npm install

# Run tests
npm test

# Build
npm run build

# Run locally
./bin/run --help
```

---

## Configuration

The CLI stores credentials in `~/.anypay/auth.json` with restricted file permissions (0600). Both the Go and TypeScript CLIs use the same credential format for compatibility.

### Environment Variables

| Variable | Description |
|----------|-------------|
| `ANYPAY_API_BASE` | API base URL (default: `https://api.anypayx.com`) |
| `ANYPAY_AUTH_TOKEN` | Override stored authentication token |
| `ANYPAY_WEBSOCKET_URL` | Websocket URL (default: `wss://wss.anypayx.com`) |
| `ANYPAY_CONFIG_DIR` | Config directory (default: `$HOME/.anypay`) |
| `ANYPAY_JSON` | Output JSON format (set to `1` or `true`) |

---

## Contributing

Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

Ensure tests pass before submitting:

```bash
# Go tests
cd go && go test ./...

# TypeScript tests
cd ts && npm test
```

---

## License

**MIT License**

Copyright © Anypay Inc.

See [LICENSE](LICENSE) for full text.

---

## Related Projects

| Project | Description |
|---------|-------------|
| [anypay](https://github.com/anypay/anypay) | Invoice & payments platform API |
| [anypay-sdk](https://github.com/anypay/anypay-sdk) | TypeScript SDK (`@anypay/client`) |
| [web3-checkout-vite](https://github.com/anypay/web3-checkout-vite) | Web checkout UI |
| [walletbot](https://github.com/anypay/walletbot) | Self-custody headless wallet |
| [anypayx.com](https://github.com/anypay/anypayx.com) | Marketing site & merchant dashboard |

---

<p align="center">
  <a href="https://www.anypayx.com"><img src="docs/assets/logo.svg" alt="Anypay" width="56" /></a><br/>
  <sub>Bitcoin & Stablecoin Payments For Business · <a href="https://www.anypayx.com">anypayx.com</a> · <a href="https://x.com/xanypay">@xanypay</a></sub>
</p>
