package lint

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHTMLAnchorAndInternalLinkRules(t *testing.T) {
	dir := t.TempDir()
	pubDir := filepath.Join(dir, "public")
	if err := os.MkdirAll(filepath.Join(pubDir, "om"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pubDir, "_redirects"), []byte("/gammel /om/ 301\n/legacy/* /om/ 301\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	indexHTML := `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Test</title><meta name="description" content="Desc"></head>
<body>
  <h1 id="intro">Hei</h1>
  <a href="#intro">OK anchor</a>
  <a href="#top">OK built-in top</a>
  <a href="#finnes-ikke">Broken anchor</a>
  <a href="/">Home</a>
  <a href="/om/">Valid dir</a>
  <a href="/om">Valid clean</a>
  <a href="/gammel">Valid redirect</a>
  <a href="/legacy/foo">Valid wildcard redirect</a>
  <a href="/kontakt/">Broken internal</a>
  <a href="/missing.html">Broken html</a>
  <a href="/api/edge-info">Worker API route skipped</a>
  <a href="mailto:post@reai.no">Mail</a>
</body></html>`

	repo := &RepoContext{
		Name:        "static-site",
		AbsPath:     dir,
		Initialized: true,
		FrontendHTML: []SourceFile{
			{RelPath: "public/index.html", Content: indexHTML},
		},
		PublicFiles: map[string]map[string]bool{
			"public": {
				"/index.html":    true,
				"/om/index.html": true,
				"/_redirects":    true,
			},
		},
	}

	findings := runHTMLBatch(repo, "html/")
	var anchors, internals []Finding
	for _, f := range findings {
		switch f.Rule {
		case "html/anchor-target-exists":
			anchors = append(anchors, f)
		case "html/internal-link-exists":
			internals = append(internals, f)
		}
	}

	if len(anchors) != 1 || !strings.Contains(anchors[0].Message, "#finnes-ikke") {
		t.Fatalf("expected 1 broken anchor finding for #finnes-ikke, got %+v", anchors)
	}
	if len(internals) != 2 {
		t.Fatalf("expected 2 broken internal link findings (/kontakt/ and /missing.html), got %+v", internals)
	}
	msgs := internals[0].Message + " | " + internals[1].Message
	if !strings.Contains(msgs, "/kontakt/") || !strings.Contains(msgs, "/missing.html") {
		t.Fatalf("unexpected internal link findings: %s", msgs)
	}
}

func TestInternalLinkSkipsDynamicSiteAPIRoutes(t *testing.T) {
	repo := &RepoContext{
		Name:        "storefront",
		Initialized: true,
		ClientSources: []SourceFile{
			{RelPath: "reai/client/index.mjs", Content: "export {}"},
		},
		FrontendHTML: []SourceFile{
			{
				RelPath: "public/index.html",
				Content: `<!doctype html><html lang="nb"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Shop</title><meta name="description" content="Shop"></head><body><h1>Shop</h1><a href="/products/chair">Chair</a><a href="/broken.html">Broken</a></body></html>`,
			},
		},
		PublicFiles: map[string]map[string]bool{
			"public": {"/index.html": true},
		},
	}

	findings := runHTMLBatch(repo, "html/internal-link-exists")
	if len(findings) != 1 || !strings.Contains(findings[0].Message, "/broken.html") {
		t.Fatalf("expected only explicit /broken.html on Site API repo, got %+v", findings)
	}
}

func TestCheckExternalLinks(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/query":
			if r.URL.Query().Get("b") != "2" {
				w.WriteHeader(http.StatusNotFound)
			}
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		case "/gone":
			w.WriteHeader(http.StatusGone)
		case "/blocked":
			w.WriteHeader(http.StatusForbidden)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	// Rewrite test server URL from 127.0.0.1 to a non-ignored hostname via custom dialer? Easier: use http.Transport RoundTripper.
	client := srv.Client()
	baseTransport := client.Transport
	client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		clone := req.Clone(req.Context())
		clone.URL.Host = strings.TrimPrefix(srv.URL, "https://")
		return baseTransport.RoundTrip(clone)
	})

	repo := &RepoContext{
		Name:        "demo",
		Initialized: true,
		FrontendHTML: []SourceFile{{
			RelPath: "public/index.html",
			Content: `<a href="https://reop.no/ok">ok</a>
<a href="https://reop.no/query?a=1&amp;b=2">entity</a>
<a href="https://reop.no/missing">missing</a>
<a href="https://reop.no/gone#sec">gone</a>
<a href="https://reop.no/blocked">blocked</a>
<a href="https://example.com/ignored">ignored</a>`,
		}},
	}

	findings := checkRepoExternalLinks(repo, client)
	if len(findings) != 2 {
		t.Fatalf("expected 2 external link errors (404 and 410), got %+v", findings)
	}
	combined := findings[0].Message + " | " + findings[1].Message
	if !strings.Contains(combined, "HTTP 404") || !strings.Contains(combined, "HTTP 410") {
		t.Fatalf("expected 404 and 410 findings, got %s", combined)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}
