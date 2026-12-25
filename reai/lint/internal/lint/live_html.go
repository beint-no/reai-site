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
	sitemapLocRe  = regexp.MustCompile(`(?i)<loc>\s*([^<\s]+)\s*</loc>`)
	pageLinkRe    = regexp.MustCompile(`(?i)<a\b[^>]*?\shref\s*=\s*["']([^"'#?]+)`)
	noIndexRe     = regexp.MustCompile(`(?i)<meta\b[^>]*\bname=["']?robots["']?[^>]*\bnoindex`)
	descRe        = regexp.MustCompile(`(?i)<meta\b[^>]*\bname=["']description["'][^>]*\bcontent=(?:"([^"]*)"|'([^']*)')`)
	robotsMapRe   = regexp.MustCompile(`(?im)^\s*sitemap:\s*(\S+)`)
	productDataRe = regexp.MustCompile(`"@type"\s*:\s*"Product(?:Group)?"`)
	productURLRe  = regexp.MustCompile(`/products?/[^/]+/?$`)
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

type livePage struct {
	Address string
	HTML    string
	NoIndex bool
}

func fetchLive(client *http.Client, address string) (page livePage, ok bool) {
	resp, err := client.Get(address)
	if err != nil {
		return livePage{}, false
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	html := string(data)
	return livePage{
		Address: address,
		HTML:    html,
		NoIndex: containsFoldASCII(resp.Header.Get("X-Robots-Tag"), "noindex") || noIndexRe.MatchString(html),
	}, resp.StatusCode == http.StatusOK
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
	homePage, ok := fetchLive(client, home)
	if !ok || otherPlatform(homePage.HTML) != "" {
		return // live/http-checks reports both
	}
	candidates := sitemapPages(client, home)
	hasSitemap := len(candidates) > 0
	candidates = append(candidates, firstSubmatches(pageLinkRe, homePage.HTML)...)

	addresses := sampleLivePages(home, candidates, livePageSample)
	fetched := make([]livePage, len(addresses))
	fetched[0] = homePage
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, address := range addresses[1:] {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			if page, ok := fetchLive(client, address); ok && containsFoldASCII(page.HTML[:min(len(page.HTML), 1024)], "<html") {
				fetched[i+1] = page
			}
		})
	}
	wg.Wait()

	live := &RepoContext{Name: repo, Kind: "site", PublicFiles: map[string]map[string]bool{}}
	var pages []livePage
	for _, page := range fetched {
		if page.HTML != "" {
			pages = append(pages, page)
			live.FrontendHTML = append(live.FrontendHTML, SourceFile{RelPath: page.Address, Content: page.HTML})
		}
	}
	findings := append(runHTMLBatch(live, ""), slices.Concat(findDoubleEscapes(live), findObjectText(live))...)
	if !homePage.NoIndex { // a site that is not launched yet stays out of search on purpose
		findings = append(findings, searchFindings(repo, home, hasSitemap, pages)...)
	}
	for _, f := range summarizeLiveFindings(findings, len(pages)) {
		add(f)
	}
}

// sitemapPages lists the pages in the sitemap that robots.txt names, or in /sitemap.xml.
func sitemapPages(client *http.Client, home string) []string {
	robots, _ := fetchLive(client, strings.TrimSuffix(home, "/")+"/robots.txt")
	addresses := firstSubmatches(robotsMapRe, robots.HTML)
	if len(addresses) == 0 {
		addresses = []string{strings.TrimSuffix(home, "/") + "/sitemap.xml"}
	}
	var pages []string
	for range 2 { // a sitemap index points to sitemaps
		var nested []string
		for _, address := range addresses[:min(len(addresses), 5)] {
			if u, err := url.Parse(address); err != nil || !strings.HasPrefix(home, "https://"+u.Host+"/") {
				continue
			}
			sitemap, ok := fetchLive(client, address)
			if !ok {
				continue
			}
			if strings.Contains(sitemap.HTML, "<sitemapindex") {
				nested = append(nested, firstSubmatches(sitemapLocRe, sitemap.HTML)...)
			} else {
				pages = append(pages, firstSubmatches(sitemapLocRe, sitemap.HTML)...)
			}
		}
		addresses = nested
	}
	return pages
}

// searchFindings checks what search engines and link previews need and a source scan cannot see.
func searchFindings(repo, home string, hasSitemap bool, pages []livePage) []Finding {
	var out []Finding
	add := func(rule, address, message, hint string) {
		out = append(out, Finding{Rule: rule, Severity: SeverityWarn, Repo: repo, File: address, Message: message, Hint: hint})
	}
	if !hasSitemap && len(pages) > 1 {
		add("search/sitemap", home, "no sitemap with pages at /sitemap.xml or in robots.txt", "serve buildSitemapXml(...) from @reai/site-sdk and name it in robots.txt")
	}
	byDescription := map[string][]string{}
	for _, page := range pages {
		if page.NoIndex {
			continue
		}
		if !strings.Contains(page.HTML, "og:image") {
			add("search/share-image", page.Address, "no og:image, so shared links have no picture", "add og:title, og:description and a JPEG or PNG og:image")
		}
		if u, err := url.Parse(page.Address); err == nil && productURLRe.MatchString(u.Path) && !productDataRe.MatchString(page.HTML) {
			add("search/product-data", page.Address, "product page without Product data, so Google cannot show price and stock", "add buildProductJsonLd(...) from @reai/site-sdk")
		}
		if m := descRe.FindStringSubmatch(page.HTML); m != nil {
			description := m[1] + m[2]
			byDescription[description] = append(byDescription[description], page.Address)
		}
	}
	for description, addresses := range byDescription {
		if len(addresses) > 2 && description != "" {
			for _, address := range addresses {
				add("search/unique-description", address, "several pages share one meta description", "describe what is on each page")
			}
		}
	}
	return out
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
