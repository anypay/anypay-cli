<p align="center">
  <img src="docs/assets/banner.svg" alt="Anypay CLI — Anypay" width="100%" />
</p>

<p align="center">
  <a href="https://www.anypayx.com"><img src="https://img.shields.io/badge/Anypay-Bitcoin%20%26%20Stablecoin%20Payments-00AB55?style=for-the-badge&labelColor=161C24" alt="Anypay" /></a>
  <a href="https://npmjs.org/package/@anypay/cli"><img src="https://img.shields.io/npm/v/@anypay/cli.svg?style=for-the-badge" alt="Version" /></a>
  <a href="https://npmjs.org/package/@anypay/cli"><img src="https://img.shields.io/npm/dw/@anypay/cli.svg?style=for-the-badge" alt="Downloads" /></a>
  <a href="https://github.com/anypay/anypay-cli/blob/master/LICENSE"><img src="https://img.shields.io/npm/l/@anypay/cli.svg?style=for-the-badge" alt="MIT License" /></a>
</p>

<p align="center">
  <a href="https://www.anypayx.com">Website</a> ·
  <a href="https://www.anypayx.com/docs">Docs</a> ·
  <a href="https://api.anypayx.com/api">API</a> ·
  <a href="https://www.anypayx.com/walletbot">WalletBot</a> ·
  <a href="https://github.com/anypay">GitHub</a> ·
  <a href="https://www.npmjs.com/package/@anypay/cli">npm</a>
</p>

---

## What It Is & Purpose

**Anypay CLI** (`@anypay/cli`) is the official command-line interface for the Anypay payments platform. It enables developers to create crypto payment invoices, subscribe to real-time payment events, and automate Bitcoin, Ethereum, and stablecoin payment workflows directly from the terminal.

Built on the oclif framework and powered by the `@anypay/client` SDK, the CLI provides authenticated access to Anypay's invoice API, websocket event streams, and payment protocol endpoints. Use it to script payment requests, integrate invoices into CI/CD pipelines, monitor live transactions, and prototype Web3 checkout flows without writing custom integration code.

The CLI is part of the core Anypay developer toolkit alongside the TypeScript SDK, merchant dashboard, and WalletBot automation service.

## Why Use It

- **Instant invoice creation from any terminal** — Generate payment requests for Bitcoin, USDC, USDT, Ethereum, Solana, Polygon, XRPL, and 15+ other chains with a single command. No web UI required.
- **Real-time event streams** — Subscribe to invoice updates, payment confirmations, and app-level webhooks via WebSockets. Stream JSON events directly into your logs, monitoring tools, or automation scripts.
- **Self-hosting and CI/CD ready** — Override API endpoints to target your own Anypay deployment or development instance. Perfect for testing payment flows in staging before production rollout.
- **Minimal dependencies, maximum portability** — Pure Node.js CLI with no external services. Run it in Docker, GitHub Actions, cron jobs, or any environment with Node 12+.
- **QR code generation built-in** — Payment URIs render as terminal QR codes via `qrcode-terminal`, so wallets can scan and pay immediately from your screen.

**Who it's for:** Backend developers building crypto payment automation, DevOps engineers scripting invoice generation, Web3 app builders prototyping checkout flows, and merchants running headless point-of-sale systems.

**Where it fits:** The CLI sits between your terminal or automation scripts and the Anypay API, translating command-line flags into authenticated invoice requests, websocket subscriptions, and payment protocol interactions. It wraps the same `@anypay/client` SDK that powers the Anypay merchant dashboard and mobile apps.

## How It Works

<p align="center">
  <img src="docs/assets/architecture.svg" alt="How Anypay CLI works in the Anypay stack" width="100%" />
</p>

1. **Developer Terminal** — You run `anypay-cli` commands from your local shell, CI/CD pipeline, or server environment. Commands include `login`, `invoice create`, `request simple`, and `subscribe invoice`.

2. **anypay-cli Commands** — The CLI authenticates with your stored credentials (saved during `anypay-cli login`), validates flags with Zod schemas, and constructs API requests using the `@anypay/client` TypeScript SDK. For websocket commands, it opens persistent WSS connections.

3. **Anypay API & Websockets** — Your invoice creation hits `POST /api/v1/invoices` on `api.anypayx.com` (or your custom `--url` override). Subscribe commands connect to `wss://wss.anypayx.com` for real-time events. The API returns invoice metadata, payment URIs, QR codes, and status updates.

4. **Live Invoices & Webhooks** — Once an invoice is live, it appears in the merchant dashboard, can be paid by any supported wallet, and triggers webhook callbacks to your `--webhook_url`. The CLI streams payment confirmations as JSON to stdout, ready for logging or piping to other tools.

The entire flow is stateless except for the stored auth token in your local oclif config directory (`~/.config/anypay-cli`). Override the API base URL with `--api` or `--url` flags to target development or self-hosted Anypay instances.

## Quickstart / How to Use It

### Installation

```bash
npm install -g @anypay/cli
```

Verify installation:

```bash
anypay-cli --version
# @anypay/cli/0.4.1
```

### Authentication

Log in with your Anypay account to store credentials locally:

```bash
anypay-cli login --email=your-email@example.com --password=your-password
```

For custom or self-hosted Anypay instances, override the API URL:

```bash
anypay-cli login --email=ops@anypayx.com --api=https://api.yourinstance.com
```

Log out to remove stored credentials:

```bash
anypay-cli logout
```

### Create a Simple Payment Invoice

Request payment for USDC on Polygon to a specific address:

