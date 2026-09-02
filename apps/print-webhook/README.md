# print-webhook

Self-hosted HTTP service that prints one USB ESC/POS printer from a webhook.

`POST /print` with `{ "template", "data" }`, `Authorization: Bearer <token>`,
and `Idempotency-Key`. The process sits next to the printer, loads templates
from a directory, and writes through the Go driver.

## Run

Development (prefixed variables):

```bash
export ENV=development
export APP_TOKEN=change-me
export APP_TEMPLATE_DIR=./templates
go run ./cmd/print-webhook
```

Production uses unprefixed `TOKEN`, `TEMPLATE_DIR`, `HOST`, `PORT`, and
`PRINT_TIMEOUT_MS`. See `env.example.dev` and `env.example.server`.

The process exits if the token or template directory is missing, or if no USB
printer-class device is found.

## systemd

User service (recommended on the machine next to the printer):

```bash
./contrib/systemd/install-user.sh
systemctl --user status print-webhook
journalctl --user -u print-webhook -f
```

The installer builds `~/.local/bin/print-webhook`, writes
`~/.config/print-webhook/env` on first run, and enables
`~/.config/systemd/user/print-webhook.service`.

System service: copy `contrib/systemd/print-webhook.service` to
`/etc/systemd/system/`, install the binary to `/usr/local/bin/print-webhook`,
and put unprefixed variables in `/etc/print-webhook/env`.

## HTTP

| Method | Path | Notes |
| --- | --- | --- |
| `GET` | `/healthz` | Process liveness only; does not touch the printer |
| `POST` | `/print` | Renders `TEMPLATE_DIR/<name>.json` and prints synchronously |

Success: `{ "ok": true, "duplicate": false }`. A repeated idempotency key
returns `duplicate: true` without printing. Errors use
`{ "ok": false, "error": { "code", "message" } }` with `401` / `400` / `503`.

```bash
curl -X POST http://127.0.0.1:8787/print \
  -H 'Authorization: Bearer change-me' \
  -H 'Idempotency-Key: order-1' \
  -H 'Content-Type: application/json' \
  -d '{"template":"receipt","data":{"orderNumber":"ORD-1","total":17.5}}'
```

A starter template lives in `templates/receipt.json`.
