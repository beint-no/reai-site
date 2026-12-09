# `reai-site-lint`

Zero-dependency Go linter for ReAI websites, storefronts, templates, and ReAI Apps.

- Checks HTML5, CSS, JS, asset budgets/AVIF/kebab-case filenames, Cloudflare Worker security/caching/Turnstile, `wrangler.jsonc` or `cloudflare.config.ts` (evaluated with Node, so run `npm ci` first), `package.json`, CI workflows, `@reai/site-sdk` SHA-256 integrity, and optional `-live` HTTP probes.
- Run `reai-site-lint -list-rules` for the complete up-to-date rule catalog.
- Distributed as prebuilt static binaries via GitHub Releases (`v*`) and invoked by `tools/lint.mjs` (`npm run lint`) with SHA-256 verification—no Go toolchain required in site repositories.

## Usage

```sh
# Lint a standalone repository:
npm run lint
# or directly:
reai-site-lint -dir .
```

Key flags:

- `-dir <path>`: lint a single standalone repository
- `-rendered-html <path>`: include offline Worker-rendered HTML snapshots with `-dir`
- `-rule <prefix>`: filter by rule prefix (e.g. `html/`, `worker/`, `live/`)
- `-live`: run live HTTP checks against deployed domains and `*.workers.dev`
- `-links`: also check external `https://` links in HTML for 404/410/NXDOMAIN (network)
- `-json`: emit machine-readable JSON findings
- `-fail-on-warn`: exit non-zero on warnings as well as errors
- `-list-rules` / `-version`: print registered rules or binary version

## Developing & releasing

```sh
go -C reai/lint test -race ./...
go -C reai/lint test -bench=. -benchmem ./internal/lint
go -C reai/lint test -fuzz=FuzzHTMLScanner -fuzztime=10s ./internal/lint

# Build cross-platform release binaries + SHA256SUMS:
npm run build:lint-release -- --version X.Y.Z
```
