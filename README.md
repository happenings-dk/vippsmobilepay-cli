# vipps — Vipps MobilePay CLI

A command-line client for the Vipps MobilePay **management and reporting** APIs
— [Management](https://developer.vippsmobilepay.com/docs/APIs/management-api/),
[Report](https://developer.vippsmobilepay.com/docs/APIs/report-api/),
[Sales](https://developer.vippsmobilepay.com/docs/APIs/sales-api/) and Donations.
Built with Go + Cobra: access-token auth handled for you, JSON-first output,
multi-account profiles, an embedded agent skill, and over-the-air self-update.

> Covers the accounting/management APIs (sales units, settlements, funds, fees,
> payouts, order lines, donations) — not the ePayment/Recurring payment APIs.

```bash
vipps login --client-id <id> --client-secret <secret> --subscription-key <key> --msn <msn>
vipps report ledgers
vipps report by-date <ledgerId> funds 2026-06-01 -c | jq .
vipps update
```

## Install

### One-liner (recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/happenings-dk/vippsmobilepay-cli/main/scripts/install.sh | bash
```

Installs the `vipps` binary to `~/.local/bin` (prebuilt release asset →
`go install` → source build) and wires the `vippsmobilepay-cli` skill into every
coding agent.

### With Go

```bash
go install github.com/happenings-dk/vippsmobilepay-cli/cmd/vipps@latest
vipps skill install
```

### From source

```bash
git clone https://github.com/happenings-dk/vippsmobilepay-cli.git
cd vippsmobilepay-cli && make install
```

```mermaid
flowchart TD
    A["curl … | bash  /  make install"] --> B{Prebuilt release<br/>asset for OS·arch?}
    B -- yes --> C["download + extract vipps"]
    B -- no --> D{Go toolchain?}
    D -- yes --> E["go install …/cmd/vipps@latest"]
    D -- no --> F["clone + go build"]
    C --> G["vipps on PATH"]
    E --> G
    F --> G
    G --> H["vipps skill install<br/>(embedded skill)"]
    H --> I["Claude Code · Codex · Gemini · ~/.agents"]
```

## Setup & authentication

The APIs use an access token minted from your **client id**, **client secret**
and **Ocp-Apim-Subscription-Key** (plus the **Merchant Serial Number** for most
calls). `vipps` mints, caches and refreshes the token for you. Log in once:

```bash
vipps login --client-id <id> --client-secret <secret> --subscription-key <key> --msn <msn>
vipps login --test                         # interactive prompts, test env
echo "id:secret:key" | vipps login         # piped
vipps whoami                               # active profile + verify
vipps token                                # print the current access token
vipps logout
```

Credentials and the cached token live in `~/.config/vippsmobilepay/config.yaml`
(mode `0600`). Each value resolves independently:

```mermaid
flowchart LR
    subgraph R["per-value resolution"]
      direction TB
      F["--flag"] --> EV["env var"] --> PR["selected profile"] --> DEF["default"]
    end
    P["profile = --profile / VIPPS_PROFILE / current / 'default'"] --> R
    R --> C["client_id · client_secret · subscription_key · msn · base_url"]
    C --> T["access token (minted + cached)"]
```

Env vars: `VIPPS_CLIENT_ID`, `VIPPS_CLIENT_SECRET`, `VIPPS_SUBSCRIPTION_KEY`,
`VIPPS_MSN`, `VIPPS_PROFILE`, `VIPPS_BASE_URL`. Use `--test` for `apitest.vipps.no`.

### Multiple sales units / environments (profiles)

```bash
vipps login -p test --test --client-id <id> --client-secret <secret> --subscription-key <key> --msn <msn>
vipps profile list          # active one marked *
vipps profile use test      # switch
vipps -p test report ledgers
```

## Commands

| Group | Commands |
|---|---|
| `management` (`mgmt`) | `sales-units`, `sales-unit <msn>`, `merchant <scheme> <id>`, `merchant-sales-units <scheme> <id>`, `product-orders`, `product-order <id>`, `create-product-order`, `delete-product-order <id>`, `price-packages` |
| `report` | `ledgers`, `by-date <ledgerId> <topic> <date>`, `feed <ledgerId> <topic>` (topic: `funds`\|`fees`) |
| `sales` | `ledger <ledgerId>`, `by-date <ledgerId> <date>`, `by-reference <ledgerId> <ref>`, `by-psp-reference <ledgerId> <pspRef>` |
| `donations` | `agreement <id>`, `stop <id>`, `payments` |
| `token` | mint/print the access token |
| `login` / `logout` / `whoami` | authentication |
| `profile` | manage / switch accounts |
| `skill` | install/update the agent skill |
| `update` | over-the-air self-update |
| `api` | raw passthrough to any endpoint |

### Shared flags

- `-q, --query key=value` (repeatable) — query params (paging/filtering).
- `-d, --data '<json>'` / `-f, --field key=value` (repeatable) — request body.
- `-c, --compact` — single-line JSON.

## Output (agent-friendly)

JSON to **stdout**; errors to **stderr** with a non-zero exit code. Pipe into `jq`.

## Full API — raw passthrough

```bash
vipps api GET /management/v1/sales-units
vipps api GET /settlement/v1/ledgers
vipps api POST /management/v1/product-orders -d '{...}'
```

## Over-the-air updates

```bash
vipps update          # download latest release binary, verify checksum, swap in place
vipps update --check
```

Falls back to `go install` when no release asset matches, and refreshes the
embedded agent skill afterward. Release by tagging: `git tag v0.1.0 && git push origin v0.1.0`.

## Agent skill

`vipps` embeds a `vippsmobilepay-cli` skill and installs it into detected agents
(idempotent, marker-delimited):

| Agent | Location |
|---|---|
| Claude Code | `~/.claude/skills/vippsmobilepay-cli/SKILL.md` |
| Codex | managed block in `~/.codex/AGENTS.md` |
| Gemini CLI | managed block in `~/.gemini/GEMINI.md` |
| Canonical mirror | `~/.agents/skills/vippsmobilepay-cli.md` |

```bash
vipps skill install
vipps skill uninstall
vipps skill show
```

## License

[MIT](./LICENSE).

This is an unofficial, community-maintained client and is not affiliated with
or endorsed by Vipps MobilePay.
