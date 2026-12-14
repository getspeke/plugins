# Revenue provider for #data

This separate Go module runs the business logic for the [Revenue tab](../../tab/revenue/plugin.json). One read-only PostgreSQL query groups settled payments over 7 or 30 UTC dates including today. The service returns revenue, payment count, average payment, daily revenue and share by plan. This example uses gross payments, with no taxes, refunds or currency conversion. Adapt the definition with your finance team.

## Reproduce the demo

Use Go 1.25.7+, Bash, OpenSSL and local Docker. From this directory, run `./demo.sh --test`. It creates a disposable PostgreSQL 16 container on a random loopback port, seeds synthetic data, checks read-only permissions, starts the real HTTP handler on loopback, tests denied and authorized requests for both periods, then removes the container. The ledger includes unsettled entries and dates outside the requested range. The expected 7-day total is $441 from 14 payments.

For a live local service, run these commands in one terminal. The token stays in the shell environment. Use Ctrl+C to stop the demo.

```sh
export REVENUE_TOKEN="$(openssl rand -hex 32)"
./demo.sh
```

In a second terminal a request without authorization returns 401. To test an authorized request without copying a token, use the automated test above or launch the demo in one pane of a shell session where both panes inherit the same exported token.

```sh
curl -i 'http://127.0.0.1:8080/revenue?period=7d'
printf 'Authorization: Bearer %s\n' "$REVENUE_TOKEN" |
  curl -fsS -H @- 'http://127.0.0.1:8080/revenue?period=30d'
```

## Host a provider

1. Review [the query](report.go) and [service](main.go). Replace the sample ledger with an approved, tenant-scoped reporting view. Limit the database role to SELECT on that view, enforce read-only transactions, and use verified database TLS with a connection timeout. The [seed script](seed.sql) is for the isolated demo only.
2. Build from this directory with `go build -o /path/to/bin/revenue .` in a complete clone. The example imports the SDK from the repository root. Deploy the binary to your own hosting environment. Inject `REVENUE_DATABASE_URL` and a fresh random `REVENUE_TOKEN` through your secret manager. Use 32 random bytes encoded as hex. Never log request credentials, connection strings or report data.
3. Put a TLS reverse proxy on the same machine in front of the default `127.0.0.1:8080` listener. If necessary set `REVENUE_LISTEN` to a private socket address protected from public access. Publish only `GET https://reports.example.com/revenue` on a public DNS name you control, with a trusted certificate, rate limits, no caching or redirects, and the Authorization header preserved. Keep PostgreSQL private. The local HTTP demo cannot serve as the approved Speke URL.
4. Verify denied requests and authorized results in staging. Use a distinct service instance, reporting scope and token for each audience. Every authorized #data member can see the same report. Never rely on the period selector for access control. Ask the workspace owner to approve the manifest for #data and configure the URL and token in Speke using a secure handoff.
5. To rotate this single-token example, pause access, replace the provider secret and restart, update the owner configuration, then verify the old token returns 401 and refresh works with the new token. Revoke access when the tab is removed.
