#!/usr/bin/env bash
# Copyright (c) 2026 morden-escpos-contributors
# SPDX-License-Identifier: MIT
set -euo pipefail

script_dir="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$script_dir/../.." && pwd)"
repo="$(cd "$root/../.." && pwd)"
bin_dir="${XDG_BIN_HOME:-$HOME/.local/bin}"
config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/print-webhook"
unit_dir="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
templates_dir="$root/templates"
unit_src="$root/contrib/systemd/print-webhook.user.service"

mkdir -p "$bin_dir" "$config_dir" "$unit_dir"

if [[ ! -f "$config_dir/env" ]]; then
  token="$(openssl rand -hex 16 2>/dev/null || python -c 'import secrets; print(secrets.token_hex(16))')"
  cat >"$config_dir/env" <<EOF
TOKEN=$token
TEMPLATE_DIR=$templates_dir
HOST=127.0.0.1
PORT=8787
PRINT_TIMEOUT_MS=30000
EOF
  chmod 600 "$config_dir/env"
  echo "wrote $config_dir/env"
else
  echo "kept existing $config_dir/env"
fi

echo "building print-webhook"
cd "$repo"
CGO_ENABLED=1 go build -o "$bin_dir/print-webhook" ./apps/print-webhook/cmd/print-webhook

install -m 0644 "$unit_src" "$unit_dir/print-webhook.service"
systemctl --user daemon-reload
systemctl --user enable --now print-webhook.service
systemctl --user --no-pager --full status print-webhook.service || true
