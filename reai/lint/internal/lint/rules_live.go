package lint

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// fleetAccountID is the Cloudflare account behind *.respiro.workers.dev. Sites in a customer's own account have no address there.
const fleetAccountID = "d7c5a90b75a693cc738d69f92808f451"

type liveTarget struct {
	Repo       string
	ApexDomain string
	HasWWW     bool
	WorkersDev string
}

var (
	liveAssetAttrRe   = regexp.MustCompile(`(?i)\b(?:src|href)\s*=\s*["']([^"'#]+)["']`)
	liveAssetSrcsetRe = regexp.MustCompile(`(?i)\bsrcset\s*=\s*["']([^"']+)["']`)
)

func liveRules() []Rule {
	return []Rule{
		{
			ID:          "live/http-checks",
			Severity:    SeverityError,
			Description: "Verify live apex HTTPS (200 + HSTS + nosniff + homepage static assets), www->apex 301/308 redirect, and *.workers.dev 200 + X-Robots-Tag + robots.txt Disallow",
			LiveOnly:    true,
			RunHub: func(hub *HubContext) []Finding {
				return eachLiveTarget(hub, func(client *http.Client, t liveTarget, apexes map[string]bool, add func(Finding)) {
					if t.ApexDomain != "" {
						checkApex(client, t, apexes, add)
					}
					if t.HasWWW && t.ApexDomain != "" {
						checkWWW(client, t, apexes, add)
					}
					if t.WorkersDev != "" {
						checkWorkersDev(client, t, t.ApexDomain == "", add)
					}
				})
			},
		},
		{
			ID:          "live/html",
			Severity:    SeverityError,
			Description: "Apply the html/* rules to a sample of pages from each live domain, because most sites build their HTML in the Worker where a source scan cannot see it. Also warns about missing sitemaps, product data, share images and repeated descriptions",
			LiveOnly:    true,
			RunHub: func(hub *HubContext) []Finding {
				return eachLiveTarget(hub, func(client *http.Client, t liveTarget, _ map[string]bool, add func(Finding)) {
					if t.ApexDomain != "" {
						lintLivePages(client, "https://"+t.ApexDomain+"/", t.Repo, add)
					}
				})
			},
		},
	}
}

// eachLiveTarget runs check for every live address at the same time and collects the findings.
func eachLiveTarget(hub *HubContext, check func(client *http.Client, t liveTarget, apexes map[string]bool, add func(Finding))) []Finding {
	targets := collectLiveTargets(hub)
	apexes := map[string]bool{}
	for _, t := range targets {
		apexes[t.ApexDomain] = true
	}
	client := &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		findings []Finding
	)
	add := func(f Finding) {
		mu.Lock()
		findings = append(findings, f)
		mu.Unlock()
	}
	for _, t := range targets {
		wg.Go(func() { check(client, t, apexes, add) })
	}
	wg.Wait()
	return findings
}

func collectLiveTargets(hub *HubContext) []liveTarget {
	var targets []liveTarget
	seen := map[string]bool{}
	for _, repo := range hub.Repos {
		for _, w := range activeMainWranglers(repo) {
			if w.ParseErr != nil || w.IsTemplate {
				continue
			}
			domains := map[string]bool{}
			for _, route := range w.Routes {
				if route.CustomDomain && route.Pattern != "" {
					domains[route.Pattern] = true
				}
			}
			var apexDomains []string
			for _, route := range w.Routes {
				domain := route.Pattern
				if !route.CustomDomain || domain == "" {
					continue
				}
				if strings.HasPrefix(domain, "www.") && domains[strings.TrimPrefix(domain, "www.")] {
					continue
				}
				apexDomains = append(apexDomains, domain)
			}
			wdev := ""
			if w.Name != "" && (w.WorkersDev == nil || *w.WorkersDev) && (w.AccountID == "" || w.AccountID == fleetAccountID) {
				wdev = w.Name + ".respiro.workers.dev"
			}
			if len(apexDomains) > 0 {
				for idx, domain := range apexDomains {
					t := liveTarget{
						Repo:       repo.Name,
						ApexDomain: domain,
						HasWWW:     domains["www."+domain],
					}
					if idx == 0 {
						t.WorkersDev = wdev
					}
					key := t.Repo + "|" + t.ApexDomain + "|" + t.WorkersDev
					if !seen[key] {
						seen[key] = true
						targets = append(targets, t)
					}
				}
			} else if wdev != "" {
				key := repo.Name + "||" + wdev
				if !seen[key] {
					seen[key] = true
					targets = append(targets, liveTarget{
						Repo:       repo.Name,
						WorkersDev: wdev,
					})
				}
			}
		}
		// ReAI attaches the domains of managed sites, so their wrangler.jsonc does not list them.
		for _, domain := range hub.LiveDomains[repo.Name] {
			known := false
			for _, t := range targets {
				known = known || t.Repo == repo.Name && t.ApexDomain == domain
			}
			if !known {
				targets = append(targets, liveTarget{Repo: repo.Name, ApexDomain: domain, HasWWW: strings.Count(domain, ".") == 1})
			}
		}
	}
	return targets
}

