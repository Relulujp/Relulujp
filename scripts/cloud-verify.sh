#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

(cd readme && CGO_ENABLED=0 go test ./...)

mkdir -p "$tmp_dir/readme"
cp readme/glyphs.json readme/content.json "$tmp_dir/readme/"
(cd readme && CGO_ENABLED=0 go run ./cmd/build -root "$tmp_dir")

diff -u README.md "$tmp_dir/README.md"
diff -ru assets "$tmp_dir/assets"

echo "[Relulujp] cloud-verify: PASS"
