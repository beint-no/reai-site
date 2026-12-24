package lint

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAllRulesCatalogIntegrity(t *testing.T) {
	rules := AllRules()
	if len(rules) < 55 {
		t.Fatalf("expected at least 55 registered rules, got %d", len(rules))
	}
	seen := make(map[string]bool, len(rules))
	for _, r := range rules {
		if r.ID == "" {
			t.Fatal("found rule with empty ID")
		}
		if seen[r.ID] {
			t.Fatalf("duplicate rule ID: %q", r.ID)
		}
		seen[r.ID] = true
		if r.Severity != SeverityError && r.Severity != SeverityWarn {
			t.Fatalf("rule %q has invalid severity %q", r.ID, r.Severity)
		}
		if r.Description == "" {
			t.Fatalf("rule %q has empty description", r.ID)
		}
	}
	// Verify promoted hard-error rules stay SeverityError.
	for _, mustBeError := range []string{
		"html/button-type",
		"assets/no-oversized-image",
		"assets/kebab-case-filename",
		"html/label-for-exists",
		"html/no-nested-interactive",
		"html/img-dimensions",
		"html/no-multiple-h1",
		"html/no-placeholder-text",
		"css/no-magic-z-index",
	} {
		found := false
		for _, r := range rules {
			if r.ID == mustBeError {
				found = true
				if r.Severity != SeverityError {
					t.Errorf("expected rule %q to be SeverityError, got %q", mustBeError, r.Severity)
				}
			}
		}
		if !found {
			t.Errorf("expected rule %q to be registered in AllRules()", mustBeError)
		}
	}
}

func TestHTMLScannerCorrectnessAndEdgeCases(t *testing.T) {
	t.Run("ignores HTML comments and script/style rawtext bodies", func(t *testing.T) {
		repo := &RepoContext{
			Name:        "edge-html",
			Initialized: true,
			FrontendHTML: []SourceFile{{
				RelPath: "public/index.html",
				Content: `<!doctype html>
<html lang="nb">
<head>
  <meta charset="utf-8">
  <title>ÆØÅ Storefront</title>
  <meta name="description" content="Norsk nettbutikk">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <!-- <meta http-equiv="refresh" content="0;url=/bad">
       <script src="https://unpkg.com/jquery/jquery.min.js"></script> -->
  <style>
    /* <center><img src="http://insecure.example/a.jpg"><button>NoType</button> */
    .x::after { content: "<iframe src='/x'></iframe>"; }
  </style>
</head>
<body>
  <!-- <a href="#" target="_blank" onclick="alert(1)"><button>Nested</button></a> -->
  <label for="email">E-post</label>
  <input id="email" type="email">
  <label for="${dynamicId}">Dynamic</label>
  <a href="/catalog">Katalog</a>
  <button type="button">Legg i kurv</button>
  <iframe title="Kart over butikken" src="https://maps.example"></iframe>
  <script nonce="test">
    const html = '<button>InsideJS</button><img src="http://bad.example/x.jpg"><div tabindex="9"></div>';
    document.body.dataset.sample = html;
  </script>
</body>
</html>`,
			}},
		}
		findings := runHTMLBatch(repo, "")
		if len(findings) != 0 {
			t.Fatalf("expected 0 findings when bad markup is only in comments/rawtext, got %+v", findings)
		}
	})

	t.Run("catches label-for-exists, nested interactive, button-type error, and exact UTF-8 line numbers", func(t *testing.T) {
		repo := &RepoContext{
			Name:        "bad-html",
			Initialized: true,
			FrontendHTML: []SourceFile{{
				RelPath: "public/form.html",
				Content: "<!doctype html>\n" +
					"<html lang=\"nb\">\n" +
					"<head>\n" +
					"  <meta charset=\"utf-8\">\n" +
					"  <title>Skjema æøå</title>\n" +
					"  <meta name=\"description\" content=\"Beskrivelse\">\n" +
					"  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1, maximum-scale=1.0\">\n" +
					"</head>\n" +
					"<body>\n" +
					"  <label for=\"ghost-id\">Spøkelse</label>\n" +
					"  <a href=\"/buy\"><button>Kjøp nå</button></a>\n" +
					"</body>\n" +
					"</html>\n",
			}},
		}
		findings := runHTMLBatch(repo, "")
		byRule := map[string]Finding{}
		for _, f := range findings {
			byRule[f.Rule] = f
		}
		cases := []struct {
			rule string
			line int
			sev  Severity
		}{
			{"html/viewport-meta", 7, SeverityError},
			{"html/label-for-exists", 10, SeverityError},
			{"html/no-nested-interactive", 11, SeverityError},
			{"html/button-type", 11, SeverityError},
		}
		for _, tc := range cases {
			f, ok := byRule[tc.rule]
			if !ok {
				t.Errorf("expected rule %q to trigger (got %+v)", tc.rule, findings)
				continue
			}
			if f.Line != tc.line {
				t.Errorf("rule %q: got line %d, want %d", tc.rule, f.Line, tc.line)
			}
			if f.Severity != tc.sev {
				t.Errorf("rule %q: got severity %q, want %q", tc.rule, f.Severity, tc.sev)
			}
		}
	})

	t.Run("respects single-rule prefix filtering", func(t *testing.T) {
		hub := &HubContext{
			Policy: DefaultPolicy(),
			Repos: []*RepoContext{{
				Name:        "filter-test",
				Initialized: true,
				FrontendHTML: []SourceFile{{
					RelPath: "public/index.html",
					Content: `<!doctype html><html><body><button>X</button><img src="/a.png"></body></html>`,
				}},
			}},
		}
		findings := Run(hub, Options{RulePrefix: "html/button-type"})
		if len(findings) != 1 || findings[0].Rule != "html/button-type" {
			t.Fatalf("expected exactly 1 html/button-type finding, got %+v", findings)
		}
	})

	t.Run("handles uppercase tags, single/unquoted attributes, and word boundaries", func(t *testing.T) {
		repo := &RepoContext{
			Name:        "attrs",
			Initialized: true,
			FrontendHTML: []SourceFile{{
				RelPath: "public/a.html",
				Content: "<A HREF=https://example.com TARGET=_BLANK REL='xnoopener'>Bad</A>\n<IMG SRC='/ok.avif'>\n<DIV TABINDEX=+4></DIV>\n",
			}},
		}
		findings := runHTMLBatch(repo, "")
		seen := map[string]bool{}
		for _, f := range findings {
			seen[f.Rule] = true
		}
		for _, want := range []string{"html/link-noopener", "html/img-alt", "html/no-positive-tabindex"} {
			if !seen[want] {
				t.Errorf("expected %q to trigger on uppercase/unquoted HTML, seen=%v", want, seen)
			}
		}
	})
}

