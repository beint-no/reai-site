package lint

import (
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDoubleEscape(t *testing.T) {
	cases := map[string]bool{
		`<title>Bakst &amp;amp; Glede</title>`:                                        true,
		`<meta name="description" content="Salt &amp;quot;og&amp;quot; pepper">`:      true,
		`<p>5 &amp;#8211; 6</p>`:                                                      true,
		`<title>Bakst &amp; Glede</title><p>a &lt; b</p>`:                             false,
		`<section data-product="{&quot;html&quot;:&quot;&amp;lt;p&amp;gt;&quot;}">`:   false,
		`<p>Write <code>&amp;amp;</code> for an ampersand</p>`:                        false,
		`<a href="/?a=1&amp;b=2">Next</a><script>const s = "&amp;amp;";</script><p>x`: false,
	}
	for html, want := range cases {
		repo := &RepoContext{Name: "site", FrontendHTML: []SourceFile{{RelPath: "public/index.html", Content: html}}}
		if got := len(findDoubleEscapes(repo)) == 1; got != want {
			t.Errorf("%s: reported=%v, want %v", html, got, want)
		}
	}
}

func writeAvif(t *testing.T, dir, rel string, width uint32, size int) PublicAsset {
	t.Helper()
	data := make([]byte, size)
	copy(data[40:], "ispe")
	binary.BigEndian.PutUint32(data[48:], width)
	binary.BigEndian.PutUint32(data[52:], 600)
	file := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatal(err)
	}
	_, web, _ := strings.Cut(rel, "public")
	return PublicAsset{RelPath: rel, WebPath: web, Ext: ".avif", Size: int64(size)}
}

