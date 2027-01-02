package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStripJSONC(t *testing.T) {
	input := `{
  "$schema": "https://unpkg.com/wrangler/config-schema.json", // inline comment with // in url preserved!
  /* block comment */
  "name": "demo",
  "routes": [
    { "pattern": "example.no", "custom_domain": true, },
  ],
}`
	var out struct {
		Schema string `json:"$schema"`
		Name   string `json:"name"`
		Routes []struct {
			Pattern string `json:"pattern"`
		} `json:"routes"`
	}
	if err := UnmarshalJSONC([]byte(input), &out); err != nil {
		t.Fatalf("UnmarshalJSONC failed: %v", err)
	}
	if out.Schema != "https://unpkg.com/wrangler/config-schema.json" {
		t.Fatalf("schema corrupted: %q", out.Schema)
	}
	if out.Name != "demo" || len(out.Routes) != 1 || out.Routes[0].Pattern != "example.no" {
		t.Fatalf("unexpected parse result: %+v", out)
	}
}

func TestParseWorkflowTriggers(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want []string
	}{
		{
			name: "manual only",
			yaml: "name: Check\non:\n  workflow_dispatch:\njobs:\n  test:\n",
			want: []string{"workflow_dispatch"},
		},
		{
			name: "push and pr",
			yaml: "on:\n  push:\n    branches: [main]\n  pull_request:\njobs:\n",
			want: []string{"push", "pull_request"},
		},
		{
			name: "inline list",
			yaml: "on: [push, pull_request]\njobs:\n",
			want: []string{"push", "pull_request"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseWorkflowTriggers(tc.yaml)
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestWorkerAndCIRulesCatchViolations(t *testing.T) {
	wdev := true
	obs := false
	hub := &HubContext{
		Root:   "/tmp/hub",
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{
			{
				Name:        "bad-site",
				Path:        "sites/bad-site",
				Kind:        "site",
				IsCustomer:  true,
				Initialized: true,
				Package: &PackageJSON{
					RelPath:         "package.json",
					Engines:         map[string]string{"node": ">=22"},
					Dependencies:    map[string]string{"lodash": "4.17.21"},
					DevDependencies: map[string]string{"wrangler": "4.149.0"},
				},
				Wranglers: []WranglerConfig{
					{
						RelPath:           "wrangler.jsonc",
						Schema:            "../../https://unpkg.com/wrangler@latest/config-schema.json",
						CompatibilityDate: "2026-09-28",
						WorkersDev:        &wdev,
						Observability:     &obs,
						Vars:              map[string]string{"CHECKOUT_ENABLED": "false"},
						Routes: []WranglerRoute{
							{Pattern: "example.no", CustomDomain: true},
							{Pattern: "www.example.no", CustomDomain: true},
						},
					},
				},
				Workflows: []WorkflowFile{
					{
						RelPath: ".github/workflows/ci.yml",
						Content: "on:\n  push:\njobs:\n  check:\n    steps:\n      - uses: actions/checkout@v7\n      - run: npx wrangler@latest deploy\n",
					},
				},
				WorkerSources: []SourceFile{
					{
						RelPath: "src/worker.js",
						Content: "export default { fetch() { try { client.storefront(); executionContext.waitUntil(refreshStorefront(env, cached)); } catch {} return new Response('ok'); } }",
					},
				},
				ClientSources: []SourceFile{
					{
						RelPath: "reai/client/index.mjs",
						Content: "export function fetchSite() { return fetch('https://app.reai.no'); }",
					},
				},
				AgentsDocs: []SourceFile{
					{
						RelPath: "AGENTS.md",
						Content: "Internal commercial context: NOK 1,500 setup quote.",
					},
				},
			},
		},
	}

	findings := Run(hub, Options{})
	seen := map[string]bool{}
	for _, f := range findings {
		seen[f.Rule] = true
	}

	mustCatch := []string{
		"wrangler/observability",
		"wrangler/compat-date",
		"wrangler/schema",
		"pkg/zero-runtime-deps",
		"pkg/global-wrangler",
		"pkg/node-engine",
		"pkg/npm-engine",
		"ci/manual-only",
		"ci/pinned-actions",
		"ci/dependabot-policy",
		"worker/hsts",
		"worker/workers-dev-noindex",
		"worker/www-redirect",
		"worker/security-headers",
		"worker/waituntil-catch",
		"worker/checkout-enabled-guard",
		"worker/client-timeout",
		"worker/no-empty-catch",
		"worker/site-api-caching",
		"docs/no-internal-pricing",
	}
	for _, ruleID := range mustCatch {
		if !seen[ruleID] {
			t.Errorf("expected rule %q to trigger on bad-site, but it did not (seen=%v)", ruleID, seen)
		}
	}
}

func TestCacheKeyIsolationRule(t *testing.T) {
	run := func(workerCode string) []Finding {
		hub := &HubContext{
			Root:   "/tmp/hub",
			Policy: DefaultPolicy(),
			Repos: []*RepoContext{
				{
					Name:        "store-a",
					Path:        "sites/store-a",
					Kind:        "site",
					IsCustomer:  true,
					Initialized: true,
					WorkerSources: []SourceFile{
						{RelPath: "src/worker.js", Content: workerCode},
					},
				},
			},
		}
		var matched []Finding
		for _, f := range Run(hub, Options{}) {
			if f.Rule == "worker/cache-key-isolation" {
				matched = append(matched, f)
			}
		}
		return matched
	}

	if got := run("const k = `https://reai-starter-cache.invalid/site/${host}`; caches.default.match(k);"); len(got) == 0 {
		t.Fatalf("expected reai-starter-cache.invalid to be flagged")
	}
	if got := run("const k = `https://reai-demo-cache.invalid/site/${host}`; caches.default.match(k);"); len(got) == 0 {
		t.Fatalf("expected reai-demo-cache.invalid to be flagged")
	}
	if got := run("const k = `https://custom-cache.invalid/site/${host}`; caches.default.match(k);"); len(got) == 0 {
		t.Fatalf("expected unscoped synthetic .invalid/ cache key to be flagged")
	}
	if got := run("const d = await crypto.subtle.digest('SHA-256', x); const k = `https://reai-site-cache.invalid/${d}/site`; caches.default.match(k);"); len(got) != 0 {
		t.Fatalf("expected SHA-256 scoped cache key to pass, got %+v", got)
	}
	if got := run("const d = await crypto.subtle.digest('SHA-256', x); const k = `https://reai-starter-cache.invalid/v2/${origin}/${d}/site`; caches.default.match(k);"); len(got) != 0 {
		t.Fatalf("expected SHA-256 scoped reai-starter-cache.invalid cache key to pass, got %+v", got)
	}
}

func TestFrontendAndSecurityAntiRotRules(t *testing.T) {
	hub := &HubContext{
		Root:   "/tmp/hub",
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{
			{
				Name:        "rot-site",
				Path:        "sites/rot-site",
				Kind:        "site",
				IsCustomer:  true,
				Initialized: true,
				Wranglers: []WranglerConfig{
					{
						RelPath: "wrangler.jsonc",
						Vars:    map[string]string{"REAI_SITE_CREDENTIAL": "super-secret", "REAI_API_BASE_URL": "http://localhost:8080"},
					},
				},
				WorkerSources: []SourceFile{
					{
						RelPath: "src/worker.js",
						Content: `
							import fs from "node:fs";
							const tok = "reai_site_1234567890abcdef1234";
							// @ts-ignore
							console.log("debug");
							caches.default.put("availabilities", new Response("ok"));
							if (path === "/reai/analytics") { return new Response(null, { status: 204 }); }
							if (path === "/newsletter") { fetch("https://app.reai.no/site/v1/site"); }
							const session = await client.createCheckoutSession();
							const headers = { "Access-Control-Allow-Origin": "*", "Access-Control-Allow-Credentials": "true" };
							return new Response(session.checkoutUrl || error.stack, { headers });
						`,
					},
				},
				FrontendCSS: []SourceFile{
					{
						RelPath: "public/styles.css",
						Content: `
							@import url("https://fonts.googleapis.com/css2?family=Inter");
							@font-face { font-family: "Test"; src: url("/font.woff2"); }
							@keyframes spin { to { transform: rotate(360deg) !important; } }
							.box {
								-webkit-transition: opacity 0.2s;
								word-wrap: break-word;
								transition: all 0.2s;
								min-height: 100vh;
								float: left;
								color: #12345;
								width: expression(document.body.clientWidth);
								background: url("/missing-bg.webp");
							}
						` + strings.Repeat("/* pad */ .x{color:#000}\n", 6500),
					},
				},
				FrontendHTML: []SourceFile{
					{
						RelPath: "public/index.html",
						Content: `<!doctype html>
							<html>
							<head>
								<meta http-equiv="refresh" content="5;url=/other">
								<link rel="stylesheet" href="/missing.css">
								<script src="https://unpkg.com/foo/bar.js"></script>
								<script src="/vendor/jquery.min.js" defer></script>
							</head>
							<body>
								<div id="dup" tabindex="3"></div><div id="dup"></div>
								<iframe src="https://maps.example"></iframe>
								<button>NoType</button>
								<video autoplay src="/clip.mp4"></video>
								<center><img src="http://cdn.example.com/a.jpg"></center>
								<a href="#">Dead</a>
								<a href="https://other.example" target="_blank" onclick="alert(1)">Link</a>
							</body>
							</html>`,
					},
				},
				FrontendJS: []SourceFile{
					{
						RelPath: "public/app.js",
						Content: "var legacy = 1;\neval('1+1');\nsetTimeout(\"doThing()\", 10);\nconsole.log(legacy);\nalert('hi');\ndebugger;\nobj.__proto__ = {};\n" + strings.Repeat("const p = 1;\n", 8500),
					},
				},
				PublicAssets: []PublicAsset{
					{RelPath: "public/old.bmp", WebPath: "/old.bmp", Ext: ".bmp", Size: 1024},
					{RelPath: "public/hero.jpg", WebPath: "/hero.jpg", Ext: ".jpg", Size: 800 * 1024},
					{RelPath: "public/font.ttf", WebPath: "/font.ttf", Ext: ".ttf", Size: 64 * 1024},
				},
				PublicFiles: map[string]map[string]bool{
					"public": {
						"/index.html": true,
						"/styles.css": true,
						"/app.js":     true,
					},
				},
			},
		},
	}

	findings := Run(hub, Options{})
	seen := map[string]bool{}
	for _, f := range findings {
		seen[f.Rule] = true
	}

	mustCatch := []string{
		"wrangler/no-hardcoded-secrets",
		"site-api/no-nonprod-api-url",
		"site-api/no-cached-availability",
		"site-api/checkout-destination-guard",
		"worker/no-leaked-secrets",
		"worker/site-api-client-boundary",
		"worker/email-form-turnstile",
		"worker/analytics-workers-dev-guard",
		"worker/no-error-stack-leak",
		"worker/no-wildcard-cors-credentials",
		"worker/no-node-fs-child-process",
		"structure/site-client-path",
		"css/no-legacy-vendor-prefixes",
		"css/no-import",
		"css/no-deprecated-properties",
		"css/no-transition-all",
		"css/no-external-cdn",
		"css/local-asset-exists",
		"css/prefers-reduced-motion",
		"css/font-display-swap",
		"css/no-invalid-hex",
		"css/no-important-in-keyframes",
		"css/no-css-expression",
		"css/no-100vh",
		"css/no-float-layout",
		"html/local-asset-exists",
		"html/no-inline-event-handlers",
		"html/no-external-cdn",
		"html/no-mixed-content",
		"html/link-noopener",
		"html/img-alt",
		"html/no-deprecated-tags",
		"html/lang-attr",
		"html/page-title",
		"html/charset-utf8",
		"html/meta-description",
		"html/no-duplicate-id",
		"html/no-empty-href",
		"html/no-autoplay-unmuted-video",
		"html/no-sync-script-in-head",
		"html/no-meta-refresh",
		"html/no-positive-tabindex",
		"html/no-unlabeled-iframe",
		"html/button-type",
		"html/viewport-meta",
		"js/no-unsafe-sinks",
		"js/no-implied-eval",
		"js/no-var",
		"js/no-console-log",
		"js/no-alert-confirm-prompt",
		"js/no-debugger",
		"js/no-proto-or-with",
		"js/no-ts-ignore",
		"assets/no-legacy-bitmap",
		"assets/max-css-size",
		"assets/max-js-size",
		"assets/no-legacy-libraries",
		"assets/prefer-avif",
		"assets/no-oversized-image",
		"assets/prefer-woff2-fonts",
	}
	for _, ruleID := range mustCatch {
		if !seen[ruleID] {
			t.Errorf("expected rule %q to trigger on rot-site, but it did not (seen=%v)", ruleID, seen)
		}
	}
	for _, f := range findings {
		if strings.HasPrefix(f.Rule, "css/") || strings.HasPrefix(f.Rule, "html/") || strings.HasPrefix(f.Rule, "js/") {
			if f.Line <= 0 {
				t.Errorf("expected positive line number for %s, got %d", f.Rule, f.Line)
			}
			if f.Hint == "" {
				t.Errorf("expected actionable hint for %s", f.Rule)
			}
		}
	}
}

func TestDiscoverSingleRepoStandaloneMode(t *testing.T) {
	dir := t.TempDir()
	pubDir := filepath.Join(dir, "public")
	if err := os.MkdirAll(pubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("# Demo Site\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pubDir, "styles.css"), []byte(".card { gap: 1rem; overflow-wrap: anywhere; transition: opacity 150ms; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pubDir, "index.html"), []byte(`<!doctype html><html lang="nb"><head><meta charset="utf-8"><title>Demo</title><meta name="description" content="Demo storefront"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/styles.css"></head><body><img src="/styles.css" alt="" width="16" height="16"></body></html>`), 0o644); err != nil {
		t.Fatal(err)
	}

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatalf("DiscoverSingleRepo failed: %v", err)
	}
	if len(hub.Repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(hub.Repos))
	}
	for _, prefix := range []string{"css/", "html/", "js/", "structure/"} {
		findings := Run(hub, Options{RulePrefix: prefix})
		if len(findings) != 0 {
			t.Fatalf("expected 0 %s findings on clean standalone repo, got %+v", prefix, findings)
		}
	}
}

func TestAvifMastersAndFalsePositiveGuards(t *testing.T) {
	hub := &HubContext{
		Root:   "/tmp/hub",
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{
			{
				Name:        "clean-modern",
				Path:        "sites/clean-modern",
				Kind:        "site",
				IsCustomer:  true,
				Initialized: true,
				FrontendCSS: []SourceFile{
					{
						RelPath: "public/styles.css",
						Content: "html { scroll-behavior: smooth; }\n",
					},
				},
				FrontendHTML: []SourceFile{
					{
						RelPath: "public/index.html",
						Content: `<!doctype html><html lang="nb"><head><meta charset="utf-8"><title>Clean</title><meta name="description" content="Desc"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body><div tabindex="0"></div><div tabindex="-1"></div><iframe title="Store map" src="https://maps.example"></iframe><button type="button">OK</button></body></html>`,
					},
				},
				PublicAssets: []PublicAsset{
					{RelPath: "public/hero.jpg", WebPath: "/hero.jpg", Ext: ".jpg", Size: 1200 * 1024},
					{RelPath: "public/hero.jpg.1440.deadbeef12345678.avif", WebPath: "/hero.jpg.1440.deadbeef12345678.avif", Ext: ".avif", Size: 95 * 1024},
					{RelPath: "public/og.png", WebPath: "/og.png", Ext: ".png", Size: 340 * 1024},
				},
			},
		},
	}
	hub.Repos[0].Finalize()

	for _, prefix := range []string{"assets/", "css/", "html/", "js/"} {
		findings := Run(hub, Options{RulePrefix: prefix})
		if len(findings) != 0 {
			t.Fatalf("expected 0 %s findings on AVIF-backed clean repo, got %+v", prefix, findings)
		}
	}
}

func TestStaleLicenseAndGHPagesRules(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("AGENTS.md", "# Demo\n")
	write("LICENSE", "MIT License\n")
	write("public/assets/font-LICENSE.txt", "SIL OFL\n")
	write("public/.nojekyll", "")
	write("package.json", `{"name":"demo","private":true,"license":"MIT","engines":{"node":">=26.15.1","npm":">=12.2.3"}}`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatalf("DiscoverSingleRepo: %v", err)
	}
	findings := Run(hub, Options{})
	hasRule := func(id string) int {
		n := 0
		for _, f := range findings {
			if f.Rule == id {
				n++
			}
		}
		return n
	}
	if got := hasRule("structure/no-license-file"); got != 2 {
		t.Fatalf("expected 2 structure/no-license-file findings, got %d (%+v)", got, findings)
	}
	if got := hasRule("structure/no-gh-pages-leftovers"); got != 1 {
		t.Fatalf("expected 1 structure/no-gh-pages-leftovers finding, got %d (%+v)", got, findings)
	}
	if got := hasRule("pkg/no-license-field"); got != 1 {
		t.Fatalf("expected 1 pkg/no-license-field finding, got %d (%+v)", got, findings)
	}
}

func TestActiveWorkerEntrypointPreventsUnusedWorkerMasking(t *testing.T) {
	wdev := true
	hub := &HubContext{
		Root:   "/tmp/hub",
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{
			{
				Name:        "dual-worker-site",
				Path:        "sites/dual-worker-site",
				Kind:        "site",
				IsCustomer:  true,
				Initialized: true,
				Wranglers: []WranglerConfig{
					{
						RelPath:    "wrangler.jsonc",
						Name:       "dual-worker-site",
						Main:       "src/studio.js",
						WorkersDev: &wdev,
					},
				},
				WorkerSources: []SourceFile{
					{
						RelPath: "src/studio.js",
						Content: `import { helper } from "./studio-helper.js"; export default { fetch() { return new Response(helper()); } };`,
					},
					{
						RelPath: "src/studio-helper.js",
						Content: `export const helper = () => "ok";`,
					},
					{
						RelPath: "src/worker.js",
						Content: `// Unused leftover worker with headers that must NOT mask src/studio.js
export default { fetch(req) { const h = new Headers({"Strict-Transport-Security":"max-age=31536000","X-Robots-Tag":"noindex, nofollow"}); if (new URL(req.url).hostname.endsWith(".workers.dev")) return new Response("ok", {headers:h}); } };`,
					},
				},
			},
		},
	}
	hub.Repos[0].Finalize()

	findings := Run(hub, Options{RulePrefix: "worker/"})
	got := map[string]bool{}
	for _, f := range findings {
		got[f.Rule] = true
	}
	if !got["worker/hsts"] {
		t.Fatalf("expected worker/hsts to flag src/studio.js despite unused src/worker.js; got %+v", findings)
	}
	if !got["worker/workers-dev-noindex"] {
		t.Fatalf("expected worker/workers-dev-noindex to flag src/studio.js despite unused src/worker.js; got %+v", findings)
	}
	if !got["worker/security-headers"] {
		t.Fatalf("expected worker/security-headers to flag src/studio.js despite unused src/worker.js; got %+v", findings)
	}
}

func TestDualApiAndAssetCaseLintRules(t *testing.T) {
	hub := &HubContext{
		Root:   "/tmp/hub",
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{
			{
				Name:        "dual-api-test",
				Path:        "sites/dual-api-test",
				Kind:        "site",
				IsCustomer:  true,
				Initialized: true,
				Wranglers: []WranglerConfig{
					{
						RelPath: "wrangler.jsonc",
						Main:    "src/worker.js",
						Vars:    map[string]string{"REAI_BASE_URL": "https://app.reai.no"},
					},
				},
				WorkerSources: []SourceFile{
					{
						RelPath: "src/worker.js",
						Content: `export default { async fetch(req, env) {
  const token = env.REAI_SITE_TOKEN;
  const res = await fetch("https://app.reai.no/api/invoices", { headers: { Authorization: "Bearer " + token } });
  await caches.default.put("https://cache.invalid/api/invoices", res.clone());
  return new Response('<img src="/assets/Hero.avif">');
} };`,
					},
				},
				FrontendJS: []SourceFile{
					{
						RelPath: "public/app.js",
						Content: `fetch("https://app.reai.no/api/subscriptions");`,
					},
				},
				PublicFiles: map[string]map[string]bool{
					"public": {
						"/assets/hero.avif": true,
					},
				},
			},
		},
	}
	hub.Repos[0].Finalize()
	findings := Run(hub, Options{})
	got := map[string]bool{}
	for _, f := range findings {
		got[f.Rule] = true
	}
	for _, want := range []string{
		"worker/public-api-client-boundary",
		"public-api/no-browser-token-leak",
		"public-api/no-edge-cache",
		"worker/external-fetch-timeout",
		"assets/local-refs-case-match",
	} {
		if !got[want] {
			t.Fatalf("expected rule %s to fire; got findings: %+v", want, findings)
		}
	}
}

func TestFleetConventionLintRules(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("AGENTS.md", "# Demo\n")
	write(".gitignore", "node_modules\n")
	write("package.json", `{"name":"demo","engines":{"node":">=26.15.1","npm":">=12.2.3"},"scripts":{"check":"echo ok"}}`)
	write("public/a.avif", "identical-image-payload-bytes")
	write("public/b.avif", "identical-image-payload-bytes")

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatalf("DiscoverSingleRepo: %v", err)
	}
	findings := Run(hub, Options{})
	got := map[string]bool{}
	for _, f := range findings {
		got[f.Rule] = true
	}
	for _, want := range []string{
		"structure/gitignore-secrets",
		"pkg/private-and-esm",
		"pkg/lint-script",
		"assets/no-duplicate-files",
	} {
		if !got[want] {
			t.Fatalf("expected rule %s to fire; got findings: %+v", want, findings)
		}
	}
	for _, f := range findings {
		if f.Rule == "assets/no-duplicate-files" && f.Severity != SeverityError {
			t.Fatalf("expected assets/no-duplicate-files to be SeverityError, got %s", f.Severity)
		}
	}
}

func TestJSNoInnerHTMLRule(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("AGENTS.md", "# Demo\n")
	write("public/bad.js", `const el = document.querySelector("#x"); el.innerHTML = "<p>hi</p>";`)
	write("public/good.js", `// never use .innerHTML here\nconst msg = "avoid .outerHTML";\nconst p = document.createElement("p"); p.textContent = msg;`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatalf("DiscoverSingleRepo: %v", err)
	}
	findings := Run(hub, Options{RulePrefix: "js/no-innerhtml"})
	if len(findings) != 1 || findings[0].File != "public/bad.js" || findings[0].Severity != SeverityError || findings[0].Hint == "" {
		t.Fatalf("expected single error finding with hint in public/bad.js, got: %+v", findings)
	}
}

func TestV14ZeroLegacyErrorRulesAndHints(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("AGENTS.md", "# Demo\n")
	write("public/index.html", `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="Demo"><title>Demo</title><link rel="stylesheet" type="text/css" href="//cdn.example.com/a.css"><script type="text/javascript" src="/app.js" defer></script></head><body><h1>Hi</h1></body></html>`)
	write("public/app.js", `const s = "abc".substr(0, 1); window.addEventListener("unload", () => {});`)
	write("public/brand-favicon.jpg", "jpg")
	write("public/logo.svg", "<svg/>")
	write("public/logo.png", "png")

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatalf("DiscoverSingleRepo: %v", err)
	}
	findings := Run(hub, Options{})
	got := map[string]Finding{}
	for _, f := range findings {
		if f.Hint == "" {
			t.Fatalf("finding for rule %s is missing an actionable Hint: %+v", f.Rule, f)
		}
		got[f.Rule] = f
	}
	for _, want := range []string{
		"html/no-protocol-relative-urls",
		"html/no-legacy-script-type",
		"js/no-legacy-dom-apis",
		"js/no-unload-events",
	} {
		f, ok := got[want]
		if !ok || f.Severity != SeverityError {
			t.Fatalf("expected error rule %s to fire; got: %+v", want, findings)
		}
	}
	if _, bad := got["assets/prefer-avif"]; bad {
		t.Fatalf("brand-favicon.jpg and svg-backed logo.png should be exempt from assets/prefer-avif, got: %+v", got["assets/prefer-avif"])
	}
}