func TestCSSScannerCorrectnessAndEdgeCases(t *testing.T) {
	t.Run("ignores commented-out violations, ID selectors, and scroll-behavior", func(t *testing.T) {
		repo := &RepoContext{
			Name:        "clean-css",
			Initialized: true,
			FrontendCSS: []SourceFile{{
				RelPath: "public/styles.css",
				Content: `
/*
  @import url("https://fonts.googleapis.com/css2?family=Inter");
  .bad { -webkit-transition: all 0.2s; word-wrap: break-word; color: #12345; width: expression(1); behavior: url(x.htc); float: left; height: 100vh; }
*/
html {
  scroll-behavior: smooth;
  overscroll-behavior: contain;
}
#abcde, #1234567 {
  color: #fff;
  background: #11223344;
  transition: opacity 150ms ease, transform 150ms ease;
  min-height: 100dvh;
}
@font-face {
  font-family: "Brand";
  src: url("/fonts/brand.woff2") format("woff2");
  font-display: swap;
}
@keyframes fade {
  from { opacity: 0; }
  to { opacity: 1; }
}
@media (prefers-reduced-motion: reduce) {
  * { animation: none; }
}
.important-outside { color: red !important; }
`,
			}},
			PublicFiles: map[string]map[string]bool{
				"public": {"/fonts/brand.woff2": true},
			},
		}
		findings := runCSSBatch(repo, "")
		if len(findings) != 0 {
			t.Fatalf("expected 0 CSS findings on clean stylesheet, got %+v", findings)
		}
	})

	t.Run("catches behavior:, -moz-binding:, invalid 7-digit hex, and !important inside keyframes", func(t *testing.T) {
		repo := &RepoContext{
			Name:        "bad-css",
			Initialized: true,
			FrontendCSS: []SourceFile{{
				RelPath: "public/bad.css",
				Content: ".a {\n  behavior: url(foo.htc);\n  color: #abcdef0;\n}\n@keyframes k {\n  50% { opacity: 0.5 !important; }\n}\n",
			}},
		}
		findings := runCSSBatch(repo, "")
		seen := map[string]int{}
		for _, f := range findings {
			seen[f.Rule] = f.Line
		}
		if seen["css/no-css-expression"] != 2 {
			t.Errorf("expected css/no-css-expression on line 2, got %v", seen)
		}
		if seen["css/no-invalid-hex"] != 3 {
			t.Errorf("expected css/no-invalid-hex on line 3, got %v", seen)
		}
		if seen["css/no-important-in-keyframes"] != 6 {
			t.Errorf("expected css/no-important-in-keyframes on line 6, got %v", seen)
		}
		if seen["css/prefers-reduced-motion"] != 5 {
			t.Errorf("expected css/prefers-reduced-motion on line 5, got %v", seen)
		}
	})
}