// redirectsToKnownSite reports whether a response sends visitors on to another of our live domains,
// as an extra domain such as pplass.no does for p-plass.no.
func redirectsToKnownSite(resp *http.Response, apexes map[string]bool) bool {
	if resp.StatusCode != http.StatusMovedPermanently && resp.StatusCode != http.StatusPermanentRedirect {
		return false
	}
	loc, err := resp.Location()
	return err == nil && loc.Scheme == "https" && loc.Hostname() != resp.Request.URL.Hostname() && apexes[loc.Hostname()]
}

func isStaticAssetPath(p string) bool {
	low := strings.ToLower(p)
	for _, ext := range [...]string{".css", ".js", ".mjs", ".avif", ".webp", ".png", ".jpg", ".jpeg", ".svg", ".ico", ".woff2"} {
		if strings.HasSuffix(low, ext) {
			return true
		}
	}
	return false
}

// extractLocalAssetURLs extracts unique same-origin static asset URLs from HTML markup.
func extractLocalAssetURLs(baseURL, html string) []string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	addRef := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.HasPrefix(raw, "#") || strings.HasPrefix(raw, "data:") ||
			strings.HasPrefix(raw, "mailto:") || strings.HasPrefix(raw, "tel:") || strings.HasPrefix(raw, "javascript:") {
			return
		}
		ref, err := url.Parse(raw)
		if err != nil {
			return
		}
		resolved := base.ResolveReference(ref)
		if !strings.EqualFold(resolved.Host, base.Host) || !isStaticAssetPath(resolved.Path) {
			return
		}
		resolved.Fragment = ""
		s := resolved.String()
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for m := range liveAssetAttrRe.AllStringSubmatch(html) {
		if len(m) >= 2 {
			addRef(m[1])
		}
	}
	for m := range liveAssetSrcsetRe.AllStringSubmatch(html) {
		if len(m) < 2 {
			continue
		}
		for part := range strings.SplitSeq(m[1], ",") {
			fields := strings.Fields(part)
			if len(fields) > 0 {
				addRef(fields[0])
			}
		}
	}
	return out
}

func checkHomepageAssets(client *http.Client, baseURL, html string, t liveTarget, add func(Finding)) {
	assets := extractLocalAssetURLs(baseURL, html)
	if len(assets) == 0 {
		return
	}
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for _, assetURL := range assets {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			resp, err := client.Get(assetURL)
			if err != nil {
				add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: assetURL, Message: fmt.Sprintf("homepage asset request failed: %v", err), Hint: "verify the Worker is deployed and reachable on this hostname"})
				return
			}
			n, _ := io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK || n == 0 {
				add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: assetURL, Message: fmt.Sprintf("homepage asset returned HTTP %d (%d bytes)", resp.StatusCode, n), Hint: "verify the asset exists in public/ with exact matching case and redeploy the Worker"})
			}
			if cc := resp.Header.Get("Cache-Control"); !cssJSCacheOK(resp.Request.URL.Path, cc) {
				add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: assetURL, Message: fmt.Sprintf("browsers can keep this file after a deploy (Cache-Control: %s)", cc), Hint: "let CSS and JavaScript revalidate: see docs/cloudflare-deployment.md#caching"})
			}
		}()
	}
	wg.Wait()
}

func checkApex(client *http.Client, t liveTarget, apexes map[string]bool, add func(Finding)) {
	pageURL := "https://" + t.ApexDomain + "/"
	resp, err := client.Get(pageURL)
	if err != nil {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("request failed: %v", err), Hint: "check DNS, Cloudflare Worker routes, and TLS certificate for this domain"})
		return
	}
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || redirectsToKnownSite(resp, apexes) {
		return // behind a password on purpose, or an extra domain for another of our sites
	}
	if resp.StatusCode != http.StatusOK {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("expected HTTP 200, got %d", resp.StatusCode), Hint: "inspect Cloudflare Worker logs and ensure `/` returns HTTP 200"})
		return
	}
	if platform := otherPlatform(string(bodyBytes)); platform != "" {
		add(Finding{Rule: "live/http-checks", Severity: SeverityWarn, Repo: t.Repo, File: pageURL, Message: "the domain still shows the old " + platform + " site, not this repository's Worker", Hint: "finish the domain switch, or clear the active domain in ReAI until then"})
		return
	}
	hsts := resp.Header.Get("Strict-Transport-Security")
	if !containsFoldASCII(hsts, "max-age=") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: "missing Strict-Transport-Security header", Hint: "wrap Worker responses with `finalizeResponse(response, request)` from `@reai/site-sdk` and redeploy"})
	}
	if !strings.EqualFold(resp.Header.Get("X-Content-Type-Options"), "nosniff") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: "missing X-Content-Type-Options: nosniff header", Hint: "wrap Worker responses with `finalizeResponse(response, request)` from `@reai/site-sdk` and redeploy"})
	}
	checkHomepageAssets(client, pageURL, string(bodyBytes), t, add)
}

