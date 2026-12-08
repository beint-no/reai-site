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
				targets := collectLiveTargets(hub)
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
					t := t
					wg.Add(1)
					go func() {
						defer wg.Done()
						if t.ApexDomain != "" {
							checkApex(client, t, add)
						}
						if t.HasWWW && t.ApexDomain != "" {
							checkWWW(client, t, add)
						}
						if t.WorkersDev != "" {
							checkWorkersDev(client, t, t.ApexDomain == "", add)
						}
					}()
				}
				wg.Wait()
				return findings
			},
		},
	}
}

func collectLiveTargets(hub *HubContext) []liveTarget {
	known := map[string]struct {
		domain string
		hasWWW bool
		wdev   string
	}{
		"reai-site":            {domain: "nettbutikk.reai.no", hasWWW: false, wdev: "reai-demo-store.respiro.workers.dev"},
		"bakst-og-glede":                {domain: "bakstogglede.no", hasWWW: true, wdev: "bakstogglede.respiro.workers.dev"},
		"budmates":                      {domain: "budmates.no", hasWWW: true, wdev: "budmates.respiro.workers.dev"},
		"squadrasport":                  {domain: "squadrasport.no", hasWWW: true, wdev: "squadrasport.respiro.workers.dev"},
		"glacier-norway":                {domain: "", hasWWW: false, wdev: "glacier-norway.grafix-norway.workers.dev"},
		"new-movements":                 {domain: "newmovements.com", hasWWW: true, wdev: ""},
		"coco-friends-littsnob":         {domain: "", hasWWW: false, wdev: "coco-friends-littsnob.respiro.workers.dev"},
		"dravia-as-dravia":              {domain: "", hasWWW: false, wdev: "dravia.respiro.workers.dev"},
		"rotation-as-rotation":          {domain: "", hasWWW: false, wdev: "rotation-as.respiro.workers.dev"},
		"oliven-as-oliven":              {domain: "", hasWWW: false, wdev: "oliven-as.respiro.workers.dev"},
		"sway-pilates-sway-pilates":     {domain: "", hasWWW: false, wdev: "sway-pilates.respiro.workers.dev"},
		"evensensolution-as-modchronos": {domain: "modchronos.com", hasWWW: true, wdev: "modchronos.respiro.workers.dev"},
		"kebabking":                     {domain: "kebabkingtrondheim.no", hasWWW: true, wdev: "kebabkingtrondheim.respiro.workers.dev"},
		"jag-takst":                     {domain: "jag-takst.no", hasWWW: false, wdev: "jag-takst.respiro.workers.dev"},
		"famme-as-sites":                {domain: "endorphin.no", hasWWW: true, wdev: "endorphin.respiro.workers.dev"},
		"maetti-no":                     {domain: "maetti.no", hasWWW: true, wdev: "maetti.respiro.workers.dev"},
		"mihigo":                        {domain: "mihigo-mat-og-smak.no", hasWWW: true, wdev: "mihigo.respiro.workers.dev"},
	}

	var targets []liveTarget
	for _, repo := range hub.Repos {
		if repo.Name == "reai-storefront-starter" {
			continue
		}
		if repo.Name == "sites-aleksander-saetre-holding-as" {
			targets = append(targets,
				liveTarget{Repo: repo.Name, ApexDomain: "p-plass.no", HasWWW: true, WorkersDev: "p-plass-no.respiro.workers.dev"},
				liveTarget{Repo: repo.Name, ApexDomain: "leiehytte.no", HasWWW: true, WorkersDev: "leiehytte-no.respiro.workers.dev"},
			)
			continue
		}
		if k, ok := known[repo.Name]; ok {
			targets = append(targets, liveTarget{
				Repo:       repo.Name,
				ApexDomain: k.domain,
				HasWWW:     k.hasWWW,
				WorkersDev: k.wdev,
			})
			continue
		}
		if repo.Kind == "apps" {
			for _, w := range activeMainWranglers(repo) {
				domains := map[string]bool{}
				for _, route := range w.Routes {
					if route.CustomDomain {
						domains[route.Pattern] = true
					}
				}
				for _, route := range w.Routes {
					domain := route.Pattern
					if !route.CustomDomain || (strings.HasPrefix(domain, "www.") && domains[strings.TrimPrefix(domain, "www.")]) {
						continue
					}
					targets = append(targets, liveTarget{
						Repo: repo.Name, ApexDomain: domain, HasWWW: domains["www."+domain],
					})
				}
			}
		}
		// Auto-discover any other Respiro preview Worker from wrangler.jsonc.
		for _, w := range repo.Wranglers {
			if w.ParseErr == nil && !w.IsLegacy && !w.IsAlias && !w.IsTemplate && w.Name != "" && (w.WorkersDev == nil || *w.WorkersDev) {
				targets = append(targets, liveTarget{
					Repo:       repo.Name,
					WorkersDev: w.Name + ".respiro.workers.dev",
				})
				break
			}
		}
	}
	return targets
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
	for _, m := range liveAssetAttrRe.FindAllStringSubmatch(html, -1) {
		if len(m) >= 2 {
			addRef(m[1])
		}
	}
	for _, m := range liveAssetSrcsetRe.FindAllStringSubmatch(html, -1) {
		if len(m) < 2 {
			continue
		}
		for _, part := range strings.Split(m[1], ",") {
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
		assetURL := assetURL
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
		}()
	}
	wg.Wait()
}

