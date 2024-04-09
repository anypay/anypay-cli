anypay-cli
=================

Anypay Enterprise Payments Platform CLI

[![anypay](https://img.shields.io/badge/cli-oclif-brightgreen.svg)](https://anypay.dev)
[![Version](https://img.shields.io/npm/v/anypay-cli.svg)](https://npmjs.org/package/anypay-cli)
[![CircleCI](https://circleci.com/gh/anypay/anypay-cli/tree/main.svg?style=shield)](https://circleci.com/gh/anypay/anypay-cli/tree/main)
[![Downloads/week](https://img.shields.io/npm/dw/anypay-cli.svg)](https://npmjs.org/package/anypay-cli)
[![License](https://img.shields.io/npm/l/anypay-cli.svg)](https://github.com/anypay/anypay-cli/blob/main/package.json)

<!-- toc -->
* [Usage](#usage)
* [Commands](#commands)
<!-- tocstop -->
# Usage
<!-- usage -->
```sh-session
$ npm install -g anypay-cli
$ anypay COMMAND
running command...
$ anypay (--version)
anypay-cli/0.3.3 darwin-arm64 node-v18.18.2
$ anypay --help [COMMAND]
USAGE
  $ anypay COMMAND
...
```
<!-- usagestop -->
# Commands
<!-- commands -->
* [`anypay help [COMMANDS]`](#anypay-help-commands)
* [`anypay invoice create`](#anypay-invoice-create)
* [`anypay login`](#anypay-login)
* [`anypay logout`](#anypay-logout)
* [`anypay request simple`](#anypay-request-simple)
* [`anypay subscribe app`](#anypay-subscribe-app)
* [`anypay subscribe invoice`](#anypay-subscribe-invoice)

## `anypay help [COMMANDS]`

Display help for anypay.

```
USAGE
  $ anypay help [COMMANDS] [-n]

ARGUMENTS
  COMMANDS  Command to show help for.

FLAGS
  -n, --nested-commands  Include all nested commands in the output.

DESCRIPTION
  Display help for anypay.
```

_See code: [@oclif/plugin-help](https://github.com/oclif/plugin-help/blob/v5.2.20/src/commands/help.ts)_

## `anypay invoice create`

Request Payment for a Specific Coin to a Single Address

```
USAGE
  $ anypay invoice create -v <value> [-w <value>] [-r <value>] [-m <value>]

FLAGS
  -m, --memo=<value>          Memo to be displayed in supported wallets
  -r, --redirect_url=<value>  URL to redirect paying user in the web checkout
  -v, --value=<value>         (required) Amount to collect in terms of denomination
  -w, --webhook_url=<value>   URL to send invoice update webhook events

DESCRIPTION
  Request Payment for a Specific Coin to a Single Address

EXAMPLES
  $ anypay request simple --chain MATIC --currency USDC --denomination=USD --amount=52.00 --address=0xA77547a3fB82a5Fa4DB408144870B69c70906989
```

_See code: [src/commands/invoice/create.ts](https://github.com/anypay/anypay-cli/blob/v0.3.3/src/commands/invoice/create.ts)_

## `anypay login`

Authenticates with an anypay server and save your account access tokens

```
USAGE
  $ anypay login [-e <value>] [-p <value>] [-a <value>]

FLAGS
  -a, --api=<value>       [default: https://api.anypayx.com] API Base URL
  -e, --email=<value>     Existing Anypay Account Email Address
  -p, --password=<value>  Anypay Account Password

DESCRIPTION
  Authenticates with an anypay server and save your account access tokens

EXAMPLES
  $ anypay login --email=ops@anypayx.com
```

_See code: [src/commands/login.ts](https://github.com/anypay/anypay-cli/blob/v0.3.3/src/commands/login.ts)_

## `anypay logout`

Removes account access tokens from local config file

```
USAGE
  $ anypay logout

DESCRIPTION
  Removes account access tokens from local config file

EXAMPLES
  $ anypay logout
```

_See code: [src/commands/logout.ts](https://github.com/anypay/anypay-cli/blob/v0.3.3/src/commands/logout.ts)_

## `anypay request simple`

Request Payment for a Specific Coin to a Single Address

```
USAGE
  $ anypay request simple -a <value> -c <value> -v <value> -t <value> [-d <value>] [-w <value>] [-r <value>] [-m
    <value>] [-u <value>] [-k <value>]

FLAGS
  -a, --asset=<value>         (required) BSV, DASH, USDC, etc
  -c, --chain=<value>         (required) BSV, MATIC, SOL, etc
  -d, --denomination=<value>  [default: USD] USD, EUR, JPY, CNY, etc
  -k, --apikey=<value>        Anypay API Key
  -m, --memo=<value>          Memo to be displayed in supported wallets
  -r, --redirect_url=<value>  URL to redirect paying user in the web checkout
  -t, --to=<value>            (required) Address or script to receive payment
  -u, --url=<value>           URL of Anypay API for Self-Hosting or Development
  -v, --value=<value>         (required) Amount to collect in terms of denomination
  -w, --webhook_url=<value>   URL to send invoice update webhook events

DESCRIPTION
  Request Payment for a Specific Coin to a Single Address

EXAMPLES
  $ anypay request simple --chain MATIC --currency USDC --denomination=USD --amount=52.00 --address=0xA77547a3fB82a5Fa4DB408144870B69c70906989
```

_See code: [src/commands/request/simple.ts](https://github.com/anypay/anypay-cli/blob/v0.3.3/src/commands/request/simple.ts)_

## `anypay subscribe app`

Subscribe to Event Stream for a Specific Anypay App

```
USAGE
  $ anypay subscribe app -t <value> [-w <value>]

FLAGS
  -t, --auth_token=<value>     (required) Auth token for your anypay app (such as wallet bot app, etc)
  -w, --websocket_url=<value>  [default: wss://wss.anypayx.com] URL of Anypay websocket server to connect

DESCRIPTION
  Subscribe to Event Stream for a Specific Anypay App

EXAMPLES
  $ anypay-cli subscribe app --auth-token=YOUR_AUTH_TOKEN | jq
```

_See code: [src/commands/subscribe/app.ts](https://github.com/anypay/anypay-cli/blob/v0.3.3/src/commands/subscribe/app.ts)_

## `anypay subscribe invoice`

Request Payment for a Specific Coin to a Single Address

```
USAGE
  $ anypay subscribe invoice -v <value> [-w <value>] [-r <value>] [-m <value>]

FLAGS
  -m, --memo=<value>          Memo to be displayed in supported wallets
  -r, --redirect_url=<value>  URL to redirect paying user in the web checkout
  -v, --value=<value>         (required) Amount to collect in terms of denomination
  -w, --webhook_url=<value>   URL to send invoice update webhook events

DESCRIPTION
  Request Payment for a Specific Coin to a Single Address

EXAMPLES
  $ anypay request simple --chain MATIC --currency USDC --denomination=USD --amount=52.00 --address=0xA77547a3fB82a5Fa4DB408144870B69c70906989
```

_See code: [src/commands/subscribe/invoice.ts](https://github.com/anypay/anypay-cli/blob/v0.3.3/src/commands/subscribe/invoice.ts)_
<!-- commandsstop -->
