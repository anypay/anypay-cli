<p align="center">
  <img src="docs/assets/banner.svg" alt="Anypay Go SDK — Anypay" width="100%" />
</p>

<p align="center">
  <a href="https://www.anypayx.com"><img src="https://img.shields.io/badge/Anypay-Bitcoin%20%26%20Stablecoin%20Payments-00AB55?style=for-the-badge&labelColor=161C24" alt="Anypay" /></a>
  <img src="https://img.shields.io/badge/Go-1.14+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.14+" />
  <img src="https://img.shields.io/badge/License-See_Repo-161C24?style=for-the-badge" alt="License" />
</p>

<p align="center">
  <a href="https://www.anypayx.com">Website</a> ·
  <a href="https://www.anypayx.com/docs">Docs</a> ·
  <a href="https://api.anypayx.com/api">API</a> ·
  <a href="https://www.anypayx.com/walletbot">WalletBot</a> ·
  <a href="https://github.com/anypay">GitHub</a>
</p>

---

## What It Is &amp; Purpose

**Anypay Go SDK** (`anypay-golang`) is the official Go client and toolkit for the Anypay invoice and payment platform. It provides both a command-line interface (CLI) for merchants and developers, and a lightweight Go HTTP server for integrating Anypay payment capabilities into Go applications.

The SDK enables Go developers to create long-lived invoices, authenticate with the Anypay API, query invoice status, and build custom payment workflows—all while leveraging Go's performance, concurrency, and type safety. It wraps the core Anypay APIs in idiomatic Go packages and includes ready-to-run server and CLI examples.

Built for Go 1.14+, this repository gives developers the tools to accept Bitcoin, Ethereum, and stablecoins (USDC, USDT, RLUSD, NUSD) through simple, type-safe function calls rather than raw HTTP requests.

## Why Use It

**Anypay Go SDK** bridges the gap between Go applications and the Anypay payment ecosystem. Instead of manually constructing API requests, signing authentication headers, and parsing JSON responses, developers import this SDK and call native Go functions.

