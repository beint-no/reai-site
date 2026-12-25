package lint

import "testing"

func TestCSSJSCacheOK(t *testing.T) {
	for _, c := range []struct {
		file, cc string
		want     bool
	}{
		{"/styles.css", "public, max-age=0, must-revalidate", true},
		{"/styles.css", "no-store", true},
		{"/styles.css", "public, max-age=0, stale-while-revalidate=60", false},
		{"/styles.css", "public, max-age=3600, stale-while-revalidate=86400", false},
		{"/app.mjs", "public, max-age=31536000, immutable", false},
		{"/app.4f2a9c1e.js", "public, max-age=31536000, immutable", true},
		{"/assets/catalog-context.js", "public, max-age=86400", false},
		{"/images/a.avif", "public, max-age=86400", true},
	} {
		if got := cssJSCacheOK(c.file, c.cc); got != c.want {
			t.Errorf("cssJSCacheOK(%q, %q) = %v", c.file, c.cc, got)
		}
	}
	for _, c := range []struct {
		pattern, file string
		want          bool
	}{
		{"/assets/*", "/assets/store.js", true},
		{"/*", "/styles.css", true},
		{"/styles.css", "/styles.css", true},
		{"/images/*", "/styles.css", false},
	} {
		if got := headerPatternMatches(c.pattern, c.file); got != c.want {
			t.Errorf("headerPatternMatches(%q, %q) = %v", c.pattern, c.file, got)
		}
	}
}

func TestVersionQuery(t *testing.T) {
	for s, want := range map[string]bool{
		`<link href="/styles.css?v=12">`:    true,
		"import './store.js?v=${VERSION}'":  true,
		`<script src="/store.js"></script>`: false,
		`<img src="/hero.avif?v=2">`:        false,
		`https://x.no/player.js?video=1`:    false,
	} {
		if got := versionQueryRe.MatchString(s); got != want {
			t.Errorf("versionQueryRe on %q = %v", s, got)
		}
	}
}
