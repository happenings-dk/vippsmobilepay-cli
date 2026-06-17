---
name: vippsmobilepay-cli
description: >
  Use when operating the Vipps MobilePay management & reporting APIs through the
  `vipps` CLI: sales units, merchant info, product orders (Management API);
  settlement/transaction data — funds, fees, payouts (Report API); order lines,
  VAT and sales context (Sales API); and donation records (Donations API).
  TRIGGER when the user mentions Vipps, MobilePay, `vipps`, a settlement/ledger,
  funds or fees, a payout/reconciliation, a sales unit or MSN, a product order,
  or donations.
---

# Vipps MobilePay CLI (`vipps`)

`vipps` is a command-line client for the Vipps MobilePay **management and
reporting** APIs (Management, Report, Sales, Donations). It exchanges your API
keys for an access token (cached and auto-refreshed) and prints JSON to
**stdout**; errors go to **stderr** with a non-zero exit code.

> This covers the accounting/management APIs — not the ePayment/Recurring APIs
> used to take payments.

## Auth

Requires a client id, client secret and Ocp-Apim-Subscription-Key (plus the
Merchant Serial Number for most calls). Log in once:

```bash
vipps login --client-id <id> --client-secret <secret> --subscription-key <key> --msn <msn>
vipps login --test                       # interactive prompt, test env
echo "id:secret:key" | vipps login       # piped
vipps whoami                             # active profile + verify
vipps token                              # mint/print the current access token
```

Stored in `~/.config/vippsmobilepay/config.yaml` (mode 0600). Env vars:
`VIPPS_CLIENT_ID`, `VIPPS_CLIENT_SECRET`, `VIPPS_SUBSCRIPTION_KEY`, `VIPPS_MSN`,
`VIPPS_PROFILE`, `VIPPS_BASE_URL`. Use `--test` for `apitest.vipps.no`.

## Output (for agents)

- Default output is pretty JSON; add `-c/--compact` for single-line.
- Pipe into `jq`. Always check the exit code; the error body is on stderr.

## Management API

```bash
vipps management sales-units                       # list sales units
vipps management sales-unit <msn>
vipps management merchant <scheme> <id>
vipps management merchant-sales-units <scheme> <id>
vipps management product-orders
vipps management product-order <productOrderId>
vipps management create-product-order -d '{...}'
vipps management delete-product-order <productOrderId>
vipps management price-packages
```

## Report API (funds, fees, payouts)

```bash
vipps report ledgers                               # list ledgers
vipps report by-date <ledgerId> funds <YYYY-MM-DD> # topic: funds | fees
vipps report feed <ledgerId> funds -q cursor=<c>   # paginated feed
```

## Sales API (order lines, VAT)

```bash
vipps sales ledger <ledgerId>
vipps sales by-date <ledgerId> <YYYY-MM-DD>
vipps sales by-reference <ledgerId> <reference>
vipps sales by-psp-reference <ledgerId> <pspReference>
```

## Donations API

```bash
vipps donations agreement <agreementId>
vipps donations stop <agreementId>
vipps donations payments
```

## Full API — raw passthrough

```bash
vipps api GET /management/v1/sales-units
vipps api GET /settlement/v1/ledgers
vipps api POST /management/v1/product-orders -d '{...}'
```

`-q key=value` (repeatable) adds query params; `-d '<json>'` / `-f key=value`
build a request body.

## Profiles (multiple sales units / environments)

```bash
vipps login -p test --test --client-id <id> --client-secret <secret> --subscription-key <key> --msn <msn>
vipps profile list          # active marked *
vipps profile use test      # switch
vipps -p test report ledgers
```

## Discoverability

`vipps --help` lists command groups; `vipps <group> --help` and
`vipps <group> <cmd> --help` show the endpoints and flags.