func TestJSScannerCorrectnessAndEdgeCases(t *testing.T) {
	t.Run("ignores comments, string literals, method calls, and handles regex literals with quotes", func(t *testing.T) {
		repo := &RepoContext{
			Name:        "clean-js",
			Initialized: true,
			FrontendJS: []SourceFile{{
				RelPath: "public/app.js",
				Content: `
// var legacy = 1; eval('1'); console.log('x'); alert('y'); debugger; setTimeout("x", 1);
/*
  with (obj) { document.write('x'); new Function('x'); obj.__proto__ = {}; }
*/
const quoteStrip = /["']/g;
const msg = "var x = 1; console.log('ok'); alert('no'); debugger; setTimeout('no', 1)";
const tpl = ` + "`alert(1); var x = 2; ${quoteStrip.source}`" + `;
const helper = { alert() {}, confirm() {}, prompt() {}, eval() {} };
helper.alert();
helper.confirm();
helper.prompt();
helper.eval();
setTimeout(() => console.warn(msg, tpl), 10);
`,
			}},
		}
		findings := runJSBatch(repo, "")
		if len(findings) != 0 {
			t.Fatalf("expected 0 JS findings on clean JS with comments/strings/regexes, got %+v", findings)
		}
	})

	t.Run("catches ts-ignore in comments, javascript: in strings, eval inside template interpolation, and code after regex", func(t *testing.T) {
		repo := &RepoContext{
			Name:        "bad-js",
			Initialized: true,
			FrontendJS: []SourceFile{{
				RelPath: "public/bad.js",
				Content: "const re = /[\"']/g;\n" +
					"// @ts-nocheck\n" +
					"const u = 'javascript:void(0)';\n" +
					"const s = `${setInterval('tick()', 100)}`;\n" +
					"window.confirm('sure?');\n" +
					"with (obj) { console.log(re, u, s); }\n",
			}},
		}
		findings := runJSBatch(repo, "")
		seen := map[string]int{}
		for _, f := range findings {
			seen[f.Rule] = f.Line
		}
		want := map[string]int{
			"js/no-ts-ignore":            2,
			"js/no-unsafe-sinks":         3,
			"js/no-implied-eval":         4,
			"js/no-alert-confirm-prompt": 5,
			"js/no-proto-or-with":        6,
			"js/no-console-log":          6,
		}
		for rule, wantLine := range want {
			if seen[rule] != wantLine {
				t.Errorf("rule %q: got line %d, want %d (all=%v)", rule, seen[rule], wantLine, seen)
			}
		}
	})
}

func buildSyntheticGitIndex(t *testing.T, version uint32, entries []struct {
	path  string
	mode  uint32
	sha   string
	stage uint16
}) []byte {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteString("DIRC")
	_ = binary.Write(&buf, binary.BigEndian, version)
	_ = binary.Write(&buf, binary.BigEndian, uint32(len(entries)))

	var prevPath string
	for _, e := range entries {
		entryStart := buf.Len()
		var header [62]byte
		binary.BigEndian.PutUint32(header[24:28], e.mode)
		oid, err := hex.DecodeString(e.sha)
		if err != nil || len(oid) != 20 {
			t.Fatalf("bad sha %q", e.sha)
		}
		copy(header[40:60], oid)
		nameLen := len(e.path)
		if nameLen > 0x0fff {
			nameLen = 0x0fff
		}
		flags := (e.stage << 12) | uint16(nameLen)
		if version == 3 {
			flags |= 0x4000 // exercise v3 extended flags
		}
		binary.BigEndian.PutUint16(header[60:62], flags)
		buf.Write(header[:])
		if version == 3 {
			buf.Write([]byte{0, 0})
		}

		if version == 4 {
			common := 0
			for common < len(prevPath) && common < len(e.path) && prevPath[common] == e.path[common] {
				common++
			}
			strip := len(prevPath) - common
			// Encode single-byte or multi-byte Git offset varint
			if strip < 0x80 {
				buf.WriteByte(byte(strip))
			} else {
				var tmp []byte
				v := strip
				tmp = append(tmp, byte(v&0x7f))
				v >>= 7
				for v > 0 {
					v--
					tmp = append(tmp, byte((v&0x7f)|0x80))
					v >>= 7
				}
				for k := len(tmp) - 1; k >= 0; k-- {
					buf.WriteByte(tmp[k])
				}
			}
			buf.WriteString(e.path[common:])
			buf.WriteByte(0)
			prevPath = e.path
		} else {
			buf.WriteString(e.path)
			buf.WriteByte(0)
			entryLen := buf.Len() - entryStart
			pad := (8 - (entryLen & 7)) & 7
			for range pad {
				buf.WriteByte(0)
			}
		}
	}
	return buf.Bytes()
}

func TestParseGitIndexVersionsAndConflicts(t *testing.T) {
	shaA := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	shaB := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	shaC := "cccccccccccccccccccccccccccccccccccccccc"

	entries := []struct {
		path  string
		mode  uint32
		sha   string
		stage uint16
	}{
		{"README.md", 0o100644, shaA, 0},
		{"customer-sites/resources/reai-site", 0o160000, shaA, 0},
		{"customer-sites/sites/alpha", 0o160000, shaB, 0},
		{"customer-sites/sites/conflicted", 0o160000, shaB, 2},
		{"customer-sites/sites/conflicted", 0o160000, shaC, 3},
	}

	for _, ver := range []uint32{2, 3, 4} {
		data := buildSyntheticGitIndex(t, ver, entries)
		links, unmerged, ok := parseGitIndex(data, "customer-sites/")
		if !ok {
			t.Fatalf("v%d: parseGitIndex returned ok=false", ver)
		}
		if links["resources/reai-site"] != shaA {
			t.Errorf("v%d: wrong sha for reai-site: %q", ver, links["resources/reai-site"])
		}
		if links["sites/alpha"] != shaB {
			t.Errorf("v%d: wrong sha for sites/alpha: %q", ver, links["sites/alpha"])
		}
		if len(links) != 2 {
			t.Errorf("v%d: expected 2 stage-0 gitlinks, got %d (%v)", ver, len(links), links)
		}
		if len(unmerged) != 1 || unmerged[0] != "sites/conflicted" {
			t.Errorf("v%d: expected [sites/conflicted] unmerged, got %v", ver, unmerged)
		}
	}

	// Malformed inputs must fail cleanly without panicking.
	for _, bad := range [][]byte{nil, []byte("NOPE"), []byte("DIRC\x00\x00\x00\x05\x00\x00\x00\x00"), []byte("DIRC\x00\x00\x00\x02\x00\x00\x00\x01short")} {
		if _, _, ok := parseGitIndex(bad, "customer-sites/"); ok {
			t.Errorf("expected ok=false on malformed index %q", bad)
		}
	}
}