func checkApex(client *http.Client, t liveTarget, add func(Finding)) {
	pageURL := "https://" + t.ApexDomain + "/"
	resp, err := client.Get(pageURL)
	if err != nil {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("request failed: %v", err), Hint: "check DNS, Cloudflare Worker routes, and TLS certificate for this domain"})
		return
	}
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("expected HTTP 200, got %d", resp.StatusCode), Hint: "inspect Cloudflare Worker logs and ensure `/` returns HTTP 200"})
		return
	}
	hsts := resp.Header.Get("Strict-Transport-Security")
	if !strings.Contains(strings.ToLower(hsts), "max-age=") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: "missing Strict-Transport-Security header", Hint: "wrap Worker responses with `finalizeResponse(response, request)` from `@reai/site-sdk` and redeploy"})
	}
	if !strings.EqualFold(resp.Header.Get("X-Content-Type-Options"), "nosniff") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: "missing X-Content-Type-Options: nosniff header", Hint: "wrap Worker responses with `finalizeResponse(response, request)` from `@reai/site-sdk` and redeploy"})
	}
	checkHomepageAssets(client, pageURL, string(bodyBytes), t, add)
}

func checkWWW(client *http.Client, t liveTarget, add func(Finding)) {
	wwwURL := "https://www." + t.ApexDomain + "/"
	resp, err := client.Get(wwwURL)
	if err != nil {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: wwwURL, Message: fmt.Sprintf("www request failed: %v", err), Hint: "verify DNS and Cloudflare Worker route for www.<domain>"})
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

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

	if resp.StatusCode != http.StatusOK {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("workers.dev expected HTTP 200, got %d", resp.StatusCode), Hint: "inspect Cloudflare Worker logs and ensure the preview Worker serves HTTP 200"})
	}
	xrt := strings.ToLower(resp.Header.Get("X-Robots-Tag"))
	if !strings.Contains(xrt, "noindex") {
		add(Finding{Rule: "live/http-checks", Severity: SeverityError, Repo: t.Repo, File: pageURL, Message: fmt.Sprintf("workers.dev response missing X-Robots-Tag noindex (got %q)", resp.Header.Get("X-Robots-Tag")), Hint: "use `finalizeResponse(response, request)` from `@reai/site-sdk` so *.workers.dev sets `X-Robots-Tag: noindex, nofollow`"})
	}
	hsts := resp.Header.Get("Strict-Transport-Security")
	if !strings.Contains(strings.ToLower(hsts), "max-age=") {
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
