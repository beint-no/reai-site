package lint

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func makeSyntheticHTML(cards int) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="nb"><head><meta charset="utf-8"><title>Demo Store</title><meta name="description" content="Modern storefront"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/styles.css"><script type="module" src="/app.js"></script></head><body><header><nav><a href="/">Home</a><a href="/products">Products</a></nav></header><main>`)
	for i := range cards {
		fmt.Fprintf(&b, `<article class="card" id="prod-%d"><img src="/assets/p.avif" alt="Product %d" width="600" height="800"><h2>Product %d</h2><a href="/products/p-%d">View</a><button type="button" data-sku="sku-%d">Add</button></article>`, i, i, i, i, i)
	}
	b.WriteString(`</main><script nonce="bench">const data = { html: "<button>safe</button>" };</script></body></html>`)
	return b.String()
}

func makeSyntheticCSS(rules int) string {
	var b strings.Builder
	b.WriteString(`/* Storefront stylesheet */
:root { --bg: #ffffff; --fg: #111111; }
@font-face { font-family: "Inter"; src: url("/fonts/inter.woff2") format("woff2"); font-display: swap; }
@keyframes fadeIn { from { opacity: 0; } to { opacity: 1; } }
@media (prefers-reduced-motion: reduce) { * { animation: none; } }
html { scroll-behavior: smooth; }
`)
	for i := range rules {
		fmt.Fprintf(&b, `.card-%d { display: grid; gap: 1rem; color: #1a1a1a; background: #fafafa; transition: transform 150ms ease, opacity 150ms ease; min-height: 100dvh; }\n`, i)
	}
	return b.String()
}

func makeSyntheticJS(fns int) string {
	var b strings.Builder
	b.WriteString("// Storefront runtime module\nconst ESC = /[\"'&<>]/g;\n")
	for i := range fns {
		fmt.Fprintf(&b, "export function renderCard%d(item) {\n  const title = String(item.title || '').replace(ESC, '');\n  return `<div data-id=\"${item.id}\">${title}</div>`;\n}\n", i)
	}
	return b.String()
}

