# Channel tabs v1

A tab gives the channel a shared view of data. The service computes the numbers. Speke renders native controls and keeps discussion and decisions in the channel.

## Author a tab as an agent or developer

1. Confirm the destination channel, audience, metric definitions and allowed periods. For Revenue in #data, start with [plugin.json](revenue/plugin.json) and [fixture.json](revenue/fixture.json).
2. Scaffold an editable copy. Replace the labels, keys and synthetic fixture together. Use `tab schema` to discover supported fields and `tab schema response` for the provider payload.
3. Validate and test offline. A fixture has a selected `period` and a raw provider object under `response`. Its echoed period and every binding must match. The test verifies shape and types. Test totals and access control in your provider.
4. Build and test the [external service](../examples/revenue/README.md) in an authorized environment. Arrange hosting with the service owner. Hand off the tab manifest, intended channel and a description of the data and audience for review. The workspace owner supplies the approved HTTPS endpoint and scoped bearer secret separately in Speke. Never place credentials in chat or in a fixture.
5. After approval, check the default period, switch periods, refresh, and compare the accessible chart table to the service. Discuss a result or record a decision in #data. The CLI does not install or deploy anything.

From the repository root, run the following with Go 1.25.7 or later.

```sh
bin=$(mktemp -d)
go build -o "$bin/speke-plugin" ./cmd/speke-plugin
"$bin/speke-plugin" tab init dashboard
"$bin/speke-plugin" tab schema
"$bin/speke-plugin" tab schema response
"$bin/speke-plugin" tab validate dashboard/plugin.json
"$bin/speke-plugin" tab test dashboard/plugin.json dashboard/fixture.json
```

## UI library

The [manifest schema](manifest.schema.json) describes one `channelTab` v1 document. Give it a lowercase ID (2–40 characters, starting with a letter, digits and hyphens allowed), a name up to 48 characters, 1–8 periods and 1–12 ordered blocks including a data block. Periods have a unique `value` matching `[a-z0-9][a-z0-9-]{0,31}` and a plain `label` up to 32 characters. The first is selected initially. Refresh repeats the current selection.

| Block type | Fields | Native presentation |
| --- | --- | --- |
| `text` | `text` up to 512 characters | Full-width plain explanation |
| `kpi` | `title`, `key`, numeric `format` | Adjacent tiles wrap from three columns down to one |
| `barChart` | `title`, `key`, two `columns` | Full-width bars with a text category and numeric value, plus the same data in an accessible table |
| `table` | `title`, `key`, 1–8 `columns` | Full-width table with labeled headers and horizontal scrolling when needed |

Each column has a `label` up to 48 characters and a `format`. Use `text` for plain cells, `integer` for whole numbers, `decimal` for two decimal places, `percent` for fractions (0.25 means 25%), or `USD`, `EUR`, `GBP`, `ZAR` for major currency units. Titles allow 64 characters. Binding keys match `[a-z][a-z0-9_]{0,31}` and are unique across the tab.

All labels and cells are literal text or numbers. No executable code, HTML, styling, asset loading, network destinations, SQL or expressions are part of the language. Render strings as text nodes. Reject blank strings, angle brackets, controls, Unicode format characters and invalid Unicode. JSON members are case-sensitive, with no duplicates, unknown fields or nulls. The manifest limit is 16 KiB for both input and compact Go encoding.

## Service contract

Use a dedicated HTTPS URL without user information, query or fragment. The host authorizes the channel member, checks the selected period, then sends a server-side request to the approved public endpoint. Never follow redirects, expose the bearer to the browser or forward member cookies and conversation content. Send only the chosen period as application input.

```http
GET /revenue?period=7d HTTP/1.1
Host: reports.example.com
Authorization: Bearer <scoped-token>
Accept: application/json
```

Return status 200 and `application/json` matching the [response schema](response.schema.json). Return only the inner `response` from the [fixture](revenue/fixture.json). Include version 1, the requested period, and both `metrics` and `tables` objects, even when empty. Supply exactly one number per KPI key and one array of 0–100 rows per chart or table key. Cells match the declared columns in order. Strings allow 256 characters. Numbers use finite binary64 values of magnitude at most 10¹². Round money only for display. Reject responses over 256 KiB and never show upstream error bodies.

## Go integration

Import `github.com/getspeke/plugins/tab`. Use `tab.Schema()`, `tab.ResponseSchema()`, `tab.StarterManifest()` and `tab.StarterFixture()` for discovery. The schemas check structure. The Go validator also enforces sizes, key uniqueness, period matching, text safety and data bindings.

- Read at most `tab.MaxManifestBytes + 1` and call `tab.Parse(data)`. For a typed `tab.Manifest`, call `Validate()` before use. See the [runnable example](tab_test.go).
- Call `m.ValidPeriod(period)` before any request. Read at most `tab.MaxResponseBytes + 1` after decompression, then call `m.DecodeResponse(data, period)`. Discard the result on error.
- Use `m.TestFixture(data)` for an offline check. The wrapper permits 1 KiB beyond the response limit. The returned data from `DecodeResponse` contains only validated fields. Separately enforce service authorization and prevent secrets entering the response.