func TestLegacyLibrariesFalsePositiveGuards(t *testing.T) {
	if m, _ := findLegacyLibrary(`const text = "Take a moment to enjoy our cookies";`); m != "" {
		t.Fatalf("false positive on prose word 'moment': %q", m)
	}
	for _, bad := range []string{
		`<script src="/vendor/lazysizes.min.js" defer></script>`,
		`<script src="/assets/jQuery.min.js" defer></script>`,
		`import moment from "/vendor/moment.js";`,
	} {
		if m, _ := findLegacyLibrary(bad); m == "" {
			t.Errorf("expected findLegacyLibrary to catch %q", bad)
		}
	}
}

func TestNewCraftAndKebabFilenameRules(t *testing.T) {
	hub := &HubContext{
		Root:   "/tmp/hub",
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{{
			Name:        "craft-bad",
			Initialized: true,
			PublicAssets: []PublicAsset{
				{RelPath: "public/assets/Hero_Banner.avif", WebPath: "/assets/Hero_Banner.avif", Ext: ".avif", Size: 10 * 1024},
				{RelPath: "public/assets/good-image.1440.deadbeef.avif", WebPath: "/assets/good-image.1440.deadbeef.avif", Ext: ".avif", Size: 10 * 1024},
			},
			FrontendCSS: []SourceFile{{
				RelPath: "public/styles.css",
				Content: ".modal { z-index: 99999; }\n.ok { z-index: 50; }\n",
			}},
			FrontendHTML: []SourceFile{{
				RelPath: "public/index.html",
				Content: "<!doctype html>\n<html lang=\"nb\"><head><meta charset=\"utf-8\"><title>T</title><meta name=\"description\" content=\"D\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"></head>\n<body>\n<!-- Lorem ipsum TODO: ignore me in comment -->\n<h1>First</h1>\n<h1>Second</h1>\n<p>Lorem ipsum dolor sit amet</p>\n<img src=\"/assets/good-image.1440.deadbeef.avif\" alt=\"Ok\">\n</body></html>",
			}},
		}},
	}

	findings := Run(hub, Options{})
	seen := map[string]Finding{}
	for _, f := range findings {
		seen[f.Rule] = f
	}
	for _, want := range []string{
		"assets/kebab-case-filename",
		"css/no-magic-z-index",
		"html/no-multiple-h1",
		"html/no-placeholder-text",
		"html/img-dimensions",
	} {
		f, ok := seen[want]
		if !ok {
			t.Errorf("expected %q to trigger (got %+v)", want, findings)
			continue
		}
		if f.Severity != SeverityError {
			t.Errorf("expected %q to be SeverityError, got %q", want, f.Severity)
		}
	}
	if seen["html/no-placeholder-text"].Line != 7 {
		t.Errorf("expected html/no-placeholder-text on line 7 (ignoring line 4 comment), got %d", seen["html/no-placeholder-text"].Line)
	}
}

func TestEmailPngExemptionAndDeepModernRules(t *testing.T) {
	// Email assets (like lopeklar's email-logo.png) must be exempt from assets/prefer-avif.
	if !isSocialOrFavicon("public/assets/img/email-logo.png") || !isSocialOrFavicon("public/emails/header.png") {
		t.Fatal("expected email PNG assets to be exempt from assets/prefer-avif")
	}

	dir := t.TempDir()
	sdkDir := filepath.Join(dir, "reai", "sdk")
	if err := os.MkdirAll(sdkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sdkDir, "manifest.json"), []byte(`{"version":"2.0.0","files":{"reai/sdk/version.mjs":"`+strings.Repeat("0", 64)+`"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sdkDir, "version.mjs"), []byte(`export const SDK_VERSION = "tampered";`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	hub := &HubContext{
		Root:   "/tmp/hub",
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{{
			Name:        "deep-bad",
			AbsPath:     dir,
			Initialized: true,
			PublicAssets: []PublicAsset{
				{RelPath: "public/assets/img/email-logo.png", WebPath: "/assets/img/email-logo.png", Ext: ".png", Size: 12 * 1024},
			},
			WorkerSources: []SourceFile{{
				RelPath: "src/worker.js",
				Content: `const csp = "script-src 'self' 'unsafe-eval'";` + "\nconst x = new XMLHttpRequest();\ndocument.domain = 'example.com';\n",
			}},
			FrontendHTML: []SourceFile{{
				RelPath: "public/index.html",
				Content: `<!doctype html><html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"><meta property="og:image" content="/assets/og.png"><link rel="canonical" href="http://shop.no/"></head><body><h1>Hi</h1></body></html>`,
			}},
		}},
	}

	findings := Run(hub, Options{})
	seen := map[string]Severity{}
	for _, f := range findings {
		seen[f.Rule] = f.Severity
	}
	if _, warned := seen["assets/prefer-avif"]; warned {
		t.Fatalf("expected email-logo.png to be exempt from assets/prefer-avif, got %v", seen)
	}
	for _, want := range []string{
		"sdk/manifest-integrity",
		"worker/no-unsafe-eval-csp",
		"js/no-legacy-xhr",
		"js/no-document-domain",
		"html/og-image-absolute",
		"html/canonical-https",
	} {
		if seen[want] != SeverityError {
			t.Errorf("expected %q as SeverityError, got %q (all=%v)", want, seen[want], seen)
		}
	}
}