func checkWWW(client *http.Client, t liveTarget, apexes map[string]bool, add func(Finding)) {
	wwwURL := "https://www." + t.ApexDomain + "/"
	resp, err := client.Get(wwwURL)
	if err != nil {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: wwwURL, Message: fmt.Sprintf("www request failed: %v", err), Hint: "verify DNS and Cloudflare Worker route for www.<domain>"})
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	if redirectsToKnownSite(resp, apexes) {
		return
	}
	if resp.StatusCode != http.StatusMovedPermanently && resp.StatusCode != http.StatusPermanentRedirect {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: wwwURL, Message: fmt.Sprintf("expected 301/308 www redirect, got %d", resp.StatusCode), Hint: "call `handleCanonicalRedirect(request, { canonicalHost })` from `@reai/site-sdk` to redirect www -> apex with 301/308"})
		return
	}
	loc := resp.Header.Get("Location")
	expectedPrefix := "https://" + t.ApexDomain
	if !strings.HasPrefix(loc, expectedPrefix) {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: wwwURL, Message: fmt.Sprintf("www redirect location %q does not target %s", loc, expectedPrefix), Hint: fmt.Sprintf("update canonical redirect target to %s", expectedPrefix)})
	}
}

func checkWorkersDev(client *http.Client, t liveTarget, checkAssets bool, add func(Finding)) {
	pageURL := "https://" + t.WorkersDev + "/"
	resp, err := client.Get(pageURL)
	if err != nil {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("workers.dev request failed: %v", err), Hint: "verify the Worker is deployed with `workers_dev: true`"})
		return
	}
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return // behind a password on purpose
	}
	if resp.StatusCode != http.StatusOK {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("workers.dev expected HTTP 200, got %d", resp.StatusCode), Hint: "inspect Cloudflare Worker logs and ensure the preview Worker serves HTTP 200"})
	}
	xrt := resp.Header.Get("X-Robots-Tag")
	if !containsFoldASCII(xrt, "noindex") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("workers.dev response missing X-Robots-Tag noindex (got %q)", xrt), Hint: "use `finalizeResponse(response, request)` from `@reai/site-sdk` so *.workers.dev sets `X-Robots-Tag: noindex, nofollow`"})
	}
	hsts := resp.Header.Get("Strict-Transport-Security")
	if !containsFoldASCII(hsts, "max-age=") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: "workers.dev response missing Strict-Transport-Security header", Hint: "use `finalizeResponse(response, request)` from `@reai/site-sdk` and redeploy"})
	}
	if !strings.EqualFold(resp.Header.Get("X-Content-Type-Options"), "nosniff") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: "workers.dev response missing X-Content-Type-Options: nosniff header", Hint: "use `finalizeResponse(response, request)` from `@reai/site-sdk` and redeploy"})
	}
	if checkAssets && resp.StatusCode == http.StatusOK {
		checkHomepageAssets(client, pageURL, string(bodyBytes), t, add)
	}

	robotsURL := "https://" + t.WorkersDev + "/robots.txt"
	rResp, err := client.Get(robotsURL)
	if err != nil {
		add(Finding{Rule: "live/http-checks", Severity: SeverityWarn, Repo: t.Repo, File: robotsURL, Message: fmt.Sprintf("robots.txt check failed: %v", err), Hint: "serve `/robots.txt` on *.workers.dev using `handleWorkersDevRobots(request)` from `@reai/site-sdk`"})
		return
	}
	rBodyBytes, _ := io.ReadAll(io.LimitReader(rResp.Body, 4096))
	rResp.Body.Close()
	bodyLower := strings.ToLower(string(rBodyBytes))
	if !strings.Contains(bodyLower, "disallow: /") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityWarn, Repo: t.Repo, File: robotsURL, Message: "workers.dev /robots.txt does not contain Disallow: /", Hint: "call `handleWorkersDevRobots(request)` from `@reai/site-sdk` at the top of `fetch()`"})
	}
}