func TestExtractLocalAssetURLs(t *testing.T) {
	html := `
		<link rel="stylesheet" href="styles.css">
		<script type="module" src="/assets/store.js?v=123"></script>
		<img src="/assets/hero.avif" srcset="/assets/a-320.avif 320w, /assets/a-640.avif 640w">
		<img src="https://cdn.other.example/photo.avif">
		<a href="/products/shoe">Shoe</a>
		<use href="#check"></use>
	`
	got := extractLocalAssetURLs("https://example.no/", html)
	want := []string{
		"https://example.no/styles.css",
		"https://example.no/assets/store.js?v=123",
		"https://example.no/assets/hero.avif",
		"https://example.no/assets/a-320.avif",
		"https://example.no/assets/a-640.avif",
	}
	if len(got) != len(want) {
		t.Fatalf("extractLocalAssetURLs got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("extractLocalAssetURLs[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestAppsDiscoveryLintsRenderedHTMLAndWorkerModules(t *testing.T) {
	dir := t.TempDir()
	rendered := t.TempDir()
	write := func(root, rel, body string) {
		t.Helper()
		target := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(dir, "web/package.json", `{"name":"reai-apps-web","private":true,"type":"module"}`)
	write(dir, "web/wrangler.jsonc", `{"main":"worker.js","vars":{"REAI_ORIGIN":"https://app.reai.no"}}`)
	write(dir, "web/worker.js", `import "./worker/apps/test/index.js";`)
	write(dir, "web/worker/apps/test/index.js", `export const load = () => fetch("https://app.reai.no/api/me");`)
	write(dir, "web/layouts/base.html", `<link rel="canonical" href="{{ .Permalink }}">`)
	write(dir, "web/public/app/shared/vendor/example.min.js", `document.body.innerHTML = "vendor";`)
	write(dir, "web/public/app/shared/app.js", `document.body.innerHTML = "first-party";`)
	write(dir, "web/public/style.css", `body { transition: all 1s }`)
	write(dir, "LICENSE", "MIT")
	write(dir, ".github/workflows/web.yml", "on: pull_request\n")
	write(dir, "web/public/index.html", `<!doctype html><html lang="nb"><head><meta charset="utf-8"><title>Apps</title></head><body><a href="/app/example/">Example</a></body></html>`)
	write(rendered, "app/example/index.html", `<img src="/missing.svg" alt="" width="10" height="10"><a href="/app/example/">Self</a>`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	repo := hub.Repos[0]
	if repo.IsCustomer || repo.HasSiteAPI() || len(repo.WorkerSources) != 2 {
		t.Fatalf("unexpected app discovery: customer=%v site API=%v worker sources=%v", repo.IsCustomer, repo.HasSiteAPI(), repo.WorkerSources)
	}
	if err := repo.AddRenderedHTML(rendered); err != nil {
		t.Fatal(err)
	}
	findings := Run(hub, Options{})
	var seen = map[string]string{}
	for _, finding := range findings {
		switch finding.Rule {
		case "html/canonical-https", "html/internal-link-exists", "structure/no-license-file", "ci/manual-only", "structure/site-client-path":
			t.Errorf("incorrect storefront check applied: %+v", finding)
		case "worker/public-api-client-boundary", "html/local-asset-exists", "js/no-innerhtml", "css/no-transition-all":
			if seen[finding.Rule] != "" {
				t.Errorf("duplicate finding: %+v", finding)
			}
			seen[finding.Rule] = finding.File
		}
	}
	for rule, file := range map[string]string{
		"worker/public-api-client-boundary": "web/worker/apps/test/index.js",
		"html/local-asset-exists":           "web/public/app/example/index.html",
		"js/no-innerhtml":                   "web/public/app/shared/app.js",
		"css/no-transition-all":             "web/public/style.css",
	} {
		if seen[rule] != file {
			t.Errorf("%s should flag %s, got %q", rule, file, seen[rule])
		}
	}
}

func TestAppsLiveTargetsUseWranglerCustomDomain(t *testing.T) {
	workersDev := false
	hub := &HubContext{Repos: []*RepoContext{{
		Name: "renamed-worktree",
		Kind: "apps",
		Wranglers: []WranglerConfig{{
			Name: "apps-reai-no", Main: "worker.js", WorkersDev: &workersDev,
			Routes: []WranglerRoute{{Pattern: "apps.reai.no", CustomDomain: true}},
		}},
	}}}
	targets := collectLiveTargets(hub)
	if len(targets) != 1 || targets[0].ApexDomain != "apps.reai.no" || targets[0].WorkersDev != "" {
		t.Fatalf("unexpected Apps live targets: %+v", targets)
	}
}

func TestManagedStorefrontWorkflowAllowed(t *testing.T) {
	workflow := `name: Build storefront
on:
  push:
    branches: [main]
  pull_request:
  workflow_dispatch:
  repository_dispatch:
    types: [storefront-build]
jobs:
  deploy:
    uses: beint-no/reai-site/.github/workflows/build-storefront.yml@c9cfa3f22dc350c80bcb0a79fcbba2e8015f5249
`
	hub := &HubContext{
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{{
			Name:       "customer-managed-store",
			IsCustomer: true,
			Workflows:  []WorkflowFile{{RelPath: ".github/workflows/deploy.yml", Content: workflow}},
		}},
	}
	for _, r := range ciRules() {
		if r.ID == "ci/manual-only" || r.ID == "ci/pinned-actions" {
			if findings := r.RunRepo(hub, hub.Repos[0]); len(findings) != 0 {
				t.Fatalf("rule %s unexpectedly flagged managed workflow: %+v", r.ID, findings)
			}
		}
	}

	// Unrestricted push (feature branches) must still be rejected on private repos.
	badHub := &HubContext{
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{{
			Name:       "customer-bad-push",
			IsCustomer: true,
			Workflows: []WorkflowFile{{
				RelPath: ".github/workflows/deploy.yml",
				Content: "on:\n  push:\njobs: {}\n",
			}},
		}, {
			Name:       "customer-bad-pull-request",
			IsCustomer: true,
			Workflows: []WorkflowFile{{
				RelPath: ".github/workflows/checks.yml",
				Content: "on:\n  pull_request:\njobs: {}\n",
			}},
		}},
	}
	for _, r := range ciRules() {
		if r.ID == "ci/manual-only" {
			for _, repo := range badHub.Repos {
				if len(r.RunRepo(badHub, repo)) == 0 {
					t.Fatalf("expected ci/manual-only to reject %s", repo.Name)
				}
			}
		}
	}
}

func TestHubSubmoduleRegistrationAllowsOnDemandSites(t *testing.T) {
	var reg Rule
	for _, r := range hubRules() {
		if r.ID == "hub/submodule-registration" {
			reg = r
			break
		}
	}
	hub := &HubContext{
		Submodules: []SubmoduleInfo{
			{
				Path:   "sites/budmates",
				Kind:   "site",
				OnDisk: true,
			},
			{
				Path:         "resources/reai-site",
				Kind:         "resource",
				OnDisk:       true,
				InGitmodules: true,
				InGitIndex:   true,
				URL:          "https://github.com/beint-no/reai-site.git",
			},
		},
	}
	if findings := reg.RunHub(hub); len(findings) != 0 {
		t.Fatalf("expected on-demand site clone + registered resource to pass, got: %+v", findings)
	}

	badHub := &HubContext{
		Submodules: []SubmoduleInfo{
			{
				Path:         "sites/budmates",
				Kind:         "site",
				OnDisk:       true,
				InGitmodules: true,
				InGitIndex:   true,
				URL:          "https://github.com/beint-no/budmates.git",
			},
			{
				Path:   "resources/untracked",
				Kind:   "resource",
				OnDisk: true,
			},
		},
	}
	findings := reg.RunHub(badHub)
	if len(findings) != 2 {
		t.Fatalf("expected 2 findings (registered site submodule + unregistered resource), got: %+v", findings)
	}
}

func TestV23BuildTimeLintRules(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("package.json", `{"name":"test-v23","private":true,"type":"module","engines":{"node":">=26.15.1","npm":">=12.2.3"},"scripts":{"lint":"node tools/lint.mjs","check":"npm run lint"}}`)
	write("tools/lint.mjs", "// runner\n")
	write("AGENTS.md", "# Test\n")
	write(".gitignore", "node_modules/\n.dev.vars\n.wrangler/\n")
	write("wrangler.jsonc", `{"$schema":"https://unpkg.com/wrangler/config-schema.json","name":"test-v23","main":"src/worker.js","compatibility_date":"2026-12-16","observability":{"enabled":true},"routes":[{"pattern":"example.no","custom_domain":true}],"assets":{"directory":"./public","binding":"ASSETS","run_worker_first":true}}`)
	write(".github/workflows/deploy.yml", "name: Build storefront\non:\n  workflow_dispatch:\njobs:\n  deploy:\n    uses: beint-no/reai-site/.github/workflows/build-storefront.yml@c9cfa3f22dc350c80bcb0a79fcbba2e8015f5249\n")
	write("src/worker.js", `import { missing } from "./does-not-exist.js";
export default {
  async fetch(request) {
    const body = await request.json();
    return new Response(JSON.stringify(body));
  }
};
`)
	write("public/styles.css", `:root { --brand: #111; }
.btn { color: var(--brand); background: var(--typo-missing); border-color: var(--has-fallback, #fff);
`)
	write("public/index.html", `<!doctype html><html lang="nb"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="Test"><title>Test</title></head><body><h1>Hello</h1><p>[object Object]</p><a href="undefined">Broken</a></body></html>`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	findings := Run(hub, Options{})
	got := map[string]bool{}
	for _, f := range findings {
		got[f.Rule] = true
	}
	for _, want := range []string{
		"css/no-unbalanced-braces",
		"css/no-undefined-var",
		"html/no-js-leak",
		"js/local-import-exists",
		"wrangler/www-domain-paired",
		"ci/managed-push-main",
		"worker/no-unhandled-json-parse",
	} {
		if !got[want] {
			t.Errorf("expected rule %s to fire; got rules=%v", want, got)
		}
	}
}

func TestNoEmptyWebAssets(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("public/empty.css", "")
	write("public/blank.js", "   \n\t ")
	write("public/nonempty.css", "body { margin: 0; }\n")
	write("public/index.html", "<!doctype html><html lang=\"nb\"><head><title>OK</title></head><body><h1>OK</h1></body></html>")

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	findings := Run(hub, Options{RulePrefix: "assets/no-empty-web-assets"})
	if len(findings) != 2 {
		t.Fatalf("expected 2 empty-asset findings (empty.css + blank.js), got %d: %+v", len(findings), findings)
	}
	if findings[0].File != "public/blank.js" || findings[1].File != "public/empty.css" {
		t.Fatalf("unexpected finding files: %+v", findings)
	}
}

func TestV28LinterHardening(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("src/worker.js", "import {\n  helper,\n} from \"./missing-multiline.mjs\";\nconst k = \"site_live_abcdefghijklmnop1234\";\nexport default { fetch() { return new Response(k + helper); } };\n")
	write("public/app.js", "const p = \"site_preview_abcdefghijklmnop1234\";\n")

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule]++
	}
	if got["js/local-import-exists"] != 1 {
		t.Errorf("expected multiline import to trigger js/local-import-exists, got %d", got["js/local-import-exists"])
	}
	if got["worker/no-leaked-secrets"] != 2 {
		t.Errorf("expected site_live_ and site_preview_ to trigger worker/no-leaked-secrets twice, got %d", got["worker/no-leaked-secrets"])
	}

	hubTmp := t.TempDir()
	goModPath := filepath.Join(hubTmp, "customer-sites", "resources", "reai-site", "reai", "lint", "go.mod")
	if err := os.MkdirAll(filepath.Dir(goModPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(goModPath, []byte("module example\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	found, err := FindHubRoot(filepath.Join(hubTmp, "customer-sites", "resources", "reai-site"))
	if err != nil || found != filepath.Join(hubTmp, "customer-sites") {
		t.Errorf("FindHubRoot failed for resources/reai-site layout: found=%q err=%v", found, err)
	}
}

func TestV29SiteCodeIsolation(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Vendor SDK security module containing Strict-Transport-Security, CSP, etc.,
	// while site worker only imports escapeHtml and omits HSTS/CSP/noindex.
	write("wrangler.jsonc", `{"name":"site-iso","main":"src/worker.js","compatibility_date":"2026-12-16","workers_dev":true}`)
	write("reai/sdk/index.mjs", `export { applySecurityHeaders } from "./worker/security.mjs"; export function escapeHtml(s) { return s; }`)
	write("reai/sdk/worker/security.mjs", `export function applySecurityHeaders(h) { h.set("Strict-Transport-Security","max-age=1"); h.set("Content-Security-Policy","default-src 'self'"); h.set("X-Content-Type-Options","nosniff"); h.set("Referrer-Policy","no-referrer"); h.set("Permissions-Policy","camera=()"); h.set("X-Robots-Tag","noindex"); }`)
	write("src/worker.js", `import { escapeHtml } from "../reai/sdk/index.mjs";
export default { async fetch() { return new Response(escapeHtml("hi")); } };
`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule] = true
	}
	for _, want := range []string{"worker/hsts", "worker/security-headers", "worker/workers-dev-noindex"} {
		if !got[want] {
			t.Errorf("expected %s to fire when site worker only imports escapeHtml; got %v", want, got)
		}
	}
}

func TestV211NativeAssetsAndBuildTimeRules(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "bad-assets",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"routes": [
			{ "pattern": "example.no", "custom_domain": true },
			{ "pattern": "example.no", "custom_domain": true }
		],
		"assets": {
			"directory": "./public",
			"binding": "ASSETS",
			"not_found_handling": "404-page",
			"html_handling": "bogus-mode",
			"run_worker_first": ["!/images/*", "!/fonts/*"]
		}
	}`)
	write("src/worker.js", `const CSP = "default-src 'self'; img-src 'self' blob:";
export default { async fetch() { return new Response("ok", { headers: { "Content-Security-Policy": CSP } }); } };
`)
	write("public/index.html", `<!doctype html><html lang="nb"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="Test"><title>Test</title><link rel="icon" href="data:,"></head><body><h1>Hi</h1></body></html>`)
	write("public/_redirects", "/same /same 301\n/bad /dest 999\nno-slash /dest 301\n")
	write("public/_headers", "  X-Orphan: 1\n/images/*\n  MissingColonHeader\n")
	write("public/catalog.json", `{"broken": [1, 2,]}`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule] = true
	}
	for _, want := range []string{
		"wrangler/valid-assets-config",
		"wrangler/no-duplicate-routes",
		"assets/valid-redirects",
		"assets/valid-headers",
		"assets/valid-json",
		"html/csp-favicon-compatible",
	} {
		if !got[want] {
			t.Errorf("expected rule %s to fire; got %v", want, got)
		}
	}

	// Verify clean config produces zero findings for all 6 new rules.
	cleanDir := t.TempDir()
	writeClean := func(rel, body string) {
		t.Helper()
		p := filepath.Join(cleanDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeClean("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "good-assets",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"assets": {
			"directory": "./public",
			"binding": "ASSETS",
			"not_found_handling": "404-page",
			"html_handling": "drop-trailing-slash",
			"run_worker_first": ["/*", "!/images/*", "!/fonts/*"]
		}
	}`)
	writeClean("src/worker.js", `const CSP = "default-src 'self'; img-src 'self' blob:"; export default { async fetch() { return new Response(CSP); } };`)
	writeClean("public/index.html", `<!doctype html><html lang="nb"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="OK"><title>OK</title><link rel="icon" href="/favicon.svg"></head><body><h1>OK</h1></body></html>`)
	writeClean("public/404.html", `<!doctype html><html lang="nb"><head><meta charset="utf-8"><title>404</title></head><body><h1>404</h1></body></html>`)
	writeClean("public/favicon.svg", `<svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	writeClean("public/_redirects", "# Legacy WP redirects\n/old /new 301\n")
	writeClean("public/_headers", "/images/*\n  Cache-Control: public, max-age=86400\n  X-Content-Type-Options: nosniff\n")
	writeClean("public/catalog.json", `[{"id":"ok"}]`)

	cleanHub, err := DiscoverSingleRepo(cleanDir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Run(cleanHub, Options{}) {
		switch f.Rule {
		case "wrangler/valid-assets-config", "wrangler/no-duplicate-routes", "assets/valid-redirects", "assets/valid-headers", "assets/valid-json", "html/csp-favicon-compatible":
			t.Errorf("unexpected finding on clean repo: %+v", f)
		}
	}
}

func TestSkyConfigIsLinted(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("web/package.json", `{"name":"reai-apps-web","private":true,"type":"module"}`)
	write("web/worker.js", `export default { fetch() { return new Response("ok"); } };`)
	write("web/public/index.html", `<!doctype html><html lang="nb"><head><meta charset="utf-8"><title>Apps</title></head><body></body></html>`)
	write("web/sky.toml", `name = "apps-test"
compatibility_date = "2025-01-01"
main = "missing.js"
workers_dev = false
domains = ["apps.example.no"]
vars.SESSION_SECRET = "committed"

[assets]
directory = "./public"
binding = "ASSETS"
not_found_handling = "404-page"
run_worker_first = ["!/app/*"]
`)
	write("web/.cloudflare/output/v1/workers/default/bundle/worker.js", `var x = 1; try {} catch {}`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, f := range Run(hub, Options{}) {
		if strings.Contains(f.File, ".cloudflare/") {
			t.Errorf("build output was linted: %+v", f)
		}
		seen[f.Rule] += f.Message + "\n"
	}
	for rule, want := range map[string]string{
		"wrangler/observability":         "missing or disabled observability",
		"wrangler/compat-date":           "older than fleet baseline",
		"structure/wrangler-entrypoints": `"missing.js" does not exist`,
		"wrangler/no-hardcoded-secrets":  "vars.SESSION_SECRET",
		"wrangler/valid-assets-config":   "404.html does not exist",
	} {
		if !strings.Contains(seen[rule], want) {
			t.Errorf("%s: want %q, got %q", rule, want, seen[rule])
		}
	}
	if !strings.Contains(seen["wrangler/valid-assets-config"], "only negative rules") {
		t.Errorf("run_worker_first was not checked: %q", seen["wrangler/valid-assets-config"])
	}
	if seen["wrangler/schema"] != "" || seen["wrangler/valid-jsonc"] != "" || seen["pkg/global-wrangler"] != "" {
		t.Errorf("unexpected findings: %v", seen)
	}

	write("web/sky.toml", `name = `)
	hub, err = DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	var loadErr bool
	for _, f := range Run(hub, Options{}) {
		loadErr = loadErr || f.Rule == "wrangler/valid-jsonc" && strings.Contains(f.Message, "failed to load")
	}
	if !loadErr {
		t.Error("an invalid sky.toml must be reported")
	}
}

func TestV212BuildTimeAndSecurityRules(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v212-bad",
		"main": "src/worker.js",
		"compatibility_date": "2026-08-03",
		"observability": { "enabled": true },
		"assets": { "directory": "./public", "binding": "ASSETS" }
	}`)
	write("src/worker.js", `import crypto from "node:crypto";
export default { async fetch() { return new Response(String(Boolean(crypto))); } };
`)
	write("public/index.html", `<!doctype html><html lang="nb"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="Test"><title>Test</title><script type="application/ld+json">{"@type":"WebSite",}</script></head><body><button type="button" onpointerdown="x()">Hi</button></body></html>`)
	write("public/logo.svg", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	write("public/_headers", "/*\n  Cache-Control: public, max-age=31536000, immutable\n")
	write("public/_redirects", "/"+strings.Repeat("a", 1005)+" /b 301\n")

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule] = true
	}
	for _, want := range []string{
		"worker/node-compat-flag",
		"assets/no-svg-script",
		"assets/headers-no-immutable-html",
		"wrangler/assets-limits",
		"html/valid-jsonld",
		"html/no-inline-event-handlers",
	} {
		if !got[want] {
			t.Errorf("expected rule %s to fire; got %v", want, got)
		}
	}
}

func TestV213D1AndSecretSafetyRules(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v213-bad",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"d1_databases": [
			{ "binding": "DB", "database_name": "app-db", "database_id": "replace-me", "migrations_dir": "migrations" }
		]
	}`)
	write("migrations/0001_init.sql", "CREATE TABLE a (id TEXT);")
	write("migrations/0001_dup.sql", "CREATE TABLE b (id TEXT);")
	write("tools/build-production.mjs", `const keys = ["name", "vars"];`)
	write("src/worker.js", `export default {
  async fetch(request, env) {
    const token = request.headers.get("authorization");
    if (token === env.ADMIN_TOKEN) {
      const email = new URL(request.url).searchParams.get("email");
      await env.DB.prepare(`+"`SELECT * FROM users WHERE email = '${email}'`"+`).all();
    }
    return new Response("ok");
  },
};
`)
	write("public/app.js", `const x = "ADMIN_TOKEN"; console.warn(x);`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule] += f.Message + "\n"
	}
	for _, want := range []string{
		"wrangler/valid-d1-config",
		"worker/no-raw-secret-compare",
		"worker/no-d1-sql-interpolation",
		"public-api/no-browser-token-leak",
	} {
		if got[want] == "" {
			t.Errorf("expected rule %s to fire; got %v", want, got)
		}
	}
	if !strings.Contains(got["wrangler/valid-d1-config"], "invalid database_id") ||
		!strings.Contains(got["wrangler/valid-d1-config"], "duplicate D1 migration prefix") ||
		!strings.Contains(got["wrangler/valid-d1-config"], "build-production.mjs") {
		t.Errorf("expected all 3 D1 config checks to fire; got %q", got["wrangler/valid-d1-config"])
	}

	// Clean D1 + timingSafeEqual + parameterized SQL must have zero findings.
	cleanDir := t.TempDir()
	writeClean := func(rel, body string) {
		t.Helper()
		p := filepath.Join(cleanDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeClean("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v213-good",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"d1_databases": [
			{ "binding": "DB", "database_name": "app-db", "database_id": "9fa1e451-20b1-4b77-9f99-b419c215543d", "migrations_dir": "migrations" }
		]
	}`)
	writeClean("migrations/0001_init.sql", "CREATE TABLE a (id TEXT);")
	writeClean("tools/build-production.mjs", `const keys = ["name", "vars", "d1_databases"];`)
	writeClean("src/worker.js", `const COLS = "id, email";
export default {
  async fetch(request, env) {
    if (typeof env.ADMIN_TOKEN === "string" && env.ADMIN_TOKEN !== "") {
      const whereClause = "WHERE email = ?";
      await env.DB.prepare(`+"`SELECT ${COLS} FROM users ${whereClause}`"+`).bind("a@b.no").all();
    }
    return new Response("ok");
  },
};
`)
	cleanHub, err := DiscoverSingleRepo(cleanDir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Run(cleanHub, Options{}) {
		switch f.Rule {
		case "wrangler/valid-d1-config", "worker/no-raw-secret-compare", "worker/no-d1-sql-interpolation":
			t.Errorf("unexpected finding on clean repo: %+v", f)
		}
	}
}

func TestV214EvergreenBuildTimeRules(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v214-bad",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"triggers": { "crons": ["bad cron"] }
	}`)
	write("src/worker.js", `export default {
  async fetch(request) {
    const url = new URL(request.url);
    const sessionToken = Math.random().toString(36).slice(2);
    if (url.pathname === "/go") {
      return Response.redirect(url.searchParams.get("next"), 302);
    }
    return new Response("ok", {
      headers: { "Set-Cookie": "admin_session=" + sessionToken + "; Path=/" },
    });
  },
};
`)
	write("public/index.html", `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="Test"><title>Test</title></head><body><script>window.x = 1;</script></body></html>`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule] += f.Message + "\n"
	}
	for _, want := range []string{
		"wrangler/valid-cron-triggers",
		"worker/no-open-redirect",
		"worker/no-math-random-security",
		"worker/no-insecure-cookie",
		"html/no-inline-script",
	} {
		if got[want] == "" {
			t.Errorf("expected rule %s to fire; got %v", want, got)
		}
	}
	if !strings.Contains(got["wrangler/valid-cron-triggers"], "invalid cron trigger") ||
		!strings.Contains(got["wrangler/valid-cron-triggers"], "scheduled()") {
		t.Errorf("expected both cron syntax and scheduled() checks; got %q", got["wrangler/valid-cron-triggers"])
	}

	// Clean repo must produce zero findings for all 5 rules.
	cleanDir := t.TempDir()
	writeClean := func(rel, body string) {
		t.Helper()
		p := filepath.Join(cleanDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeClean("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v214-good",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"triggers": { "crons": ["0 6 * * *"] }
	}`)
	writeClean("src/worker.js", `export default {
  async fetch() {
    const token = crypto.randomUUID();
    return new Response("ok", {
      headers: { "Set-Cookie": "admin_session=" + token + "; Path=/; HttpOnly; SameSite=Lax; Secure" },
    });
  },
  async scheduled() {},
};
`)
	writeClean("public/index.html", `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="OK"><title>OK</title><script type="application/ld+json">{"@type":"WebSite"}</script></head><body><script type="module" src="/app.js"></script></body></html>`)
	writeClean("public/app.js", `console.warn("ok");`)

	cleanHub, err := DiscoverSingleRepo(cleanDir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Run(cleanHub, Options{}) {
		switch f.Rule {
		case "wrangler/valid-cron-triggers", "worker/no-open-redirect", "worker/no-math-random-security", "worker/no-insecure-cookie", "html/no-inline-script":
			t.Errorf("unexpected finding on clean repo: %+v", f)
		}
	}
}

func TestV215EvergreenSafetyAndA11yRules(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v215-bad",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true }
	}`)
	write("src/worker.js", `export default {
  async fetch() {
    await crypto.subtle.digest("SHA-1", new Uint8Array(4));
    return new Response("ok", {
      headers: {
        "Cache-Control": "public, max-age=300",
        "Set-Cookie": "sid=abc; HttpOnly; SameSite=Lax",
      },
    });
  },
};
`)
	write("public/index.html", `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="Test"><title>Test</title></head><body><button type="button"><svg viewBox="0 0 16 16"><path d="M0 0"/></svg></button></body></html>`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule] = true
	}
	for _, want := range []string{
		"html/accessible-interactive-name",
		"worker/no-weak-hash",
		"worker/no-cache-set-cookie",
	} {
		if !got[want] {
			t.Errorf("expected rule %s to fire; got %v", want, got)
		}
	}

	// Clean repo must produce zero findings.
	cleanDir := t.TempDir()
	writeClean := func(rel, body string) {
		t.Helper()
		p := filepath.Join(cleanDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeClean("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v215-good",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true }
	}`)
	writeClean("src/worker.js", `export default {
  async fetch() {
    await crypto.subtle.digest("SHA-256", new Uint8Array(4));
    return new Response("ok", {
      headers: {
        "Cache-Control": "no-store",
        "Set-Cookie": "sid=abc; HttpOnly; SameSite=Lax; Secure",
      },
    });
  },
};
`)
	writeClean("public/index.html", `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="description" content="OK"><title>OK</title></head><body><button type="button" aria-label="Close"><svg viewBox="0 0 16 16"><path d="M0 0"/></svg></button><a href="/home"><img src="/logo.svg" alt="Home" width="24" height="24"></a></body></html>`)
	writeClean("public/logo.svg", `<svg xmlns="http://www.w3.org/2000/svg"></svg>`)

	cleanHub, err := DiscoverSingleRepo(cleanDir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Run(cleanHub, Options{}) {
		switch f.Rule {
		case "html/accessible-interactive-name", "worker/no-weak-hash", "worker/no-cache-set-cookie":
			t.Errorf("unexpected finding on clean repo: %+v", f)
		}
	}
}

func TestV217BindingPreservationAndReferrerOriginConflict(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v217-bad",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"triggers": { "crons": ["0 6 * * *"] },
		"send_email": [{ "name": "EMAIL", "destination_address": "store@example.no" }]
	}`)
	write("tools/build-production.mjs", `const keys = ["name", "vars", "d1_databases"];`)
	write("src/worker.js", `export default {
  async fetch(request) {
    if (request.method === "POST" && request.headers.get("Origin") !== new URL(request.url).origin) {
      return new Response("forbidden", { status: 403 });
    }
    return new Response('<form method="post"><button type="submit">Go</button></form>', {
      headers: { "Content-Type": "text/html", "Referrer-Policy": "no-referrer" },
    });
  },
  async scheduled() {},
};
`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule] += f.Message + "\n"
	}
	if !strings.Contains(got["wrangler/build-production-preserves-bindings"], `"triggers"`) ||
		!strings.Contains(got["wrangler/build-production-preserves-bindings"], `"send_email"`) {
		t.Errorf("expected triggers and send_email findings; got %q", got["wrangler/build-production-preserves-bindings"])
	}
	if got["worker/no-referrer-origin-conflict"] == "" {
		t.Errorf("expected worker/no-referrer-origin-conflict to fire; got %v", got)
	}

	// Clean repo must produce zero findings for both rules.
	cleanDir := t.TempDir()
	writeClean := func(rel, body string) {
		t.Helper()
		p := filepath.Join(cleanDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeClean("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "v217-good",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"triggers": { "crons": ["0 6 * * *"] },
		"send_email": [{ "name": "EMAIL", "destination_address": "store@example.no" }]
	}`)
	writeClean("tools/build-production.mjs", `const keys = ["name", "vars", "d1_databases", "triggers", "send_email"];`)
	writeClean("src/worker.js", `export default {
  async fetch(request) {
    if (request.method === "POST" && request.headers.get("Origin") !== new URL(request.url).origin) {
      return new Response("forbidden", { status: 403 });
    }
    if (request.headers.get("Content-Type") === "application/x-www-form-urlencoded") {
      return new Response("accepted");
    }
    return new Response("private", {
      headers: { "Referrer-Policy": "no-referrer" },
    });
  },
  async scheduled() {},
};
`)

	cleanHub, err := DiscoverSingleRepo(cleanDir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Run(cleanHub, Options{}) {
		switch f.Rule {
		case "wrangler/build-production-preserves-bindings", "worker/no-referrer-origin-conflict":
			t.Errorf("unexpected finding on clean repo: %+v", f)
		}
	}
}