// Fuzz tests ensure arbitrary or adversarial input can never panic or hang.

func FuzzScanHTML(f *testing.F) {
	f.Add(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>T</title></head><body><button>X</button></body></html>`)
	f.Add(`<!-- unclosed comment <img`)
	f.Add(`<script>var x = "<button>";`)
	f.Add(`<a href='#' target=_blank><button onclick="alert(1)">x</button></a>`)
	f.Fuzz(func(t *testing.T, input string) {
		repo := &RepoContext{
			Name:         "fuzz",
			Initialized:  true,
			FrontendHTML: []SourceFile{{RelPath: "public/index.html", Content: input}},
			PublicFiles:  map[string]map[string]bool{"public": {"/index.html": true}},
		}
		_ = runHTMLBatch(repo, "")
	})
}

func FuzzScanCSS(f *testing.F) {
	f.Add(`@import "x"; .a { -webkit-transition: all; color: #12345; behavior: url(a.htc); }`)
	f.Add(`/* unclosed comment`)
	f.Add(`@keyframes k { 0% { opacity: 0 !important; } }`)
	f.Fuzz(func(t *testing.T, input string) {
		repo := &RepoContext{
			Name:        "fuzz",
			Initialized: true,
			FrontendCSS: []SourceFile{{RelPath: "public/styles.css", Content: input}},
			PublicFiles: map[string]map[string]bool{"public": {"/styles.css": true}},
		}
		_ = runCSSBatch(repo, "")
	})
}

func FuzzScanJS(f *testing.F) {
	f.Add("var x = 1; eval('1'); setTimeout(`a`, 1); const r = /[\"'/]/g; // @ts-ignore\n")
	f.Add("const t = `a ${ { b: `c ${eval(1)}` } }`;")
	f.Add("/* unclosed block comment")
	f.Fuzz(func(t *testing.T, input string) {
		repo := &RepoContext{
			Name:        "fuzz",
			Initialized: true,
			FrontendJS:  []SourceFile{{RelPath: "public/app.js", Content: input}},
		}
		_ = runJSBatch(repo, "")
	})
}

func FuzzParseGitIndex(f *testing.F) {
	f.Add([]byte("DIRC\x00\x00\x00\x02\x00\x00\x00\x00"))
	f.Add([]byte("DIRC\x00\x00\x00\x04\x00\x00\x00\x01"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _, _ = parseGitIndex(data, "customer-sites/")
	})
}

func TestV20NamespaceAndNewRules(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "packages", "reai-site-sdk"), 0o755); err != nil {
		t.Fatal(err)
	}
	hub := &HubContext{
		Root:   "/tmp/hub",
		Policy: DefaultPolicy(),
		Repos: []*RepoContext{{
			Name:        "v2-test",
			AbsPath:     dir,
			Initialized: true,
			FrontendHTML: []SourceFile{{
				RelPath: "public/index.html",
				Content: `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body><h1>H</h1><img src="/a.avif" alt="hero" width="800" height="600" loading="lazy" fetchpriority="high"></body></html>`,
			}},
			PublicFiles: map[string]map[string]bool{"public": {"/a.avif": true}},
			FrontendJS: []SourceFile{{
				RelPath: "public/app.js",
				Content: "const copy = JSON.parse(JSON.stringify(obj));\nconst has = Object.prototype.hasOwnProperty.call(obj, 'a');\nconst u = 'https://api.example.com/v1?api_key=abc';\n",
			}},
		}},
	}
	findings := Run(hub, Options{})
	seen := map[string]Finding{}
	for _, f := range findings {
		if f.Hint == "" {
			t.Errorf("finding %s missing Hint: %+v", f.Rule, f)
		}
		seen[f.Rule] = f
	}
	for _, rule := range []string{
		"structure/no-legacy-packages-dir",
		"html/no-lazy-lcp",
		"js/no-json-deep-clone",
		"js/no-hasownproperty-call",
		"worker/no-secret-in-query",
	} {
		f, ok := seen[rule]
		if !ok {
			t.Errorf("expected rule %s to fire, got findings: %+v", rule, seen)
			continue
		}
		if f.Severity != SeverityError {
			t.Errorf("expected %s to be SeverityError, got %s", rule, f.Severity)
		}
	}
}

