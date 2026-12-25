# `reai-site-lint`

Go linter for ReAI sites, templates, and ReAI Apps.

- Validates HTML5, CSS, JS, asset budgets/AVIF/kebab-case names, Worker security/caching/Turnstile, `wrangler.jsonc`/`sky.toml`, `package.json`, CI workflows, `@reai/site-sdk` SHA-256 integrity, and optional `-live` / `-links` probes (`reai-site-lint -list-rules` for the full catalog).
- Distributed as SHA-256-verified static binaries via GitHub Releases (`v*`), invoked by `tools/lint.mjs` (`npm run lint`) with no Go toolchain required in site repos.

## Usage

```sh
npm run lint
# or directly:
reai-site-lint -dir .
```

Flags:

- `-dir <path>`: lint a single standalone repo (omit to lint a customer-sites hub via `-root <path>` / `-repo <name>`)
- `-rendered-html <path>`: include offline Worker-rendered HTML snapshots (with `-dir`)
- `-rule <prefix>`: filter rules by prefix (e.g. `html/`, `worker/`, `live/`)
- `-live`: check deployed domains and `*.workers.dev`, and run the `html/*` rules on a sample of up to 12 pages per domain (`live/html`), since most sites build their HTML in the Worker. It also warns about a missing sitemap, product pages without Product data, pages without a share image and repeated descriptions, unless the site is `noindex`
- `-domains <path>`: with `-live`, a file with `<repo> <domain>` per line for domains that ReAI attaches and `wrangler.jsonc` does not list
- `-links`: check external `https://` links in HTML for 404/410/NXDOMAIN
- `-json`: emit JSON findings
- `-fail-on-warn`: exit non-zero on warnings as well as errors
- `-list-rules` / `-version`: print registered rules or binary version

## Developing & releasing

```sh
go -C reai/lint test ./...
go -C reai/lint test -race -skip TestPerformanceBudgets ./...
go -C reai/lint test -bench=. -benchmem ./internal/lint
go -C reai/lint test -fuzz=FuzzScanHTML -fuzztime=10s ./internal/lint

npm run build:lint-release -- --version X.Y.Z
```
