# Speke plugins

Build a Speke card or a [native channel tab](tab/README.md) from a JSON response. The kit includes an offline CLI, a Go package, an issue tracker starter and the Confluence Cloud and incident.io plugins. Plugins are JSON data. The CLI reads local files, needs no credentials and makes no service requests.

## Add a Revenue tab to #data

Use Go 1.25.7 or later from a clone of this repository. Run these commands without a database, credentials or a running Speke server.

```sh
go run ./cmd/speke-plugin tab init my-revenue
go run ./cmd/speke-plugin tab validate my-revenue/plugin.json
go run ./cmd/speke-plugin tab test my-revenue/plugin.json my-revenue/fixture.json
```

The [author guide](tab/README.md) covers the UI library, JSON schemas, Go types and agent handoff. The [separate example provider](examples/revenue/README.md) runs a synthetic PostgreSQL ledger and serves authenticated metrics. The CLI only checks local files. Installation requires a Speke host with channel tab support and owner approval.

## Try a card plugin

Use Go 1.25.7 or later. Install the CLI with the Go toolchain and put its binary directory on your PATH.

```sh
go install github.com/getspeke/plugins/cmd/speke-plugin@latest
speke-plugin init issue-plugin
speke-plugin validate issue-plugin/plugin.json
speke-plugin test issue-plugin/plugin.json issue-plugin/fixture.json
```

Each command prints `OK` on success and exits nonzero on failure. Choose a new directory for `init`. Open [the starter fixture](starter/fixture.json) to see how ticket `BUG-42` maps to `/api/tickets/42` and a card titled “Keyboard navigation”. Change just the expected title in your copy and rerun the test to see it fail.

### Build from a clean clone

```sh
git clone https://github.com/getspeke/plugins.git
cd plugins
bin=$(mktemp -d)
go build -o "$bin/speke-plugin" ./cmd/speke-plugin
"$bin/speke-plugin" init "$bin/tracker"
"$bin/speke-plugin" validate "$bin/tracker/plugin.json"
"$bin/speke-plugin" test "$bin/tracker/plugin.json" "$bin/tracker/fixture.json"
"$bin/speke-plugin" test catalog/confluence.json fixtures/confluence.json
"$bin/speke-plugin" test catalog/incident-io.json fixtures/incident-io.json
```

After cloning, the build and tests work offline with the Go toolchain installed. The module uses only the standard library. Rebuild the CLI after editing embedded catalog or starter files.

| Example | What the fixture demonstrates |
| --- | --- |
| [Confluence Cloud](catalog/confluence.json) · [fixture](fixtures/confluence.json) | Site `team` selects `team.atlassian.net`. A page URL captures page 42 and returns its title. Query links such as `/wiki/viewpage.action?pageId=42` also work. |
| [incident.io](catalog/incident-io.json) · [fixture](fixtures/incident-io.json) | `INC-123` selects incident 123. Only public incidents qualify. The card includes a permalink, reference, status and severity. The optional declaration action requires separate approval in Speke. |

## Author a v1 card plugin

Start with [plugin.json](starter/plugin.json). Give your plugin a unique ID, replace the example host in both files with your service hostname, and describe the URL pattern, GET path and response fields.

```json
{
  "version": 1, "id": "issues", "name": "Issue tracker",
  "host": "issues.example.com", "apiHost": "issues.example.com", "auth": "bearer",
  "links": [{"path": "/tickets/{id}"}],
  "identifier": "number", "prefix": "BUG-", "get": "/api/tickets/{id}",
  "card": {"title": "ticket.title", "status": "ticket.state", "link": "ticket.url"}
}
```

- **Manifest** — One JSON document up to 16 KiB. Use version 1 and a 2–40 character ID starting with a lowercase ASCII letter, followed by lowercase letters, digits or hyphens. Display names start with a letter or digit and allow up to 48 ASCII letters, digits, spaces, periods, underscores and hyphens. Catalog IDs are reserved.
- **Destination** — Custom plugins use one fixed lowercase DNS name for both hosts. Only catalog plugins can use a `{site}` template or a separate API host. Choose `basic` or `bearer` for `auth`. Supply credentials separately in Speke.
- **Links** — Define 1–6 absolute path patterns. Capture one `{id}` segment or give a `query` key with one value. A single `*` matches one nonempty segment and a final `**` matches the remaining path. URLs must use HTTPS, match the declared host without a port or user information, and fit in 2,048 bytes. A scoped URL such as `/team/incidents/123` requires the same wildcard scope in the returned permalink when a link selector is configured.
- **Identifiers** — `number` accepts 1–32 digits. `alphanumeric` accepts 1–64 ASCII letters or digits. A `prefix` of 1–12 uppercase letters and a hyphen enables numeric reference lookup. The GET path includes one `{id}` segment and no query. Reads must be side-effect free.
- **Response** — Return a JSON object of at most 512 KiB. Use dotted object keys up to 128 characters to select strings. Each `require` selector must equal the specified string. Always select a nonempty `title`. Optional fields are `status`, `severity`, `reference` and `link`. Text is trimmed, filtered for unsafe control characters and limited to 1,024 bytes per field. A configured link must match a declared pattern. A prefix or create action requires a link selector.
- **Optional write** — Use `create` only with an idempotent endpoint. Set a label, a fixed path and a flat string body containing both `{title}` and `{key}` as whole values. Accept a single-line title of up to 120 characters and return the same record for repeated keys. See [incident.io](catalog/incident-io.json) for an example.

Update the fixture with a synthetic `url`, the exact expected GET `path`, a sample `response` object and the full expected card in `expect`. Add `lookup` to check a reference against the URL or `site` for a site template. Run both commands after each edit. The fixture tests reads only. Verify permissions, service behavior and confirmed writes separately in a dedicated test environment.

## Use the Go card package

Import `github.com/getspeke/plugins`. Use `Parse` for custom JSON, then `Resolve` to enforce the host rules or select a shipped definition by ID. `Catalog` and `StarterManifest` return independent copies.

Use `Manifest.MatchScope` to get an ID and wildcard scope. An empty ID means no match. `Manifest.Lookup` normalizes a prefixed reference and `Manifest.ValidID` checks an already normalized ID. Call `Project` with a decoded JSON object, the resolved manifest and any values to exclude from selected fields. For a scoped source with a link selector, compare the scope with the one from `MatchScope(card.Link)` before displaying the card. The CLI shows the [complete offline check](cmd/speke-plugin/main.go).

## Share and contribute

Give the workspace owner only `plugin.json`. Keep credentials, internal URLs, personal details and real service responses out of shared files. Anyone with access to an enabled channel may see provider data through the service account. Limit its permissions to data suitable for everyone in those channels. Review [workspace setup and permissions](https://docs.getspeke.com/plugins.html) and the [plugin development guide](https://docs.getspeke.com/plugin-development.html).

The manifest version describes the JSON contract independently of Go module versions. Pin a published module version for reproducible builds. Keep v1 changes backward compatible and discuss incompatible changes before proposing a new contract.

For a catalog contribution, add matching `catalog/<id>.json` and `fixtures/<id>.json` files with synthetic data. Include tests for rejected inputs, explain required permissions and any writes in your pull request, and run the following from the repository root.

```sh
gofmt -l .
go vet ./...
go test -count=1 -race ./...
go build ./...
```

For both modules, schema checks and the disposable provider test, run `./scripts/check.sh` with Go, a C compiler for race detection, Bash, Docker, OpenSSL and [uv](https://docs.astral.sh/uv/). The checks may download the example database driver, PostgreSQL image and Python schema validator. The SDK and CLI build independently with the Go standard library.
