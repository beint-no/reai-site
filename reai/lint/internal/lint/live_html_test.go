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
		lintLivePages(srv.Client(), srv.URL+"/", "site", func(f Finding) { got = append(got, f) })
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
