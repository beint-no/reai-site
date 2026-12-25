package lint

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
)

const livePageSample = 12

var (
	sitemapLocRe = regexp.MustCompile(`(?i)<loc>\s*([^<\s]+)\s*</loc>`)
	pageLinkRe   = regexp.MustCompile(`(?i)<a\b[^>]*?\shref\s*=\s*["']([^"'#?]+)`)
	// Pages that act on a visit, or are private to one visitor.
	skipLivePathRe = regexp.MustCompile(`(?i)/(?:api|reai|cdn-cgi|cart|checkout|handlekurv|kasse|account|konto|logout|logg-ut)(?:/|$)|\.[a-z0-9]{2,5}$`)
)

// needsRepoFiles lists the html/* rules that compare markup with files on disk. The live-asset check covers them here.
var needsRepoFiles = map[string]bool{
	"html/local-asset-exists":   true,
	"html/internal-link-exists": true,
	"html/no-link-to-redirect":  true,
}

// otherPlatform names the platform behind a page that our Workers never produce.
func otherPlatform(html string) string {
	switch {
	case strings.Contains(html, "/wp-content/"):
		return "WordPress"
	case strings.Contains(html, "cdn.shopify.com/s/files"):
		return "Shopify"
	case strings.Contains(html, "/_next/static/"):
		return "Next.js"
	}
	return ""
}

// sampleLivePages picks the homepage and an even spread of the site's own pages.
func sampleLivePages(home string, candidates []string, limit int) []string {
	base, err := url.Parse(home)
	if err != nil {
		return nil
	}
	seen := map[string]bool{home: true}
	var pages []string
	for _, raw := range candidates {
		ref, err := url.Parse(strings.ReplaceAll(raw, "&amp;", "&"))
		if err != nil {
			continue
		}
		u := base.ResolveReference(ref)
		u.Fragment = ""
		if u.Scheme != "https" || u.Host != base.Host || skipLivePathRe.MatchString(u.Path) || seen[u.String()] {
			continue
		}
		seen[u.String()] = true
		pages = append(pages, u.String())
	}
	out := []string{home}
	if n := len(pages); n > limit-1 {
		for i := range limit - 1 {
			out = append(out, pages[i*n/(limit-1)])
		}
		return out
	}
	return append(out, pages...)
}

func fetchLive(client *http.Client, address string) (body string, ok bool) {
	resp, err := client.Get(address)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	return string(data), resp.StatusCode == http.StatusOK
}

func firstSubmatches(re *regexp.Regexp, s string) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

// lintLivePages runs the html/* rules on what a site really serves and reports each broken rule once per site.
func lintLivePages(client *http.Client, home, repo string, add func(Finding)) {
	homeHTML, ok := fetchLive(client, home)
	if !ok || otherPlatform(homeHTML) != "" {
		return // live/http-checks reports both
	}
	sitemap, _ := fetchLive(client, strings.TrimSuffix(home, "/")+"/sitemap.xml")
	candidates := firstSubmatches(sitemapLocRe, sitemap)
	if strings.Contains(sitemap, "<sitemapindex") {
		var nested []string
		for _, address := range candidates[:min(len(candidates), 5)] {
			if u, err := url.Parse(address); err == nil && strings.HasPrefix(home, "https://"+u.Host+"/") {
				body, _ := fetchLive(client, address)
				nested = append(nested, firstSubmatches(sitemapLocRe, body)...)
			}
		}
		candidates = nested
	}
	candidates = append(candidates, firstSubmatches(pageLinkRe, homeHTML)...)

	addresses := sampleLivePages(home, candidates, livePageSample)
	pages := make([]string, len(addresses))
	pages[0] = homeHTML
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, address := range addresses[1:] {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			if body, ok := fetchLive(client, address); ok && containsFoldASCII(body[:min(len(body), 1024)], "<html") {
				pages[i+1] = body
			}
		})
	}
	wg.Wait()

	live := &RepoContext{Name: repo, Kind: "site", PublicFiles: map[string]map[string]bool{}}
	for i, body := range pages {
		if body != "" {
			live.FrontendHTML = append(live.FrontendHTML, SourceFile{RelPath: addresses[i], Content: body})
		}
	}
	for _, f := range summarizeLiveFindings(append(runHTMLBatch(live, ""), findDoubleEscapes(live)...), len(live.FrontendHTML)) {
		add(f)
	}
}

func summarizeLiveFindings(findings []Finding, checked int) []Finding {
	first := map[string]Finding{}
	pages := map[string]map[string]bool{}
	var order []string
	for _, f := range findings {
		if needsRepoFiles[f.Rule] {
			continue
		}
		if pages[f.Rule] == nil {
			first[f.Rule] = f
			pages[f.Rule] = map[string]bool{}
			order = append(order, f.Rule)
		}
		pages[f.Rule][f.File] = true
	}
	slices.Sort(order)
	out := make([]Finding, 0, len(order))
	for _, rule := range order {
		f := first[rule]
		f.Message = fmt.Sprintf("%s: %s (%d of %d pages checked)", rule, f.Message, len(pages[rule]), checked)
		f.Rule = "live/html"
		out = append(out, f)
	}
	return out
}
