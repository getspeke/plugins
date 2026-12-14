#!/usr/bin/env bash
# Full contributor checks. Only the example and schema tests need extra tools.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
unformatted=$(gofmt -l .)
if [[ -n $unformatted ]]; then
  printf 'Run gofmt on:\n%s\n' "$unformatted" >&2
  exit 1
fi
for module in . examples/revenue; do
  (
    cd "$module"
    go vet ./...
    go test -count=1 -race ./...
    go build -o "$tmp/" ./...
  )
done

cli=$tmp/speke-plugin
"$cli" init "$tmp/issues"
"$cli" test "$tmp/issues/plugin.json" "$tmp/issues/fixture.json"
for plugin in incident-io confluence; do
  "$cli" test "catalog/$plugin.json" "fixtures/$plugin.json"
done

"$cli" tab init "$tmp/starter"
manifest=$tmp/starter/plugin.json
fixture=$tmp/starter/fixture.json
"$cli" tab validate "$manifest"
"$cli" tab test "$manifest" "$fixture"
"$cli" tab schema > "$tmp/manifest.schema.json"
"$cli" tab schema response > "$tmp/response.schema.json"
cmp "$tmp/manifest.schema.json" tab/manifest.schema.json
cmp "$tmp/response.schema.json" tab/response.schema.json
sed 's/"barChart"/"script"/' "$manifest" > "$tmp/invalid.json"
sed 's/"7d"/"90d"/' "$fixture" > "$tmp/invalid-fixture.json"
if "$cli" tab validate "$tmp/invalid.json" || "$cli" tab test "$manifest" "$tmp/invalid-fixture.json"; then
  echo "accepted invalid CLI input" >&2
  exit 1
fi
uv run --no-project --with jsonschema==4.26.0 python scripts/schema_test.py
./examples/revenue/demo.sh --test