```bash
anypay-cli request simple \
  --chain MATIC \
  --asset USDC \
  --to 0xA77547a3fB82a5Fa4DB408144870B69c70906989 \
  --value 52.00 \
  --denomination USD \
  --memo "Invoice #12345" \
  --webhook_url https://yourapp.com/webhooks/payment
```

This command returns:

- Invoice UID
- Payment URI (BIP70-style and universal payment protocol)
- QR code rendered in your terminal
- Checkout URL for web payments

### Create an Invoice (Authenticated)

After `anypay-cli login`, create invoices with your stored credentials:

```bash
anypay-cli invoice create \
  --value 100.00 \
  --memo "Coffee purchase" \
  --webhook_url https://yourserver.com/invoice-paid
```

### Subscribe to Live Invoice Events

Create an invoice and subscribe to its real-time status updates:

```bash
anypay-cli subscribe invoice \
  --value 25.50 \
  --memo "Live event demo" | jq
```

This opens a WebSocket connection and streams JSON events (invoice created, payment detected, payment confirmed) until the invoice is settled or canceled.

### Subscribe to App-Level Events

Subscribe to all events for a specific Anypay app (like WalletBot):

```bash
anypay-cli subscribe app \
  --auth_token YOUR_APP_AUTH_TOKEN \
  --websocket_url wss://wss.anypayx.com | jq
```

Events include invoice updates, payment broadcasts, and webhook delivery confirmations.

### Override API Endpoint for Development

Point the CLI to your local or staging Anypay instance:

```bash
anypay-cli request simple \
  --chain BSV \
  --asset BSV \
  --to 1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa \
  --value 10.00 \
  --url http://localhost:5000
```

### Help & Command Reference

View all available commands:

```bash
anypay-cli help
```

View detailed help for a specific command:

```bash
anypay-cli help invoice create
anypay-cli help subscribe app
```

## Next Moves for Growth

1. **Add invoice cancel confirmation** — The `invoice cancel` command exists but is not yet documented in the README or tested in CI. Verify its behavior against the live API, add examples to this section, and create a Mocha test in `test/commands/invoice/cancel.test.ts` to ensure it properly invalidates unpaid invoices.

2. **Ship TypeScript definitions to npm** — `package.json` declares `"types": "dist/index.d.ts"` but the `dist/` folder is not committed to Git. Ensure `yarn build` runs in CI before `npm publish`, and confirm that `@anypay/cli` consumers can import types like `InvoiceCreateFlags` without errors. Add a type-checking test to CI.

3. **Document the subscribe commands more clearly** — The `subscribe invoice` and `subscribe app` commands both say "Request Payment for a Specific Coin" in their descriptions (copy-pasted from `request simple`). Update their help text in `src/commands/subscribe/*.ts` to accurately describe websocket event streaming, then regenerate docs with `oclif readme`.

4. **Publish a Homebrew formula** — The CLI is currently npm-only. Package it as a standalone binary with `oclif pack` or `pkg`, then submit a formula to Homebrew so macOS and Linux users can install with `brew install anypay-cli`. See [anypay-homebrew](https://github.com/anypay/anypay-homebrew) for the existing tap structure.

5. **Add E2E tests for websocket subscriptions** — The `test/` directory has basic command tests but does not cover live websocket scenarios. Add a test that creates a mock WSS server, subscribes to it via `subscribe invoice`, and verifies that JSON events are streamed correctly. Use the `ws` library's mock utilities to avoid flakiness.

## Anypay Ecosystem & License

**Anypay CLI** is part of [Anypay](https://www.anypayx.com) — Bitcoin & Stablecoin payments for business. Merchants and developers use Anypay to accept BTC, ETH, and stablecoins such as USDC, USDT, RLUSD, and NUSD through invoices, APIs, SDKs, webhooks, WooCommerce, and mobile POS.

| Project | Role |
| --- | --- |
| [anypay](https://github.com/anypay/anypay) | Invoice & payments platform / API (`@anypay/server`) |
| [anypay-sdk](https://github.com/anypay/anypay-sdk) | TypeScript SDK for browser & Node.js (`@anypay/client`) |
| [web3-checkout-vite](https://github.com/anypay/web3-checkout-vite) | Current checkout UI (`checkout.anypayx.com`) |
| [walletbot](https://github.com/anypay/walletbot) | Self-custody headless wallet (`@anypay/walletbot`) |
| [anypayx.com](https://github.com/anypay/anypayx.com) | Marketing site, merchant dashboard, and developer docs |
| [merchant-app](https://github.com/anypay/merchant-app) | iOS & Android point-of-sale |
| [anypay-woocommerce](https://github.com/anypay/anypay-woocommerce) | Official WooCommerce plugin |

### Related CLI & Developer Tools

| Project | Role |
| --- | --- |
| **[@anypay/cli](https://github.com/anypay/anypay-cli)** | **Official command-line interface (this repo)** |
| [@anypay/client](https://github.com/anypay/anypay-sdk) | TypeScript SDK used by the CLI and dashboards |
| [anypay-homebrew](https://github.com/anypay/anypay-homebrew) | Homebrew tap for `brew install anypay` (future) |

### License

**MIT License**

Copyright © Anypay Inc.

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

---

<p align="center">
  <a href="https://www.anypayx.com"><img src="https://raw.githubusercontent.com/anypay/anypayx.com/master/public/logo/logo_single.svg" alt="Anypay" width="56" /></a><br/>
  <sub>Bitcoin & Stablecoin Payments For Business · <a href="https://www.anypayx.com">anypayx.com</a> · <a href="https://x.com/xanypay">@xanypay</a></sub>
</p>