- **Who it's for:** Backend engineers building payment servers, POS systems, invoice generators, or financial tooling in Go; DevOps teams running automated invoice workflows; and merchants needing a CLI to manage Anypay invoices without leaving the terminal.
- **Where it fits:** This SDK sits between your Go application code and the Anypay Invoice API (`api.anypayinc.com`, `api.anypayx.com`). It complements the core [anypay](https://github.com/anypay/anypay) platform, [anypay-sdk](https://github.com/anypay/anypay-sdk) (TypeScript), and [web3-checkout-vite](https://github.com/anypay/web3-checkout-vite) (checkout UI). Use it when you need server-side invoice creation in Go, or when you want to script Anypay operations from the command line.

**Key benefits:**

- **CLI first-class:** Log in, create invoices, and query payments from the shell—no browser or Node.js required.
- **Minimal dependencies:** Uses Gin for HTTP routing, GORM for database access, Cobra for CLI commands, and standard Go crypto—battle-tested, well-maintained libraries.
- **Server-ready:** Drop the included HTTP server into your infrastructure to expose invoice endpoints with database persistence (Postgres via GORM).
- **Type safety:** Strong typing on invoice parameters, UIDs, amounts, and currencies reduces runtime errors and improves maintainability.

## How It Works

<p align="center">
  <img src="docs/assets/architecture.svg" alt="How Anypay Go SDK works in the Anypay stack" width="100%" />
</p>

The **Anypay Go SDK** follows a four-stage data flow:

1. **Go App Code** — Your backend server or CLI command calls SDK functions (`longlived.CreateLongLivedInvoice`, authentication helpers) with strongly typed parameters (currency, amount, credentials).

2. **Anypay SDK (this library)** — The Go SDK constructs the HTTP request (headers, authentication, JSON payload), sends it to the Anypay API, and deserializes the response into Go structs (`LongLivedInvoice`, `Invoice`).

3. **Invoice API** — Anypay's invoice service (`api.anypayinc.com`, `api.anypayx.com`) receives the request, validates credentials, creates the invoice record, and returns a unique invoice UID. If webhooks are configured, Anypay notifies your backend when the invoice is paid.

4. **Payment Confirmed** — The customer pays the invoice with Bitcoin, Ethereum, or a supported stablecoin. Anypay confirms the on-chain transaction, marks the invoice as paid, and (if configured) sends settlement funds to your merchant wallet. Your Go server receives the confirmation via webhook or polling.

The included server (`server.go`) demonstrates a minimal Gin app that queries invoices by UID and creates long-lived invoices via POST. The CLI (`cli.go`, `cmd/`) provides `anypay login` for access-token storage and `anypay long_lived_invoice` for scripted invoice creation.

## Quickstart / How to Use It

> **Note:** Commands below are verified from this repository's `go.mod`, source code, and CLI structure. Go 1.14+ is required. For production, upgrade to a [supported Go version](https://go.dev/doc/devel/release).

### 1. Clone and Install

```bash
git clone https://github.com/anypay/anypay-golang.git
cd anypay-golang
go mod download
```

### 2. Build the CLI

```bash
go build -o bin/anypay cli.go
```

The binary is now at `bin/anypay`.

### 3. Authenticate with Anypay (CLI)

```bash
./bin/anypay login
```

Prompts for your Anypay email and password. Stores an access token in `~/.anypay/auth.json` for subsequent commands. Uses HTTP Basic Auth with `api.anypayinc.com/access_tokens`.

### 4. Create a Long-Lived Invoice (CLI)

```bash
./bin/anypay long_lived_invoice --currency USD --amount 100.00
```

Returns a `LongLivedInvoice` struct with a unique UID. The invoice does not expire and can be shared for recurring or manual payments.

### 5. Run the HTTP Server

Create a `.env` file in the repository root:

```bash
DATABASE_URL=postgres://user:password@localhost/anypay_dev
PORT=8080
```

Then start the server:

```bash
go run server.go
```

**Endpoints:**

- `GET /invoices/:uid` — Query an invoice by UID. Returns `{"invoice": {...}}` or `{"error": "invoice not found"}`.
- `POST /long_lived_invoices` — Create a new long-lived invoice. Currently uses hardcoded params (`USD`, `6740.51`) in the handler—customize `server.go` to accept JSON request bodies.

### 6. Use the SDK in Your Go App

```go
package main

import (
    "fmt"
    "github.com/anypay/anypay-golang/longlived"
)

func main() {
    params := longlived.LongLivedInvoiceParams{
        Currency: "USD",
        Amount:   50.00,
    }
    invoice := longlived.CreateLongLivedInvoice(params)
    fmt.Printf("Invoice UID: %s\n", invoice.Uid)
}
```

The `longlived` package generates a UUID and returns a struct—currently a local operation. To persist to Anypay's API, wire in HTTP calls using the patterns in `cmd/long_lived_invoice.go` and `cmd/login.go`.

### 7. Database Migrations

The server uses GORM with a `gorm.Model`-based `Invoice` struct. Run your Postgres instance and ensure `DATABASE_URL` points to it. GORM auto-migrates on first use, but for production, consider explicit migration tooling.

## Next Moves for Growth

**Anypay Go SDK** is functional but has room for modernization and feature expansion. Here are **5 high-leverage, grounded improvements** based on the current state:

1. **Upgrade Go version and dependencies** — Go 1.14 is [end-of-life](https://go.dev/doc/devel/release). Bump `go.mod` to Go 1.21+ and update dependencies (Gin 1.6 → 1.9+, GORM 1.9 → 1.25+). This fixes security vulnerabilities, enables generics, and improves error handling. Test on Go 1.21 and update CI workflows if present.

2. **Add comprehensive tests** — There are currently **zero** `*_test.go` files. Write unit tests for `longlived.CreateLongLivedInvoice()`, integration tests for the CLI commands (`login`, `long_lived_invoice`), and HTTP tests for the server endpoints. Use Go's built-in `testing` package and `httptest` for server tests. Aim for >70% coverage on the core SDK and CLI paths.

3. **Document API endpoints and wire up real Anypay calls** — The server's `POST /long_lived_invoices` route currently uses hardcoded values and calls a local struct constructor. Connect it to the actual Anypay API (`api.anypayx.com/v1/invoices` or the OpenAPI schema at `api.anypayx.com/api`). Add environment variables or config for the API base URL, access token, and webhook secrets. Document the full request/response schemas in the README and inline code comments.

4. **CLI polish: config file, better error messages, and usage examples** — The `login` command writes to `~/.anypay/auth.json`, but other commands don't yet read from it. Centralize config loading (Viper or a simple JSON/YAML parser), surface HTTP errors instead of generic logs, and add `--help` examples for every command. Consider subcommands like `anypay invoice list`, `anypay invoice get <uid>`, and `anypay webhooks verify`.

5. **CI/CD and release automation** — Set up GitHub Actions to run `go test ./...`, `go vet`, and `golangci-lint` on every push and PR. Add a release workflow that builds cross-platform binaries (Linux, macOS, Windows) and publishes them as GitHub Releases. Tag semver versions (`v1.0.0`) and generate a changelog from commit messages. This makes the SDK discoverable and trustworthy for external developers.

**Honorable mentions:** Add webhooks signature verification helpers, support for query filters (date ranges, status), Dockerfile for containerized deployment, and OpenAPI client generation from the Anypay spec.

## Anypay Ecosystem &amp; License

**Anypay Go SDK** is part of [Anypay](https://www.anypayx.com) — Bitcoin &amp; Stablecoin payments for business. Merchants and developers use Anypay to accept BTC, ETH, and stablecoins such as USDC, USDT, RLUSD, and NUSD through invoices, APIs, SDKs, webhooks, WooCommerce, and mobile POS.

| Project | Role |
| --- | --- |
| [anypay](https://github.com/anypay/anypay) | Invoice &amp; payments platform / API (`@anypay/server`) |
| [anypay-sdk](https://github.com/anypay/anypay-sdk) | TypeScript SDK for browser &amp; Node.js (`@anypay/client`) |
| [web3-checkout-vite](https://github.com/anypay/web3-checkout-vite) | Current checkout UI (`checkout.anypayx.com`) |
| [walletbot](https://github.com/anypay/walletbot) | Self-custody headless wallet (`@anypay/walletbot`) |
| [anypayx.com](https://github.com/anypay/anypayx.com) | Marketing site, merchant dashboard, and developer docs |
| [merchant-app](https://github.com/anypay/merchant-app) | iOS &amp; Android point-of-sale |
| [anypay-woocommerce](https://github.com/anypay/anypay-woocommerce) | Official WooCommerce plugin |

**Related Go / server repos:**

| Project | Role |
| --- | --- |
| [anypay-golang](https://github.com/anypay/anypay-golang) | This SDK — Go client, CLI, and server |
| [anypay](https://github.com/anypay/anypay) | Core platform (Node.js / TypeScript) — invoices, webhooks, database |

**License:** This repository does not currently contain a `LICENSE` file. The copyright header in `cmd/long_lived_invoice.go` and `longlived/longlived.go` states `Copyright 2020 Anypay Inc. All rights reserved.` Until an open-source license (MIT, Apache 2.0, GPL) is added, the code is **proprietary**. For usage questions, contact the maintainers or visit [anypayx.com](https://www.anypayx.com).

---

<p align="center">
  <a href="https://www.anypayx.com"><img src="https://raw.githubusercontent.com/anypay/anypayx.com/master/public/logo/logo_single.svg" alt="Anypay" width="56" /></a><br/>
  <sub>Bitcoin &amp; Stablecoin Payments For Business · <a href="https://www.anypayx.com">anypayx.com</a> · <a href="https://x.com/xanypay">@xanypay</a></sub>
</p>