func TestToolchainMinimum(t *testing.T) {
	for version, want := range map[string]bool{
		"26": false, "26.15.0": false, "26.15.1": true, "26.15.2": true,
		"26.9.10": false, "27.0.0": true, "27.0.0-alpha.0": false,
	} {
		if meetsMinimum(version, "26.15.1") != want {
			t.Errorf("unexpected result for %q with minimum 26.15.1", version)
		}
	}
}

func TestWorkerPerformanceWarnings(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "perf-warn",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		"assets": { "directory": "./public", "binding": "ASSETS", "run_worker_first": true }
	}`)
	write("public/images/hero.avif", "fake-avif")
	write("src/worker.js", `export default {
  async fetch(request, env, ctx) {
    const data = await cache.getOrFetch("site", async () => ({ status: 200, data: { a: 1, b: 2 } }));
    return Response.json(data);
  },
};
`)

	hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Severity{}
	for _, f := range Run(hub, Options{}) {
		got[f.Rule] = f.Severity
	}
	for _, want := range []string{"wrangler/selective-run-worker-first", "worker/cache-waituntil"} {
		if got[want] != SeverityWarn {
			t.Errorf("expected warn rule %s; got %v", want, got)
		}
	}

	// Clean repo with selective run_worker_first (or auth-gated comment) and ctx passed to getOrFetch.
	cleanDir := t.TempDir()
	writeClean := func(rel, body string) {
		t.Helper()
		p := filepath.Join(cleanDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeClean("wrangler.jsonc", `{
		"$schema": "https://unpkg.com/wrangler/config-schema.json",
		"name": "perf-clean",
		"main": "src/worker.js",
		"compatibility_date": "2026-12-16",
		"observability": { "enabled": true },
		// auth-gated static files
		"assets": { "directory": "./public", "binding": "ASSETS", "run_worker_first": true }
	}`)
	writeClean("public/images/hero.avif", "fake-avif")
	writeClean("src/worker.js", `export default {
  async fetch(request, env, ctx) {
    const data = await cache.getOrFetch("site", async () => ({ status: 200, data: { a: 1, b: 2 } }), ctx);
    return Response.json(data);
  },
};
`)

	cleanHub, err := DiscoverSingleRepo(cleanDir, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Run(cleanHub, Options{}) {
		if f.Rule == "wrangler/selective-run-worker-first" || f.Rule == "worker/cache-waituntil" {
			t.Errorf("unexpected performance warning on clean repo: %+v", f)
		}
	}
}