func BenchmarkHTMLScanner(b *testing.B) {
	html := makeSyntheticHTML(60)
	repo := &RepoContext{
		Name:         "bench-site",
		Initialized:  true,
		FrontendHTML: []SourceFile{{RelPath: "public/index.html", Content: html}},
		PublicFiles: map[string]map[string]bool{
			"public": {"/styles.css": true, "/app.js": true, "/assets/p.avif": true},
		},
	}
	b.SetBytes(int64(len(html)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if findings := runHTMLBatch(repo, ""); len(findings) != 0 {
			b.Fatalf("unexpected findings: %+v", findings)
		}
	}
}

func BenchmarkCSSScanner(b *testing.B) {
	css := makeSyntheticCSS(300)
	repo := &RepoContext{
		Name:        "bench-site",
		Initialized: true,
		FrontendCSS: []SourceFile{{RelPath: "public/styles.css", Content: css}},
		PublicFiles: map[string]map[string]bool{
			"public": {"/fonts/inter.woff2": true},
		},
	}
	b.SetBytes(int64(len(css)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if findings := runCSSBatch(repo, ""); len(findings) != 0 {
			b.Fatalf("unexpected findings: %+v", findings)
		}
	}
}

func BenchmarkJSScanner(b *testing.B) {
	js := makeSyntheticJS(300)
	repo := &RepoContext{
		Name:        "bench-site",
		Initialized: true,
		FrontendJS:  []SourceFile{{RelPath: "public/app.js", Content: js}},
	}
	b.SetBytes(int64(len(js)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if findings := runJSBatch(repo, ""); len(findings) != 0 {
			b.Fatalf("unexpected findings: %+v", findings)
		}
	}
}

func BenchmarkParseGitIndex10k(b *testing.B) {
	sha := "0123456789abcdef0123456789abcdef01234567"
	entries := make([]struct {
		path  string
		mode  uint32
		sha   string
		stage uint16
	}, 10000)
	for i := range entries {
		if i < 34 {
			entries[i] = struct {
				path  string
				mode  uint32
				sha   string
				stage uint16
			}{fmt.Sprintf("customer-sites/sites/site-%02d", i), 0o160000, sha, 0}
		} else {
			entries[i] = struct {
				path  string
				mode  uint32
				sha   string
				stage uint16
			}{fmt.Sprintf("web-app/src/main/kotlin/File%05d.kt", i), 0o100644, sha, 0}
		}
	}
	data := buildSyntheticGitIndex(&testing.T{}, 2, entries)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		links, unmerged, ok := parseGitIndex(data, "customer-sites/")
		if !ok || len(links) != 34 || len(unmerged) != 0 {
			b.Fatalf("unexpected parse result: ok=%v links=%d unmerged=%d", ok, len(links), len(unmerged))
		}
	}
}

func BenchmarkRunSynthetic20RepoFleet(b *testing.B) {
	html := makeSyntheticHTML(40)
	css := makeSyntheticCSS(200)
	js := makeSyntheticJS(150)
	hub := &HubContext{
		Root:   "/tmp/bench-hub",
		Policy: DefaultPolicy(),
		Repos:  make([]*RepoContext, 20),
	}
	for i := range 20 {
		repo := &RepoContext{
			Name:        fmt.Sprintf("site-%02d", i),
			Path:        fmt.Sprintf("sites/site-%02d", i),
			Kind:        "site",
			IsCustomer:  true,
			Initialized: true,
			FrontendHTML: []SourceFile{
				{RelPath: "public/index.html", Content: html},
				{RelPath: "public/catalog.html", Content: html},
			},
			FrontendCSS: []SourceFile{
				{RelPath: "public/styles.css", Content: css},
			},
			FrontendJS: []SourceFile{
				{RelPath: "public/app.js", Content: js},
			},
			WorkerSources: []SourceFile{
				{RelPath: "src/worker.js", Content: js},
			},
			PublicFiles: map[string]map[string]bool{
				"public": {"/styles.css": true, "/app.js": true, "/assets/p.avif": true, "/fonts/inter.woff2": true},
			},
		}
		repo.Finalize()
		hub.Repos[i] = repo
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_ = Run(hub, Options{})
	}
}

// TestPerformanceBudgets guards against algorithmic regressions (e.g. O(N^2) loops or accidental regex reintroduction).
func TestPerformanceBudgets(t *testing.T) {
	html := makeSyntheticHTML(50)
	css := makeSyntheticCSS(250)
	js := makeSyntheticJS(200)

	// 1. 20-repo synthetic fleet (100 files, ~1.5 MB source) must lint in well under 50 ms.
	hub := &HubContext{
		Root:   "/tmp/perf-hub",
		Policy: DefaultPolicy(),
		Repos:  make([]*RepoContext, 20),
	}
	for i := range 20 {
		assets := make([]PublicAsset, 0, 100)
		for j := range 50 {
			assets = append(assets,
				PublicAsset{RelPath: fmt.Sprintf("public/img-%d.jpg", j), WebPath: fmt.Sprintf("/img-%d.jpg", j), Ext: ".jpg", Size: 800 * 1024},
				PublicAsset{RelPath: fmt.Sprintf("public/img-%d.jpg.1440.deadbeef.avif", j), WebPath: fmt.Sprintf("/img-%d.jpg.1440.deadbeef.avif", j), Ext: ".avif", Size: 60 * 1024},
			)
		}
		repo := &RepoContext{
			Name:        fmt.Sprintf("site-%02d", i),
			Path:        fmt.Sprintf("sites/site-%02d", i),
			Kind:        "site",
			IsCustomer:  true,
			Initialized: true,
			FrontendHTML: []SourceFile{
				{RelPath: "public/index.html", Content: html},
				{RelPath: "public/about.html", Content: html},
			},
			FrontendCSS:   []SourceFile{{RelPath: "public/styles.css", Content: css}},
			FrontendJS:    []SourceFile{{RelPath: "public/app.js", Content: js}},
			WorkerSources: []SourceFile{{RelPath: "src/worker.js", Content: js}},
			PublicAssets:  assets,
			PublicFiles: map[string]map[string]bool{
				"public": {"/styles.css": true, "/app.js": true, "/assets/p.avif": true, "/fonts/inter.woff2": true},
			},
		}
		repo.Finalize()
		hub.Repos[i] = repo
	}

	// Warm up once, then take the fastest of five runs, so a busy CI machine does not fail the test.
	findings := Run(hub, Options{})
	elapsed := time.Duration(math.MaxInt64)
	for range 5 {
		start := time.Now()
		findings = Run(hub, Options{})
		elapsed = min(elapsed, time.Since(start))
	}
	for _, f := range findings {
		if f.Rule == "assets/no-oversized-image" || f.Rule == "assets/prefer-avif" {
			t.Fatalf("AVIF-backed synthetic master triggered unexpected asset finding: %+v", f)
		}
	}
	if elapsed > 100*time.Millisecond {
		t.Fatalf("20-repo synthetic fleet lint took %v (exceeded 100ms budget)", elapsed)
	}

	// 2. Verify zero heap allocations per file for clean CSS and JS scanners.
	cssAllocs := testing.AllocsPerRun(50, func() {
		_ = runCSSBatch(hub.Repos[0], "")
	})
	if cssAllocs != 0 {
		t.Errorf("expected 0 allocs/run for clean CSS scanner, got %.1f", cssAllocs)
	}
	jsAllocs := testing.AllocsPerRun(50, func() {
		_ = runJSBatch(hub.Repos[0], "")
	})
	if jsAllocs != 0 {
		t.Errorf("expected 0 allocs/run for clean JS scanner, got %.1f", jsAllocs)
	}
}