func TestLargeImageNeedsSrcset(t *testing.T) {
	dir := t.TempDir()
	repo := &RepoContext{Name: "site", AbsPath: dir, PublicAssets: []PublicAsset{
		writeAvif(t, dir, "public/hero.avif", 1600, 90_000),
		writeAvif(t, dir, "public/worker-hero.avif", 1536, 90_000),
		writeAvif(t, dir, "public/narrow.avif", 800, 90_000),
		writeAvif(t, dir, "public/light.avif", 1600, 9_000),
		writeAvif(t, dir, "public/a/picture.avif", 1600, 90_000),
		writeAvif(t, dir, "public/a/ready.avif", 1600, 90_000),
		writeAvif(t, dir, "public/a/relative.avif", 1600, 90_000),
		writeAvif(t, dir, "other/public/hero.avif", 1600, 90_000),
	}}
	repo.FrontendHTML = []SourceFile{{RelPath: "public/a/index.html", Content: "<main>\n" +
		`<img src="/hero.avif" alt=""><img src="/hero.avif" alt=""><img src="/narrow.avif" alt=""><img src="/light.avif" alt="">` +
		`<picture><source srcset="/a/p-800.avif 800w"><img src="/a/picture.avif" alt=""></picture>` +
		`<img src="/a/ready.avif" srcset="/a/ready-800.avif 800w, /a/ready.avif 1600w" sizes="100vw" alt="">` +
		`<img src="relative.avif" alt=""></main>`}}
	repo.WorkerSources = []SourceFile{{RelPath: "src/worker.js", Content: "`<img src=\"/worker-hero.avif\" alt=\"${alt}\"><img src=\"${url}\">`"}}
	var got []string
	for _, f := range findLargeImagesWithoutSrcset(repo) {
		if f.Severity != SeverityWarn {
			t.Errorf("severity = %s, want warn", f.Severity)
		}
		got = append(got, f.File+" "+strings.Fields(f.Message)[0])
	}
	want := []string{"public/a/index.html /hero.avif", "public/a/index.html /a/relative.avif", "src/worker.js /worker-hero.avif"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSampleLivePages(t *testing.T) {
	candidates := []string{"/", "/a", "https://shop.no/a", "https://other.no/x", "/cart", "/checkout/start", "/brochure.pdf", "mailto:a@shop.no", "/b?x=1&amp;y=2", "/c", "/d"}
	got := sampleLivePages("https://shop.no/", candidates, 10)
	want := []string{"https://shop.no/", "https://shop.no/a", "https://shop.no/b?x=1&y=2", "https://shop.no/c", "https://shop.no/d"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := sampleLivePages("https://shop.no/", candidates, 3); len(got) != 3 {
		t.Fatalf("limit ignored: %q", got)
	}
}

func TestLiveDomainsAndExternalAccounts(t *testing.T) {
	hub := &HubContext{
		Repos: []*RepoContext{
			{Name: "managed", Wranglers: []WranglerConfig{{RelPath: "wrangler.jsonc", Name: "managed", Main: "src/worker.js"}}},
			{Name: "own-account", Wranglers: []WranglerConfig{{RelPath: "wrangler.jsonc", Name: "theirs", Main: "src/worker.js", AccountID: "0123"}}},
		},
		LiveDomains: map[string][]string{"managed": {"managed.no"}, "own-account": {"shop.theirs.no"}},
	}
	var got []string
	for _, target := range collectLiveTargets(hub) {
		if target.HasWWW != (target.ApexDomain == "managed.no") {
			t.Errorf("%s: HasWWW = %v", target.ApexDomain, target.HasWWW)
		}
		got = append(got, target.Repo+" "+target.ApexDomain+" "+target.WorkersDev)
	}
	want := []string{"managed  managed.respiro.workers.dev", "managed managed.no ", "own-account shop.theirs.no "}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestLintLivePages(t *testing.T) {
	page := func(body string) string {
		return `<!doctype html><html lang="nb"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Side</title><meta name="description" content="Tekst"></head><body><img src="/not-on-disk.avif" alt="" width="1" height="1">` + body + `</body></html>`
	}
	home := page("")
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sitemap.xml":
			_, _ = w.Write([]byte("<urlset><url><loc>" + srv.URL + "/a</loc></url><url><loc>" + srv.URL + "/b</loc></url><url><loc>" + srv.URL + "/gone</loc></url></urlset>"))
		case "/":
			_, _ = w.Write([]byte(home))
		case "/a", "/b":
			_, _ = w.Write([]byte(page(`<button>Kjøp</button>`)))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	run := func() (got []Finding) {
		lintLivePages(srv.Client(), srv.URL+"/", "site", func(f Finding) {
			if f.Severity == SeverityError {
				got = append(got, f)
			}
		})
		return got
	}
	got := run()
	if len(got) != 1 || got[0].Rule != "live/html" || !strings.HasPrefix(got[0].Message, "html/button-type: ") || !strings.HasSuffix(got[0].Message, "(2 of 3 pages checked)") {
		t.Fatalf("got %+v", got)
	}
	home = page(`<link href="/wp-content/theme.css">`)
	if got := run(); len(got) != 0 {
		t.Fatalf("linted another platform's site: %+v", got)
	}
}

func TestSearchFindings(t *testing.T) {
	const home = "https://shop.no/"
	page := func(path, description, extra string) livePage {
		return livePage{Address: home + path, HTML: `<meta property="og:image" content="x.jpg"><meta name="description" content="` + description + `">` + extra}
	}
	rules := func(hasSitemap bool, pages ...livePage) []string {
		var out []string
		for _, f := range searchFindings("shop", home, hasSitemap, pages) {
			out = append(out, f.Rule+" "+strings.TrimPrefix(f.File, home))
		}
		slices.Sort(out)
		return out
	}
	good := page("products/lamp", "En lampe", `<script type="application/ld+json">{"@type": "Product"}</script>`)
	if got := rules(true, page("", "Hjem", ""), good, page("products", "Alle", "")); len(got) != 0 {
		t.Fatalf("false alarms: %q", got)
	}
	hidden := page("products/x", "Samme", "")
	hidden.NoIndex = true
	got := rules(false, page("", "Samme", ""), page("a", "Samme", ""), page("products/b", "Samme", ""), hidden, livePage{Address: home + "c", HTML: "<p>"})
	want := []string{"search/product-data products/b", "search/share-image c", "search/sitemap ", "search/unique-description ", "search/unique-description a", "search/unique-description products/b"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestShareImageFormat(t *testing.T) {
	for address, want := range map[string]bool{
		"https://shop.no/hero.avif":     true,
		"https://shop.no/logo.svg?v=1":  true,
		"https://shop.no/og-image.jpg":  false,
		"https://shop.no/card.png":      false,
		"https://shop.no/avif/card.jpg": false,
	} {
		repo := &RepoContext{Name: "site", FrontendHTML: []SourceFile{{RelPath: "public/index.html", Content: `<html><head><meta property="og:image" content="` + address + `"></head></html>`}}}
		if got := len(runHTMLBatch(repo, "html/og-image-format")) == 1; got != want {
			t.Errorf("%s: reported=%v, want %v", address, got, want)
		}
	}
}

func TestFieldFontSize(t *testing.T) {
	cases := map[string]bool{
		`.search input { font-size: 0.8rem }`:                                               true,
		`.a, .b select{font:14px/1.2 inherit}`:                                              true,
		`@media (min-width: 900px) { textarea { color: red; font-size: 15.2px; } }`:         true,
		`.search input { font: inherit; }`:                                                  false,
		`.search input { font-size: 1rem }`:                                                 false,
		`.search .input-label { font-size: 12px }`:                                          false,
		`input[type="checkbox"] { font-size: 12px }`:                                        false,
		`input::placeholder { font-size: 12px }`:                                            false,
		`/* input { font-size: 12px } */`:                                                   false,
		`input { font-size: 12px } @media (max-width: 700px) { input { font-size: 16px } }`: false,
	}
	for css, want := range cases {
		repo := &RepoContext{Name: "site", FrontendCSS: []SourceFile{{RelPath: "public/a.css", Content: css}}}
		if got := len(findSmallFieldText(repo)) == 1; got != want {
			t.Errorf("%s: reported=%v, want %v", css, got, want)
		}
	}
}

func TestObjectText(t *testing.T) {
	for html, want := range map[string]bool{
		`<head><meta name="a">[object Object]</head>`: true,
		`<p title="[object Object]">Hei</p>`:          true,
		`<script>x === "[object Object]"</script>`:    false,
		`<p>Hei</p>`: false,
	} {
		repo := &RepoContext{Name: "site", FrontendHTML: []SourceFile{{RelPath: "public/index.html", Content: html}}}
		if got := len(findObjectText(repo)) == 1; got != want {
			t.Errorf("%s: reported=%v, want %v", html, got, want)
		}
	}
}

func TestDuplicateFonts(t *testing.T) {
	dir := t.TempDir()
	var assets []PublicAsset
	for rel, data := range map[string]string{
		"public/fonts/a-400.woff2":     "same font",
		"public/fonts/a-700.woff2":     "same font",
		"public/fonts/b-400.woff2":     "samE font",
		"two/public/fonts/a-400.woff2": "same font",
	} {
		file := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		_, web, _ := strings.Cut(rel, "public")
		assets = append(assets, PublicAsset{RelPath: rel, WebPath: web, Ext: ".woff2", Size: int64(len(data))})
	}
	slices.SortFunc(assets, func(a, b PublicAsset) int { return strings.Compare(a.RelPath, b.RelPath) })
	got := findDuplicateFonts(&RepoContext{Name: "site", AbsPath: dir, PublicAssets: assets})
	if len(got) != 1 || got[0].File != "public/fonts/a-700.woff2" || !strings.Contains(got[0].Message, "/fonts/a-400.woff2") {
		t.Fatalf("got %+v", got)
	}
}

func TestIconSquare(t *testing.T) {
	dir := t.TempDir()
	wide := writeAvif(t, dir, "public/assets/logo.avif", 1600, 4096)
	square := writeAvif(t, dir, "public/assets/mark.avif", 600, 4096)
	cases := map[string]bool{
		`<link rel="icon" href="/assets/logo.avif">`:             true,
		`<link rel="icon" href="assets/logo.avif?v=2">`:          true,
		`<link href="/assets/logo.avif" rel="apple-touch-icon">`: true,
		`<link rel="icon" href="/assets/mark.avif">`:             false,
		`<link rel="icon" href="/assets/missing.avif">`:          false,
		`<link rel="preload" href="/assets/logo.avif">`:          false,
	}
	for html, want := range cases {
		repo := &RepoContext{Name: "site", AbsPath: dir, PublicAssets: []PublicAsset{wide, square},
			FrontendHTML: []SourceFile{{RelPath: "public/index.html", Content: html + html}}}
		if got := len(findIconsNotSquare(repo)); got != map[bool]int{true: 1}[want] {
			t.Errorf("%s: %d findings, want reported=%v", html, got, want)
		}
	}
}