func TestV216EvergreenRules(t *testing.T) {
	tmp := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		p := filepath.Join(tmp, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("AGENTS.md", "# Test site\n")
	mustWrite("wrangler.jsonc", `{
  "name": "test-site",
  "main": "src/worker.js",
  "compatibility_date": "2026-12-16",
  "routes": [{ "pattern": "example.no", "custom_domain": true }, { "pattern": "www.example.no", "custom_domain": true }],
  "assets": { "directory": "./public", "binding": "ASSETS" },
  "observability": { "enabled": true }
}`)
	mustWrite("src/worker.js", "export default { fetch() { return new Response('ok'); } };\n")
	mustWrite("public/_redirects", "/old-about /about 301\n/old-about /team 301\n/broken bad-dest 301\n")
	mustWrite("public/_headers", "/*\n  X-Robots-Tag: noindex, nofollow\n  Content-Security-Policy: script-src 'unsafe-eval'\n  Access-Control-Allow-Origin: *\n  Access-Control-Allow-Credentials: true\n")
	mustWrite("public/about.html", "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>About</title><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"><meta name=\"description\" content=\"About\"></head><body><h1>About</h1></body></html>\n")
	mustWrite("public/index.html", `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Home</title>
  <meta name="description" content="Home">
  <link rel="canonical" href="https://example.no/">
  <link rel="canonical" href="https://example.no/home">
</head>
<body>
  <h1 id="title">Home</h1>
  <a href="/old-about">Old About</a>
  <button type="button" popovertarget="missing-pop" aria-labelledby="title missing-label">Open</button>
</body>
</html>`)

	hub, err := DiscoverSingleRepo(tmp, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	findings := Run(hub, Options{})
	hasRule := func(rule, substr string) bool {
		for _, f := range findings {
			if f.Rule == rule && strings.Contains(f.Message, substr) {
				return true
			}
		}
		return false
	}

	if !hasRule("html/no-link-to-redirect", "/old-about") {
		t.Errorf("expected html/no-link-to-redirect for /old-about, got: %+v", findings)
	}
	if !hasRule("html/no-duplicate-canonical", "duplicate") {
		t.Errorf("expected html/no-duplicate-canonical, got: %+v", findings)
	}
	if !hasRule("html/idref-exists", "missing-pop") || !hasRule("html/idref-exists", "missing-label") {
		t.Errorf("expected html/idref-exists for missing-pop & missing-label, got: %+v", findings)
	}
	if !hasRule("assets/valid-redirects", "duplicate redirect source") {
		t.Errorf("expected assets/valid-redirects duplicate source error, got: %+v", findings)
	}
	if !hasRule("assets/valid-redirects", "redirect destination") {
		t.Errorf("expected assets/valid-redirects invalid destination error, got: %+v", findings)
	}
	if !hasRule("assets/headers-no-noindex-on-live-domain", "X-Robots-Tag noindex") {
		t.Errorf("expected assets/headers-no-noindex-on-live-domain, got: %+v", findings)
	}
	if !hasRule("assets/headers-security", "'unsafe-eval'") || !hasRule("assets/headers-security", "Access-Control-Allow-Origin: *") {
		t.Errorf("expected assets/headers-security for unsafe-eval & wildcard CORS, got: %+v", findings)
	}
}

// Each case failed before its fix: want is part of the expected message, or empty when the code is valid.
func TestScannerAndRuleCorrectness(t *testing.T) {
	cases := []struct {
		name, rule, want string
		files            map[string]string
	}{
		{`escaped quotes in a Tailwind class do not open a string`, `css/`, ``, map[string]string{
			`public/a.css`: `@media (min-width:40rem){.sm\:before\:content-\[\'\'\]:before{content:'';color:red}}
`,
		}},
		{`single escaped quote in a selector`, `css/`, ``, map[string]string{
			`public/a.css`: `@media print{.it\'s{content:''}}
`,
		}},
		{`@property registers a custom property`, `css/`, ``, map[string]string{
			`public/a.css`: `@property --angle{syntax:'<angle>';inherits:false;initial-value:0deg}
.a{rotate:var(--angle)}
`,
		}},
		{`nested selector with a hex-like id`, `css/`, ``, map[string]string{
			`public/a.css`: `@media print{
 a:hover #faded{color:red}
}
`,
		}},
		{`protocol-relative CDN url()`, `css/`, `fonts.gstatic.com`, map[string]string{
			`public/a.css`: `@font-face{font-family:x;font-display:swap;src:url(//fonts.gstatic.com/x.woff2)}
`,
		}},
		{`regex with a quote at the start of a template interpolation`, `js/`, ``, map[string]string{
			`public/a.js`: "const a = `<p>${/\"/.test(x) ? 1 : 2}\n confirm (alert(1))</p>`;\n",
		}},
		{`code after an interpolated regex is scanned`, `js/`, `eval(`, map[string]string{
			`public/a.js`: "const a = `${/\"/.test(x) ? 1 : 2}`; eval('1');\n",
		}},
		{`private #confirm() method`, `js/`, ``, map[string]string{
			`public/a.js`: `class A{ #confirm(m){ return m } go(){ return this.#confirm('x') } }
`,
		}},
		{`division after a property named like a keyword`, `js/`, `eval(`, map[string]string{
			`public/a.js`: "const h = `${size.in / 2}px`; eval('1');\n",
		}},
		{`division after i++`, `js/`, `eval(`, map[string]string{
			`public/a.js`: "const h = `${i++ / 2}px`; eval('1');\n",
		}},
		{`division after a returned string`, `js/`, `eval(`, map[string]string{
			`public/a.js`: `const f = () => { return '9' / 2; }; eval('1');
`,
		}},
		{`multi-line confirm() method definition`, `js/`, ``, map[string]string{
			`public/a.js`: `const ui = {
  confirm(
    message,
    options,
  ) {
    return show(message, options);
  },
};
`,
		}},
		{`template text after a division is not code`, `js/`, ``, map[string]string{
			`public/a.js`: "const h = `${size.in / 2}px\n alert(1)`;\n",
		}},
		{`javascript: scheme check`, `js/`, ``, map[string]string{
			`public/a.js`: `export const safe = (u) => !u.startsWith('javascript:');
`,
		}},
		{`javascript: URL built from code`, `js/`, `javascript:`, map[string]string{
			`public/a.js`: `a.href = 'javascript:' + code;
`,
		}},
		{`imported confirm() dialog`, `js/`, ``, map[string]string{
			`public/a.js`: `import { confirm } from './b.js';
if (await confirm('x')) go();
`,
			`public/b.js`: `export const confirm = async () => true;
`,
		}},
		{`multi-line global confirm() call`, `js/`, `confirm(`, map[string]string{
			`public/a.js`: `if (confirm(
  'Slett (permanent?',
)) {
  go();
}
`,
		}},
		{`JavaScript: in prose`, `js/`, ``, map[string]string{
			`public/a.js`: `const t = 'Lær JavaScript: en innføring';
`,
		}},
		{`extensionless import with a dotted name`, `js/`, ``, map[string]string{
			`src/worker.js`: `import c from './site.config';
export default c;
`,
			`src/site.config.js`: `export default {};
`,
		}},
		{`textarea contents are text`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<textarea aria-label="Embed"><a href="#"><img src="/x.avif"></a></textarea>
</body></html>
`,
		}},
		{`percent-encoded anchor`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<a href="#sp%C3%B8rsm%C3%A5l">x</a><h2 id="spørsmål">S</h2>
</body></html>
`,
		}},
		{`text fragment link`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<a href="#:~:text=x">x</a>
</body></html>
`,
		}},
		{`ids repeated across templates`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<template id="a"><p id="n">1</p></template><template id="b"><p id="n">2</p></template>
</body></html>
`,
		}},
		{`script data blocks do not execute`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<script type="text/x-template" id="t"><p>x</p></script><script type="text/plain">x</script>
</body></html>
`,
		}},
		{`obsolete script language`, `html/`, `language="javascript"`, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<script language="javascript" src="/a.js"></script>
</body></html>
`,
			`public/a.js`: `x;
`,
		}},
		{`omitted </head>`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html><html lang=nb><head><meta charset=utf-8><title>T</title><meta name=description content=D><meta name=viewport content=width=device-width><body><p>x</p><script src=/a.js></script>`,
			`public/a.js`: `x;
`,
		}},
		{`SVG title is not the page title`, `html/`, `missing a non-empty <title>`, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<svg><title>Icon</title></svg>
</body></html>
`,
		}},
		{`/cdn-cgi/ image transformation`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<img src="/cdn-cgi/image/width=400,format=auto/a.avif" alt="" width="1" height="1">
</body></html>
`,
			`public/a.avif`: `x`,
		}},
		{`percent-encoded asset paths`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<img src="/bl%C3%A5.avif" srcset="/bl%C3%A5.avif 2x" alt="" width="1" height="1">
</body></html>
`,
			`public/blå.avif`: `x`,
		}},
		{`unquoted alt`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<a href=/><img src=/a.avif alt=Logo width=1 height=1></a>
</body></html>
`,
			`public/a.avif`: `x`,
		}},
		{`</aside> does not close a link`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<a href="/"><aside><img src="/a.avif" alt="" width="1" height="1"></aside>Les mer</a>
</body></html>
`,
			`public/a.avif`: `x`,
		}},
		{`plain link to a CDN host`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<a href="https://unpkg.com/">unpkg</a>
</body></html>
`,
		}},
		{`missing srcset candidate`, `html/`, `"/b.avif"`, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<img src="/a.avif" srcset="/a.avif 1x, /b.avif 2x" alt="" width="1" height="1">
</body></html>
`,
			`public/a.avif`: `x`,
		}},
		{`link covered by a placeholder redirect`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<a href="/blogg/hei">x</a>
</body></html>
`,
			`public/_redirects`: `/blogg/:slug https://blogg.example.no/:slug 301
`,
		}},
		{`trailing-slash redirect to the linked page`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<a href="/kontakt">x</a>
</body></html>
`,
			`public/kontakt.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<p>x</p>
</body></html>
`,
			`public/_redirects`: `/kontakt/ /kontakt 301
`,
		}},
		{`percent-encoded page link`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<a href="/sm%C3%B8r">x</a>
</body></html>
`,
			`public/smør.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<p>x</p>
</body></html>
`,
		}},
		{`file under public/build`, `html/`, ``, map[string]string{
			`public/index.html`: `<!doctype html>
<html lang="nb"><head><meta charset="utf-8"><title>T</title><meta name="description" content="D"><meta name="viewport" content="width=device-width, initial-scale=1"></head><body>
<script type="module" src="/build/a.js"></script>
</body></html>
`,
			`public/build/a.js`: `x;
`,
		}},
		{`trailing redirect comment`, `assets/`, ``, map[string]string{
			`public/_redirects`: `/a /b 301 # flyttet i 2025
`,
		}},
		{`static redirects after a dynamic one count as dynamic`, `assets/`, `121 dynamic redirect rules`, map[string]string{
			`public/_redirects`: "/s/* /b/:splat 301\n" + strings.Repeat("/a /b 301\n", 120),
		}},
		{`1,500-character _headers line`, `wrangler/`, ``, map[string]string{
			`public/_headers`: "/*\n  Content-Security-Policy: " + strings.Repeat("x", 1500) + "\n",
		}},
		{`JSON values in vars`, `wrangler/`, ``, map[string]string{
			`wrangler.jsonc`: `{"name": "x", "main": "src/worker.js", "compatibility_date": "2026-12-16", "observability": {"enabled": true}, "$schema": "https://x", "vars": {"LIMITS": {"max": 3}, "DEBUG": false}}`,
			`src/worker.js`: `export default {};
`,
		}},
		{`Node.js compatibility on by default`, `worker/node`, ``, map[string]string{
			`wrangler.jsonc`: `{"name": "x", "main": "src/worker.js", "compatibility_date": "2026-12-16", "observability": {"enabled": true}}`,
			`src/worker.js`: `import { createHash } from 'node:crypto';
export default {};
`,
		}},
		{`scheduled shorthand export`, `wrangler/valid-cron`, ``, map[string]string{
			`wrangler.jsonc`: `{"name": "x", "main": "src/worker.js", "compatibility_date": "2026-12-16", "observability": {"enabled": true}, "triggers": {"crons": ["0 6 * * *"]}}`,
			`src/worker.js`: `const scheduled = async (c, env) => {};
export default { fetch, scheduled };
`,
		}},
		{`inline push branches`, `ci/manual`, ``, map[string]string{
			`.github/workflows/d.yml`: `on:
  push: { branches: [main] }
  workflow_dispatch:
jobs:
  a:
    runs-on: ubuntu-latest
    steps:
      - run: echo
`,
		}},
		{`block-list triggers`, `ci/manual`, `"push"`, map[string]string{
			`.github/workflows/d.yml`: `on:
  - push
  - workflow_dispatch
jobs:
  a:
    runs-on: ubuntu-latest
    steps:
      - run: echo
`,
		}},
		{`trigger with a trailing comment`, `ci/manual`, `"push"`, map[string]string{
			`.github/workflows/d.yml`: `on: push # deploy
jobs:
  a:
    runs-on: ubuntu-latest
    steps:
      - run: echo
`,
		}},
		{`single-quoted 'on' key`, `ci/manual`, `"pull_request"`, map[string]string{
			`.github/workflows/d.yml`: `'on':
  pull_request:
jobs:
  a:
    runs-on: ubuntu-latest
    steps:
      - run: echo
`,
		}},
		{`wrangler version followed by shell syntax`, `pkg/global-wr`, `pins wrangler@4.176.0`, map[string]string{
			`.github/workflows/d.yml`: `on: workflow_dispatch
jobs:
  a:
    runs-on: ubuntu-latest
    steps:
      - run: echo
      - run: npx wrangler@4.176.0; echo $(npx wrangler@4.176.0)
`,
		}},
		{`.catch() on the next line`, `worker/no-unh`, ``, map[string]string{
			`src/worker.js`: `export async function f(request){
  return request.json()
    .catch(() => null);
}
`,
		}},
		{`request.json() in comments`, `worker/no-unh`, ``, map[string]string{
			`src/worker.js`: `/**
 * Like request.json() but bounded.
 */
// request.json() throws on bad input
export const a = 1;
`,
		}},
		{`signal after a long fetch body`, `worker/ext`, ``, map[string]string{
			`src/worker.js`: `export const f = () => fetch('https://api.example.no/v1', {
  method: 'POST',
  body: JSON.stringify({ a: '` + strings.Repeat("x", 330) + `' }),
  signal: AbortSignal.timeout(8000),
});
`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for rel, content := range tc.files {
				p := filepath.Join(dir, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			hub, err := DiscoverSingleRepo(dir, DefaultPolicy())
			if err != nil {
				t.Fatal(err)
			}
			findings := Run(hub, Options{RulePrefix: tc.rule})
			if tc.want == "" {
				if len(findings) != 0 {
					t.Fatalf("unexpected findings: %+v", findings)
				}
				return
			}
			for _, f := range findings {
				if strings.Contains(f.Message, tc.want) {
					return
				}
			}
			t.Fatalf("expected a finding containing %q, got %+v", tc.want, findings)
		})
	}
}
