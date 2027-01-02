package lint

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var (
	emptyCatchRe         = regexp.MustCompile(`\bcatch\s*(\([^)]*\))?\s*\{\s*\}`)
	waitUntilRefreshRe   = regexp.MustCompile(`waitUntil\(\s*refreshStorefront\([^)]*\)\s*\)`)
	internalPricingRe    = regexp.MustCompile(`(?i)internal commercial context:|setup quote`)
	sharedCacheHostRe    = regexp.MustCompile(`reai-(?:starter|demo)-cache\.invalid`)
	directSiteAPIFetch   = regexp.MustCompile(`fetch\s*\([^)]*/site/v1/`)
	directPublicAPIFetch = regexp.MustCompile(`fetch\s*\([^)]*(?:app\.reai\.no/api/|["']/api/["']\s*\+)`)
	externalHTTPSFetchRe = regexp.MustCompile(`\bfetch\s*\(\s*["'` + "`" + `]https://`)
	leakedSecretTokenRe  = regexp.MustCompile(`(?:reai_site|site_live|site_preview)_[A-Za-z0-9_-]{16,}|-----BEGIN [A-Z ]*PRIVATE KEY-----`)
	browserSecretRefRe   = regexp.MustCompile(`\b(?:REAI_API_TOKEN|REAI_SITE_CREDENTIAL|REAI_SITE_TOKEN|ADMIN_TOKEN|REAI_WEBHOOK_SECRET|TURNSTILE_SECRET_KEY|APP_SESSION_SECRET|REAI_USER_API_TOKEN)\b|https://app\.reai\.no/api/`)
	rawSecretCompareRe   = regexp.MustCompile(`(?:env\??\.(?:[A-Z0-9_]*(?:TOKEN|SECRET|API_KEY|PASSWORD)[A-Z0-9_]*)|env\??\[["'][A-Z0-9_]*(?:TOKEN|SECRET|API_KEY|PASSWORD)[A-Z0-9_]*["']\])\s*[!=]==?\s*([^;\n),&|]+)|([^;\n(,&|]+)\s*[!=]==?\s*(?:env\??\.(?:[A-Z0-9_]*(?:TOKEN|SECRET|API_KEY|PASSWORD)[A-Z0-9_]*)|env\??\[["'][A-Z0-9_]*(?:TOKEN|SECRET|API_KEY|PASSWORD)[A-Z0-9_]*["']\])`)
	safeEmptyCompareRe   = regexp.MustCompile(`^\s*(?:""|''|` + "``" + `|null|undefined|false|true|0|"string"|'string'|"undefined"|'undefined')\s*$`)
	d1PrepareTemplateRe  = regexp.MustCompile(`\.(?:prepare|exec)\s*\(\s*` + "`" + `([^` + "`" + `]+)` + "`")
	d1QuotedInterpRe     = regexp.MustCompile(`['"][^'"]*\$\{[^}]+\}[^'"]*['"]`)
	d1UntrustedInterpRe  = regexp.MustCompile(`\$\{[^}]*(?:\b(?:request|req|url|searchParams|params|body|form|input|query)\b)[^}]*\}`)
	openRedirectCallRe   = regexp.MustCompile(`Response\.redirect\s*\(\s*(?:[a-zA-Z_$][\w$]*\.)?searchParams\.get\s*\(|["']Location["']\s*[,:]\s*(?:[a-zA-Z_$][\w$]*\.)?searchParams\.get\s*\(`)
	mathRandomSecLineRe  = regexp.MustCompile(`(?i)\b(?:token|secret|nonce|session|csrf|code|otp|key|password|salt|state|signature)\w*\b[^\n]*Math\.random\s*\(`)
	insecureCookieLineRe = regexp.MustCompile(`(?i)["'` + "`" + `][^"'` + "`" + `\n]*(?:session|auth|token|admin)[a-z0-9_-]*=[^"'` + "`" + `\n]*["'` + "`" + `]`)
	weakHashDigestRe     = regexp.MustCompile(`(?i)crypto\.subtle\.digest\s*\(\s*(?:["'](?:md5|sha-?1)["']|\{\s*name\s*:\s*["'](?:md5|sha-?1)["']\s*\})`)
	publicCacheControlRe = regexp.MustCompile(`(?i)["']cache-control["']\s*[,:]\s*["'][^"'\n]*\bpublic\b`)
	cachedPublicAPIRe    = regexp.MustCompile(`(?i)caches\.default\.put\s*\([^)]*(?:/api/|invoice|subscription|customer)`)
	errorStackLeakRe     = regexp.MustCompile(`\b(?:error|err)\.stack\b`)
	nodeOnlyFSImportRe   = regexp.MustCompile(`from\s+["'](?:node:)?(?:fs|child_process)["']`)
	nodeBuiltinImportRe  = regexp.MustCompile(`from\s+["']node:([a-zA-Z0-9_/-]+)["']`)
	cachedAvailabilityRe = regexp.MustCompile(`(?i)caches\.default\.put\s*\([^)]*availabilit`)
	secretInQueryRe      = regexp.MustCompile(`(?i)[?&](?:api_key|apikey|client_secret|reai_api_token|reai_site_credential)=`)
	requestJsonCallRe    = regexp.MustCompile(`\brequest\.json\s*\(`)
	dataUriIconLinkRe    = regexp.MustCompile(`(?i)<link\b[^>]*(?:\brel\s*=\s*["'][^"']*\bicon\b[^"']*["'][^>]*\bhref\s*=\s*["']data:|\bhref\s*=\s*["']data:[^"']*["'][^>]*\brel\s*=\s*["'][^"']*\bicon\b)`)
	cspImgSrcDirectiveRe = regexp.MustCompile(`(?i)\bimg-src\s+([^;"` + "`" + `\n]+)`)
	noReferrerPolicyRe   = regexp.MustCompile(`(?i)(?:["']referrer-policy["']\s*[,:]|\breferrerPolicy\s*:)\s*["']no-referrer["']`)
	turnstileVerifyRe    = regexp.MustCompile(`\b(?:verifyturnstiletoken|humancheckfailed)\s*\(|/turnstile/v0/siteverify\b`)
	originHeaderCheckRe  = regexp.MustCompile(`(?i)\.headers\.get\s*\(\s*["']origin["']\s*\)`)
	htmlPostFormRe       = regexp.MustCompile(`(?i)<form\b[^>]*\bmethod\s*=\s*["']?post\b`)
)

// callEnd returns the offset after the parenthesis closing the call that starts at start.
func callEnd(s string, start int) int {
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}

func activeMainWranglers(repo *RepoContext) []WranglerConfig {
	var out []WranglerConfig
	for _, w := range repo.Wranglers {
		if w.ParseErr == nil && !w.IsLegacy && !w.IsAlias && !w.IsTemplate && w.Main != "" {
			out = append(out, w)
		}
	}
	return out
}

func usesSdkSecurityHelper(lower string) bool {
	return strings.Contains(lower, "applysecurityheaders") ||
		strings.Contains(lower, "finalizeresponse") ||
		strings.Contains(lower, "createstaticsiteworker") ||
		strings.Contains(lower, "htmlresponse") ||
		strings.Contains(lower, "jsonresponse")
}

func workerRules() []Rule {
	return []Rule{
		{
			ID:          "worker/hsts",
			Severity:    SeverityError,
			Description: "Every Worker must set Strict-Transport-Security on HTTPS responses",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.WorkerSources) == 0 || repo.SiteWorkerCode() == "" {
					return nil
				}
				hasHsts := func(code string) bool {
					return strings.Contains(code, "strict-transport-security") ||
						strings.Contains(code, "withhsts") ||
						usesSdkSecurityHelper(code)
				}
				active := activeMainWranglers(repo)
				if len(active) == 0 {
					if !hasHsts(repo.SiteWorkerCodeLower()) {
						return []Finding{{
							Rule:     "worker/hsts",
							Severity: SeverityError,
							Repo:     repo.Name,
							Message:  "Worker source never sets Strict-Transport-Security header",
							Hint:     "wrap Worker responses with `finalizeResponse(response, request)` or `applySecurityHeaders(headers, { url })` from `@reai/site-sdk`",
						}}
					}
					return nil
				}
				var out []Finding
				for _, w := range active {
					code := repo.ActiveSiteWorkerCodeLower(w)
					if !hasHsts(code) {
						out = append(out, Finding{
							Rule:     "worker/hsts",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.Main,
							Message:  fmt.Sprintf("Worker entrypoint %s (%s) never sets Strict-Transport-Security header", w.Main, w.RelPath),
							Hint:     "wrap responses from this entrypoint with `finalizeResponse(response, request)` or `createStaticSiteWorker()` from `@reai/site-sdk`",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/workers-dev-noindex",
			Severity:    SeverityError,
			Description: "Workers with workers_dev enabled must guard *.workers.dev with X-Robots-Tag noindex",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.WorkerSources) == 0 || repo.SiteWorkerCode() == "" {
					return nil
				}
				var guarded []WranglerConfig
				for _, w := range repo.Wranglers {
					if w.ParseErr == nil && !w.IsLegacy && !w.IsAlias && !w.IsTemplate && (w.WorkersDev == nil || *w.WorkersDev) {
						guarded = append(guarded, w)
					}
				}
				if len(guarded) == 0 {
					return nil
				}
				checkCode := func(code string) bool {
					if usesSdkSecurityHelper(code) || strings.Contains(code, "handleworkersdevrobots") {
						return true
					}
					hasHeader := strings.Contains(code, "x-robots-tag") && strings.Contains(code, "noindex")
					hasHostCheck := strings.Contains(code, ".workers.dev") ||
						strings.Contains(code, "workers.dev") ||
						(strings.Contains(code, ".hostname") && strings.Contains(code, "x-robots-tag"))
					return hasHeader && hasHostCheck
				}
				var out []Finding
				seen := map[string]bool{}
				for _, w := range guarded {
					code := repo.ActiveSiteWorkerCodeLower(w)
					if !checkCode(code) {
						key := w.Main + "|" + w.RelPath
						if seen[key] {
							continue
						}
						seen[key] = true
						file := w.Main
						if file == "" {
							file = w.RelPath
						}
						out = append(out, Finding{
							Rule:     "worker/workers-dev-noindex",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     file,
							Message:  "Worker has workers_dev enabled but does not guard *.workers.dev with X-Robots-Tag: noindex",
							Hint:     "use `finalizeResponse(response, request)` and `handleWorkersDevRobots(request)` from `@reai/site-sdk` so preview hosts are never indexed",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/www-redirect",
			Severity:    SeverityError,
			Description: "Workers binding both apex and www.<domain> routes must implement a www canonical redirect",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var dualDomains []string
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || w.IsLegacy || w.IsAlias || w.IsTemplate {
						continue
					}
					hosts := map[string]bool{}
					for _, r := range w.Routes {
						h := strings.TrimSuffix(r.Pattern, "/*")
						h = strings.TrimSuffix(h, "/")
						hosts[strings.ToLower(h)] = true
					}
					for h := range hosts {
						if after, ok := strings.CutPrefix(h, "www."); ok {
							apex := after
							if hosts[apex] {
								dualDomains = append(dualDomains, apex)
							}
						}
					}
				}
				if len(dualDomains) == 0 {
					return nil
				}
				sort.Strings(dualDomains)
				code := repo.SiteWorkerCodeLower()
				hasRedirect := strings.Contains(code, "www.") ||
					strings.Contains(code, "canonicalhost") ||
					strings.Contains(code, "canonical_host") ||
					strings.Contains(code, "canonicalorigin") ||
					strings.Contains(code, "handlecanonicalredirect") ||
					strings.Contains(code, "createstaticsiteworker")
				if !hasRedirect {
					return []Finding{{
						Rule:     "worker/www-redirect",
						Severity: SeverityError,
						Repo:     repo.Name,
						Message:  fmt.Sprintf("binds both apex and www for %s without a www->apex redirect in Worker code", strings.Join(dualDomains, ", ")),
						Hint:     "call `handleCanonicalRedirect(request, { canonicalHost: \"<apex-domain>\" })` from `@reai/site-sdk` at the top of `fetch()`",
					}}
				}
				return nil
			},
		},
		{
			ID:          "worker/security-headers",
			Severity:    SeverityError,
			Description: "Workers must set Content-Security-Policy, X-Content-Type-Options, Referrer-Policy, and Permissions-Policy",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.WorkerSources) == 0 || repo.SiteWorkerCode() == "" {
					return nil
				}
				required := []string{
					"content-security-policy",
					"x-content-type-options",
					"referrer-policy",
					"permissions-policy",
				}
				check := func(code, file string) *Finding {
					if usesSdkSecurityHelper(code) {
						return nil
					}
					var missing []string
					for _, h := range required {
						if !strings.Contains(code, h) {
							missing = append(missing, h)
						}
					}
					if len(missing) == 0 {
						return nil
					}
					return &Finding{
						Rule:     "worker/security-headers",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     file,
						Message:  fmt.Sprintf("missing security headers in Worker code: %s", strings.Join(missing, ", ")),
						Hint:     "wrap Worker responses with `finalizeResponse(response, request)` or `applySecurityHeaders(headers, { url })` from `@reai/site-sdk`",
					}
				}
				active := activeMainWranglers(repo)
				if len(active) == 0 {
					if f := check(repo.SiteWorkerCodeLower(), ""); f != nil {
						return []Finding{*f}
					}
					return nil
				}
				var out []Finding
				for _, w := range active {
					if f := check(repo.ActiveSiteWorkerCodeLower(w), w.Main); f != nil {
						out = append(out, *f)
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-unsafe-eval-csp",
			Severity:    SeverityError,
			Description: "Prohibit 'unsafe-eval' in Content-Security-Policy headers in Cloudflare Worker code",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if idx := indexFoldASCII(src.Content, "'unsafe-eval'"); idx >= 0 {
						out = append(out, Finding{
							Rule:     "worker/no-unsafe-eval-csp",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Line:     lineNumberAt(src.Content, idx),
							Message:  "CSP permits 'unsafe-eval'",
							Hint:     "remove 'unsafe-eval' from Content-Security-Policy; modern zero-dep storefronts never need dynamic eval",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/waituntil-catch",
			Severity:    SeverityError,
			Description: "Background waitUntil(refreshStorefront(...)) calls must attach .catch() to prevent unhandled rejections",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if !strings.Contains(src.Content, "waitUntil") || !strings.Contains(src.Content, "refreshStorefront") {
						continue
					}
					if waitUntilRefreshRe.MatchString(src.Content) {
						out = append(out, Finding{
							Rule:     "worker/waituntil-catch",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Message:  "executionContext.waitUntil(refreshStorefront(...)) is missing a .catch() handler",
							Hint:     "attach `.catch((err) => console.error(\"background refresh failed\", err))` or use `createIsolatedSiteCache` from `@reai/site-sdk`",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/checkout-enabled-guard",
			Severity:    SeverityError,
			Description: "If wrangler.jsonc sets CHECKOUT_ENABLED, Worker code must read and enforce it (no dead guards)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				configured := false
				var cfgFile string
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || w.IsTemplate {
						continue
					}
					if _, ok := w.Vars["CHECKOUT_ENABLED"]; ok {
						configured = true
						cfgFile = w.RelPath
					}
				}
				if !configured {
					return nil
				}
				code := repo.SiteWorkerCode()
				if !strings.Contains(code, ".CHECKOUT_ENABLED") &&
					!strings.Contains(code, `["CHECKOUT_ENABLED"]`) &&
					!strings.Contains(code, `['CHECKOUT_ENABLED']`) &&
					!strings.Contains(code, "isCheckoutEnabled") {
					return []Finding{{
						Rule:     "worker/checkout-enabled-guard",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     cfgFile,
						Message:  "CHECKOUT_ENABLED is configured in wrangler.jsonc but never enforced in Worker code",
						Hint:     "guard checkout routes with `isCheckoutEnabled(env)` from `@reai/site-sdk` and return 403 when disabled",
					}}
				}
				return nil
			},
		},
		{
			ID:          "worker/client-timeout",
			Severity:    SeverityError,
			Description: "Site API client (reai/client/index.mjs) must apply a default AbortSignal.timeout",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.ClientSources {
					if !strings.Contains(src.Content, "AbortSignal.timeout") {
						out = append(out, Finding{
							Rule:     "worker/client-timeout",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Message:  "Site API client does not configure a default AbortSignal.timeout",
							Hint:     "upgrade reai/client/index.mjs via `node tools/sync-sdk.mjs` so upstream fetches apply AbortSignal.timeout()",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-empty-catch",
			Severity:    SeverityError,
			Description: "Prohibit empty catch {} blocks in Worker code that silently swallow production errors",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if !strings.Contains(src.Content, "catch") {
						continue
					}
					if emptyCatchRe.MatchString(src.Content) {
						out = append(out, Finding{
							Rule:     "worker/no-empty-catch",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Message:  "contains empty catch {} block",
							Hint:     "log unexpected failures with `console.error(...)` or add a concise comment inside catch explaining why fallback is safe",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-leaked-secrets",
			Severity:    SeverityError,
			Description: "Prohibit hardcoded ReAI site tokens or private key blocks in Worker or frontend source files",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				check := func(files []SourceFile) {
					for _, f := range files {
						if !strings.Contains(f.Content, "reai_site_") &&
							!strings.Contains(f.Content, "site_live_") &&
							!strings.Contains(f.Content, "site_preview_") &&
							!strings.Contains(f.Content, "PRIVATE KEY-----") {
							continue
						}
						if leakedSecretTokenRe.MatchString(f.Content) {
							out = append(out, Finding{
								Rule:     "worker/no-leaked-secrets",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Message:  "contains hardcoded ReAI site credential or private key material",
								Hint:     "rotate the exposed credential immediately, remove it from git, and bind it via `wrangler secret put REAI_SITE_CREDENTIAL` (or .dev.vars locally)",
							})
						}
					}
				}
				check(repo.WorkerSources)
				check(repo.FrontendJS)
				check(repo.FrontendHTML)
				return out
			},
		},
		{
			ID:          "worker/site-api-client-boundary",
			Severity:    SeverityError,
			Description: "Site API calls must go through ReaiSiteClient rather than direct fetch() calls to /site/v1/",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if strings.HasSuffix(src.RelPath, ".type-test.mjs") || strings.HasPrefix(src.RelPath, "demo/content/") {
						continue
					}
					if !strings.Contains(src.Content, "/site/v1/") {
						continue
					}
					if directSiteAPIFetch.MatchString(src.Content) {
						out = append(out, Finding{
							Rule:     "worker/site-api-client-boundary",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Message:  "calls fetch() directly against /site/v1/",
							Hint:     "route all Site API calls through `createReaiClients(env).site` / `ReaiSiteClient` from `@reai/site-sdk`",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/public-api-client-boundary",
			Severity:    SeverityError,
			Description: "ReAI Public API (/api/*) calls in Worker code must go through ReaiPublicApiClient rather than raw fetch()",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if strings.HasSuffix(src.RelPath, "public-api-client.mjs") || strings.HasSuffix(src.RelPath, ".test.mjs") || strings.HasSuffix(src.RelPath, ".test.js") || strings.HasPrefix(src.RelPath, "demo/content/") {
						continue
					}
					if !strings.Contains(src.Content, "/api/") {
						continue
					}
					if loc := directPublicAPIFetch.FindStringIndex(src.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "worker/public-api-client-boundary",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Line:     lineNumberAt(src.Content, loc[0]),
							Message:  "calls fetch() directly against ReAI Public API (/api/); route through ReaiPublicApiClient / createPublicApiClientFromEnv from @reai/site-sdk",
							Hint:     "ReaiPublicApiClient enforces redirect: 'manual', origin locking, AbortSignal.timeout, and safe retries",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "public-api/no-browser-token-leak",
			Severity:    SeverityError,
			Description: "Prohibit ReAI API credentials or direct app.reai.no/api/ calls in public browser JS or HTML",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				check := func(files []SourceFile) {
					for _, f := range files {
						if !strings.Contains(f.Content, "REAI_") &&
							!strings.Contains(f.Content, "_TOKEN") &&
							!strings.Contains(f.Content, "_SECRET") &&
							!strings.Contains(f.Content, "app.reai.no/api/") {
							continue
						}
						if loc := browserSecretRefRe.FindStringIndex(f.Content); loc != nil {
							out = append(out, Finding{
								Rule:     "public-api/no-browser-token-leak",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNumberAt(f.Content, loc[0]),
								Message:  fmt.Sprintf("browser asset references %q", f.Content[loc[0]:loc[1]]),
								Hint:     "keep ReAI API credentials and /api/* calls strictly inside the Cloudflare Worker and expose only authenticated same-origin endpoints to browser JS",
							})
						}
					}
				}
				check(repo.FrontendJS)
				check(repo.FrontendHTML)
				return out
			},
		},
		{
			ID:          "public-api/no-edge-cache",
			Severity:    SeverityError,
			Description: "Never cache private ReAI Public API (/api/*) responses in Cloudflare caches.default",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if !containsFoldASCII(src.Content, "caches.default.put") {
						continue
					}
					if loc := cachedPublicAPIRe.FindStringIndex(src.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "public-api/no-edge-cache",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Line:     lineNumberAt(src.Content, loc[0]),
							Message:  "writes ReAI Public API (/api/*) data into shared caches.default",
							Hint:     "keep private merchant/member Public API reads uncached in caches.default (use Cache-Control: private, no-store)",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/external-fetch-timeout",
			Severity:    SeverityError,
			Description: "Outbound fetch(\"https://...\") calls in Worker runtime code must attach an AbortSignal.timeout / signal",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if strings.Contains(src.RelPath, "/github/") || strings.Contains(src.RelPath, "/tools/") || strings.HasPrefix(src.RelPath, "demo/content/") || strings.HasSuffix(src.RelPath, ".test.js") || strings.HasSuffix(src.RelPath, ".test.mjs") {
						continue
					}
					if !strings.Contains(src.Content, "fetch(") || !strings.Contains(src.Content, "https://") {
						continue
					}
					for loc := range externalHTTPSFetchRe.AllStringIndex(src.Content) {
						end := min(max(loc[0]+320, callEnd(src.Content, loc[0])), len(src.Content))
						window := strings.ToLower(src.Content[loc[0]:end])
						if !strings.Contains(window, "signal") && !strings.Contains(window, "timeout") {
							out = append(out, Finding{
								Rule:     "worker/external-fetch-timeout",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     src.RelPath,
								Line:     lineNumberAt(src.Content, loc[0]),
								Message:  "outbound fetch(\"https://...\") has no AbortSignal.timeout / signal",
								Hint:     "pass signal: AbortSignal.timeout(8_000) so a slow upstream cannot stall the Worker",
							})
							break
						}
					}
				}
				return out
			},
		},
		{
			ID:          "worker/email-form-turnstile",
			Severity:    SeverityWarn,
			Description: "Workers with email/newsletter/stock signup forms should verify Cloudflare Turnstile server-side",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.WorkerSources) == 0 || repo.SiteWorkerCode() == "" {
					return nil
				}
				checkCode := func(lower string) bool {
					hasEmailForm := strings.Contains(lower, "/newsletter") || strings.Contains(lower, "/stock/subscribe") || strings.Contains(lower, "subscribenewsletter") || strings.Contains(lower, "subscribestock(")
					if !hasEmailForm {
						return true
					}
					return turnstileVerifyRe.MatchString(lower)
				}
				active := activeMainWranglers(repo)
				if len(active) == 0 {
					if !checkCode(repo.SiteWorkerCodeLower()) {
						return []Finding{{
							Rule:     "worker/email-form-turnstile",
							Severity: SeverityWarn,
							Repo:     repo.Name,
							Message:  "could not find server-side Cloudflare Turnstile verification for email signup",
							Hint:     "verify Turnstile server-side via siteverify (use verifyTurnstileToken from reai/sdk/worker/turnstile.mjs) and fail closed",
						}}
					}
					return nil
				}
				var out []Finding
				for _, w := range active {
					lower := repo.ActiveSiteWorkerCodeLower(w)
					if !checkCode(lower) {
						out = append(out, Finding{
							Rule:     "worker/email-form-turnstile",
							Severity: SeverityWarn,
							Repo:     repo.Name,
							File:     w.Main,
							Message:  "could not find server-side Cloudflare Turnstile verification for email signup",
							Hint:     "verify Turnstile server-side via siteverify (use verifyTurnstileToken from reai/sdk/worker/turnstile.mjs) and fail closed",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-error-stack-leak",
			Severity:    SeverityError,
			Description: "Prohibit exposing error.stack in Cloudflare Worker runtime code",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if strings.Contains(src.RelPath, "/github/") || strings.Contains(src.RelPath, "/tools/") {
						continue
					}
					if !strings.Contains(src.Content, ".stack") {
						continue
					}
					if loc := errorStackLeakRe.FindStringIndex(src.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "worker/no-error-stack-leak",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Line:     lineNumberAt(src.Content, loc[0]),
							Message:  "references error.stack in Worker runtime code",
							Hint:     "log errors with console.error(error) instead of returning stack traces to clients",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-wildcard-cors-credentials",
			Severity:    SeverityError,
			Description: "Prohibit combining Access-Control-Allow-Origin: * with Access-Control-Allow-Credentials: true",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if strings.Contains(src.Content, `"*"`) && containsFoldASCII(src.Content, "access-control-allow-origin") && containsFoldASCII(src.Content, "access-control-allow-credentials") {
						out = append(out, Finding{
							Rule:     "worker/no-wildcard-cors-credentials",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Message:  "combines wildcard Access-Control-Allow-Origin with Access-Control-Allow-Credentials",
							Hint:     "reflect an explicit allowlisted origin or omit Access-Control-Allow-Credentials",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-node-fs-child-process",
			Severity:    SeverityError,
			Description: "Prohibit importing Node-only fs or child_process modules in Cloudflare Worker runtime code",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if strings.Contains(src.RelPath, "/github/") || strings.Contains(src.RelPath, "/tools/") {
						continue
					}
					if !strings.Contains(src.Content, "fs") && !strings.Contains(src.Content, "child_process") {
						continue
					}
					if loc := nodeOnlyFSImportRe.FindStringIndex(src.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "worker/no-node-fs-child-process",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Line:     lineNumberAt(src.Content, loc[0]),
							Message:  fmt.Sprintf("imports Node-only module (%s) in Worker runtime code", src.Content[loc[0]:loc[1]]),
							Hint:     "use Cloudflare Workers Web APIs, ASSETS binding, or build-time scripts under tools/ instead of fs/child_process",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "site-api/no-cached-availability",
			Severity:    SeverityError,
			Description: "Never cache live ReAI /availability or /availabilities responses in caches.default",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, src := range repo.WorkerSources {
					if !containsFoldASCII(src.Content, "caches.default.put") || !containsFoldASCII(src.Content, "availabilit") {
						continue
					}
					if loc := cachedAvailabilityRe.FindStringIndex(src.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "site-api/no-cached-availability",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Line:     lineNumberAt(src.Content, loc[0]),
							Message:  "writes live availability data into caches.default",
							Hint:     "fetch stock availability fresh from ReaiSiteClient.availabilities() so out-of-stock variants are never oversold",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "site-api/checkout-destination-guard",
			Severity:    SeverityError,
			Description: "Workers returning a hosted checkoutUrl must validate its origin before redirecting",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.WorkerSources) == 0 || repo.SiteWorkerCode() == "" {
					return nil
				}
				code := repo.SiteWorkerCode()
				if !strings.Contains(code, "createCheckoutSession") || !strings.Contains(code, "checkoutUrl") {
					return nil
				}
				if !strings.Contains(code, "assertSafeCheckoutUrl") && !(strings.Contains(code, "new URL(") && (strings.Contains(code, ".origin") || strings.Contains(code, "hostname"))) {
					return []Finding{{
						Rule:     "site-api/checkout-destination-guard",
						Severity: SeverityError,
						Repo:     repo.Name,
						Message:  "returns checkoutUrl from createCheckoutSession without validating the destination URL origin",
						Hint:     "parse checkoutUrl with new URL() and verify its origin matches the configured ReAI API host",
					}}
				}
				return nil
			},
		},
		{
			ID:          "worker/analytics-workers-dev-guard",
			Severity:    SeverityError,
			Description: "Workers exposing /reai/analytics must suppress analytics ingestion on *.workers.dev previews",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.WorkerSources) == 0 || repo.SiteWorkerCode() == "" {
					return nil
				}
				code := repo.SiteWorkerCode()
				if !strings.Contains(code, `"/reai/analytics"`) && !strings.Contains(code, `'/reai/analytics'`) {
					return nil
				}
				if !strings.Contains(code, ".workers.dev") && !strings.Contains(code, "handleAnalyticsIngest") {
					return []Finding{{
						Rule:     "worker/analytics-workers-dev-guard",
						Severity: SeverityError,
						Repo:     repo.Name,
						Message:  "handles /reai/analytics without guarding against *.workers.dev preview traffic",
						Hint:     "return 204 No Content (with Cache-Control: no-store) when url.hostname.endsWith(\".workers.dev\") so previews never pollute merchant analytics",
					}}
				}
				return nil
			},
		},
		{
			ID:          "worker/cache-key-isolation",
			Severity:    SeverityError,
			Description: "Site API caches.default keys must be isolated per store/origin/credential so Workers sharing a zone cannot poison each other",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.WorkerSources) == 0 {
					return nil
				}
				var out []Finding
				for _, src := range repo.WorkerSources {
					if !strings.Contains(src.Content, "-cache.invalid") || strings.Contains(src.Content, "crypto.subtle.digest") {
						continue
					}
					if m := sharedCacheHostRe.FindString(src.Content); m != "" {
						out = append(out, Finding{
							Rule:     "worker/cache-key-isolation",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     src.RelPath,
							Message:  fmt.Sprintf("uses shared unscoped cache key host %q", m),
							Hint:     "derive a SHA-256 prefix from [url.origin, apiBaseUrl, env.REAI_SITE_CREDENTIAL] (https://reai-site-cache.invalid/<hex>/...) so Workers sharing *.workers.dev cannot poison each other",
						})
					}
				}
				if len(out) > 0 {
					return out
				}
				code := repo.SiteWorkerCode()
				if !strings.Contains(code, "caches.default") || !strings.Contains(code, ".invalid/") {
					return nil
				}
				hasDigest := strings.Contains(code, "crypto.subtle.digest")
				hasOrigin := strings.Contains(code, ".origin") || strings.Contains(code, "origin")
				hasSdkCache := strings.Contains(code, "createIsolatedSiteCache") || strings.Contains(code, "createStorefrontLoader")
				hasPerSiteKey := strings.Contains(code, "createReaiStorefrontWorker") && strings.Contains(code, "cacheKey")
				if !hasDigest && !hasOrigin && !hasSdkCache && !hasPerSiteKey {
					return []Finding{{
						Rule:     "worker/cache-key-isolation",
						Severity: SeverityError,
						Repo:     repo.Name,
						Message:  "uses caches.default with a synthetic .invalid/ cache key without scoping by credential digest, origin, or per-site cacheKey",
						Hint:     "use `createIsolatedSiteCache` from `@reai/site-sdk` to scope every cache key by SHA-256(origin, apiBaseUrl, credential)",
					}}
				}
				return nil
			},
		},
		{
			ID:          "worker/site-api-caching",
			Severity:    SeverityError,
			Description: "Site API storefronts must use Cloudflare Cache API (caches.default) + ETag revalidation",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if !repo.HasSiteAPI() || len(repo.WorkerSources) == 0 || repo.SiteWorkerCode() == "" {
					return nil
				}
				code := repo.SiteWorkerCode()
				lower := repo.SiteWorkerCodeLower()
				readsSiteCatalog := strings.Contains(code, ".storefront(") ||
					strings.Contains(code, ".site(") ||
					strings.Contains(code, ".catalog(") ||
					strings.Contains(code, ".collections(") ||
					strings.Contains(code, "/site/v1/commerce/storefront") ||
					strings.Contains(code, "/site/v1/commerce/catalog") ||
					strings.Contains(code, "/site/v1/site")
				if !readsSiteCatalog {
					return nil
				}
				if strings.Contains(code, "createIsolatedSiteCache") || strings.Contains(code, "createStorefrontLoader") {
					return nil
				}
				if !strings.Contains(code, "caches.default") {
					return []Finding{{
						Rule:     "worker/site-api-caching",
						Severity: SeverityError,
						Repo:     repo.Name,
						Message:  "Site API Worker does not use caches.default (every request hits ReAI synchronously)",
						Hint:     "wrap catalog/site reads with `createIsolatedSiteCache` from `@reai/site-sdk` (never cache live availability)",
					}}
				}
				if !strings.Contains(lower, "if-none-match") && !strings.Contains(lower, "ifnonematch") && !strings.Contains(lower, "etag") {
					return []Finding{{
						Rule:     "worker/site-api-caching",
						Severity: SeverityError,
						Repo:     repo.Name,
						Message:  "Site API Worker uses caches.default without ETag / If-None-Match revalidation",
						Hint:     "use `createIsolatedSiteCache` from `@reai/site-sdk` for conditional ETag / 304 SWR revalidation",
					}}
				}
				return nil
			},
		},
		{
			ID:          "worker/no-secret-in-query",
			Severity:    SeverityError,
			Description: "Prohibit passing API keys or secrets in URL query parameters (leaks in logs and Referer headers)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				check := func(files []SourceFile) {
					for _, src := range files {
						if (containsFoldASCII(src.Content, "api_key=") ||
							containsFoldASCII(src.Content, "apikey=") ||
							containsFoldASCII(src.Content, "client_secret=") ||
							containsFoldASCII(src.Content, "reai_api_token=") ||
							containsFoldASCII(src.Content, "reai_site_credential=")) &&
							secretInQueryRe.MatchString(src.Content) {
							out = append(out, Finding{
								Rule:     "worker/no-secret-in-query",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     src.RelPath,
								Message:  "passes API key or credential in URL query string",
								Hint:     "send credentials in the Authorization header from a Worker instead of URL query parameters",
							})
						}
					}
				}
				check(repo.WorkerSources)
				check(repo.FrontendJS)
				return out
			},
		},
		{
			ID:          "worker/no-unhandled-json-parse",
			Severity:    SeverityError,
			Description: "Worker request.json() calls must be guarded by try/catch or .catch() so malformed JSON returns 400 instead of 500",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if strings.Contains(f.RelPath, "/client/") || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					if !strings.Contains(f.Content, ".json(") {
						continue
					}
					for loc := range requestJsonCallRe.AllStringIndex(f.Content) {
						start, end := loc[0], loc[1]
						lineStart := strings.LastIndexByte(f.Content[:start], '\n') + 1
						trimmedLine := strings.TrimSpace(f.Content[lineStart:start])
						if strings.HasPrefix(trimmedLine, "//") || strings.HasPrefix(trimmedLine, "/*") || strings.HasPrefix(trimmedLine, "*") {
							continue
						}
						if args, ok := strings.CutPrefix(strings.TrimSpace(f.Content[end:]), ")"); ok && strings.HasPrefix(strings.TrimSpace(args), ".catch(") {
							continue
						}
						lineEnd := strings.IndexByte(f.Content[end:], '\n')
						restLine := f.Content[end:]
						if lineEnd >= 0 {
							restLine = f.Content[end : end+lineEnd]
						}
						if strings.Contains(restLine, ".catch(") {
							continue
						}
						inTry := false
						depth := 0
						for k := start - 1; k >= 0; k-- {
							ch := f.Content[k]
							if ch == '}' {
								depth++
							} else if ch == '{' {
								if depth == 0 {
									p := k - 1
									for p >= 0 && (f.Content[p] == ' ' || f.Content[p] == '\t' || f.Content[p] == '\n' || f.Content[p] == '\r') {
										p--
									}
									if p >= 2 && f.Content[p-2:p+1] == "try" && (p == 2 || !isIdentByte[f.Content[p-3]]) {
										inTry = true
										break
									}
								} else {
									depth--
								}
							}
						}
						if !inTry {
							out = append(out, Finding{
								Rule:     "worker/no-unhandled-json-parse",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNumberAt(f.Content, start),
								Message:  "calls request.json() without try/catch or .catch()",
								Hint:     "wrap `await request.json()` in `try { ... } catch { return json({ error: 'Invalid JSON' }, 400); }` or use `readBoundedJson()` from @reai/site-sdk",
							})
							break
						}
					}
				}
				return out
			},
		},
		{
			ID:          "docs/no-internal-pricing",
			Severity:    SeverityError,
			Description: "Child AGENTS.md files must not contain internal commercial pricing quotes (safe for client handoff)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, doc := range repo.AgentsDocs {
					if internalPricingRe.MatchString(doc.Content) {
						out = append(out, Finding{
							Rule:     "docs/no-internal-pricing",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     doc.RelPath,
							Message:  "contains internal commercial setup/pricing quote",
							Hint:     "remove internal pricing/quote text from AGENTS.md so the repository is safe for client handoff",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "html/csp-favicon-compatible",
			Severity:    SeverityError,
			Description: "HTML data: URI favicons require data: in the Worker CSP img-src directive (prevents runtime CSP console errors)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.FrontendHTML) == 0 {
					return nil
				}
				// Check whether site Worker CSP explicitly sets img-src without allowing data:.
				imgSrcBlocksData := false
				for m := range cspImgSrcDirectiveRe.AllStringSubmatch(repo.SiteWorkerCode()) {
					if len(m) >= 2 && !containsFoldASCII(m[1], "data:") {
						imgSrcBlocksData = true
						break
					}
				}
				if !imgSrcBlocksData {
					return nil
				}
				var out []Finding
				for _, f := range repo.FrontendHTML {
					if loc := dataUriIconLinkRe.FindStringIndex(f.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "html/csp-favicon-compatible",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineNumberAt(f.Content, loc[0]),
							Message:  `uses <link rel="icon" href="data:..."> while Worker CSP img-src omits data:`,
							Hint:     `replace the data: favicon with a self-hosted /favicon.svg (or add data: to img-src in CSP)`,
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/node-compat-flag",
			Severity:    SeverityError,
			Description: "Workers importing node:* built-in modules need Node.js compatibility (on by default from compatibility_date 2026-08-04, otherwise the nodejs_compat flag)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				active := activeMainWranglers(repo)
				if len(active) == 0 {
					return nil
				}
				var out []Finding
				for _, w := range active {
					// https://developers.cloudflare.com/workers/runtime-apis/nodejs/
					hasCompat := w.CompatibilityDate >= "2026-08-04" &&
						!(slices.Contains(w.CompatibilityFlags, "no_nodejs_compat") && slices.Contains(w.CompatibilityFlags, "no_nodejs_compat_v2"))
					for _, flag := range w.CompatibilityFlags {
						if flag == "nodejs_compat" || flag == "nodejs_compat_v2" {
							hasCompat = true
							break
						}
					}
					if hasCompat {
						continue
					}
					code := repo.ActiveSiteWorkerCodeLower(w)
					for m := range nodeBuiltinImportRe.AllStringSubmatch(code) {
						if len(m) < 2 {
							continue
						}
						mod := m[1]
						if mod == "fs" || strings.HasPrefix(mod, "fs/") || mod == "child_process" {
							continue
						}
						out = append(out, Finding{
							Rule:     "worker/node-compat-flag",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  fmt.Sprintf(`Worker imports "node:%s" but %s does not enable "nodejs_compat" in compatibility_flags`, mod, w.RelPath),
							Hint:     `add "compatibility_flags": ["nodejs_compat"] to wrangler.jsonc or use Web Standard APIs (crypto.subtle, TextEncoder, URL)`,
						})
						break
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-raw-secret-compare",
			Severity:    SeverityError,
			Description: "Prohibit direct === / !== comparisons against secret or token Worker env bindings; use timingSafeEqual()",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					for m := range rawSecretCompareRe.AllStringSubmatchIndex(f.Content) {
						if len(m) < 6 {
							continue
						}
						matched := f.Content[m[0]:m[1]]
						// Outbound client credentials (e.g. REAI_SITE_TOKEN / REAI_API_TOKEN) are legitimately compared
						// for in-memory cache invalidation (configuration.token === env.REAI_SITE_TOKEN).
						if strings.Contains(matched, "REAI_SITE_TOKEN") ||
							strings.Contains(matched, "REAI_API_TOKEN") ||
							strings.Contains(matched, "REAI_SITE_CREDENTIAL") {
							continue
						}
						// Ignore comment lines, `typeof env.SECRET === "string"`, and empty/null checks.
						lineStart := strings.LastIndexByte(f.Content[:m[0]], '\n') + 1
						trimmedLine := strings.TrimSpace(f.Content[lineStart:m[0]])
						if strings.HasPrefix(trimmedLine, "//") || strings.HasPrefix(trimmedLine, "*") {
							continue
						}
						prefixStart := max(lineStart, m[0]-12)
						if strings.Contains(f.Content[prefixStart:m[0]], "typeof") {
							continue
						}
						other := ""
						if m[2] >= 0 && m[3] >= 0 {
							other = f.Content[m[2]:m[3]]
						} else if m[4] >= 0 && m[5] >= 0 {
							other = f.Content[m[4]:m[5]]
						}
						if safeEmptyCompareRe.MatchString(other) {
							continue
						}
						out = append(out, Finding{
							Rule:     "worker/no-raw-secret-compare",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineNumberAt(f.Content, m[0]),
							Message:  "compares a secret/token env binding with === or !== instead of constant-time comparison",
							Hint:     "use `timingSafeEqual(provided, expected)` from `reai/sdk` to prevent timing side-channels",
						})
						break
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-d1-sql-interpolation",
			Severity:    SeverityError,
			Description: "Prohibit interpolating quoted values or request inputs directly into D1 SQL strings; use .bind() parameters",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					for m := range d1PrepareTemplateRe.AllStringSubmatchIndex(f.Content) {
						if len(m) < 4 {
							continue
						}
						sqlBody := f.Content[m[2]:m[3]]
						if !strings.Contains(sqlBody, "${") {
							continue
						}
						if d1QuotedInterpRe.MatchString(sqlBody) || d1UntrustedInterpRe.MatchString(sqlBody) {
							out = append(out, Finding{
								Rule:     "worker/no-d1-sql-interpolation",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNumberAt(f.Content, m[0]),
								Message:  "interpolates quoted or request-derived values directly into a D1 SQL string",
								Hint:     "use `?` placeholders in `.prepare(...)` and pass all dynamic values through `.bind(...)`",
							})
							break
						}
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-open-redirect",
			Severity:    SeverityError,
			Description: "Prohibit redirecting directly to an unvalidated URL query parameter in Worker code",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					if loc := openRedirectCallRe.FindStringIndex(f.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "worker/no-open-redirect",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineNumberAt(f.Content, loc[0]),
							Message:  "redirects directly to an unvalidated searchParams query value (open redirect risk)",
							Hint:     "validate the redirect target as a same-origin relative path (starts with '/' and not '//') or check its origin against an explicit allowlist before redirecting",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-math-random-security",
			Severity:    SeverityError,
			Description: "Prohibit Math.random() for generating tokens, secrets, nonces, sessions, or codes in Worker code; use Web Crypto",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					if !strings.Contains(f.Content, "Math.random") {
						continue
					}
					for loc := range mathRandomSecLineRe.AllStringIndex(f.Content) {
						lineStart := strings.LastIndexByte(f.Content[:loc[0]], '\n') + 1
						trimmed := strings.TrimSpace(f.Content[lineStart:loc[0]])
						if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
							continue
						}
						out = append(out, Finding{
							Rule:     "worker/no-math-random-security",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineNumberAt(f.Content, loc[0]),
							Message:  "uses non-cryptographic Math.random() for a token, secret, nonce, session, or code",
							Hint:     "use crypto.getRandomValues() or crypto.randomUUID() instead of Math.random()",
						})
						break
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-insecure-cookie",
			Severity:    SeverityError,
			Description: "Session, auth, admin, and token Set-Cookie headers in Worker code must set HttpOnly and SameSite",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					if !containsFoldASCII(f.Content, "set-cookie") {
						continue
					}
					lines := strings.Split(f.Content, "\n")
					for idx, line := range lines {
						if !containsFoldASCII(line, "set-cookie") {
							continue
						}
						if !insecureCookieLineRe.MatchString(line) {
							continue
						}
						// Inspect the surrounding small window (up to 6 lines) in case attributes are built in an array.
						windowEnd := min(len(lines), idx+6)
						window := strings.Join(lines[idx:windowEnd], "\n")
						if !containsFoldASCII(window, "httponly") || !containsFoldASCII(window, "samesite") {
							out = append(out, Finding{
								Rule:     "worker/no-insecure-cookie",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     idx + 1,
								Message:  "sets a session/auth/token cookie without HttpOnly and SameSite attributes",
								Hint:     "always include `HttpOnly; SameSite=Lax` (plus `Secure` on HTTPS) on session and auth cookies",
							})
							break
						}
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-weak-hash",
			Severity:    SeverityError,
			Description: "Prohibit weak MD5 / SHA-1 hashes in Web Crypto digest() calls in Worker code; use SHA-256 or stronger",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					if !strings.Contains(f.Content, "crypto.subtle.digest") {
						continue
					}
					if loc := weakHashDigestRe.FindStringIndex(f.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "worker/no-weak-hash",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineNumberAt(f.Content, loc[0]),
							Message:  "uses weak hash algorithm (MD5 or SHA-1) in crypto.subtle.digest()",
							Hint:     `use "SHA-256" (or "SHA-384" / "SHA-512") in crypto.subtle.digest()`,
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-cache-set-cookie",
			Severity:    SeverityError,
			Description: "Prohibit setting Cache-Control: public alongside Set-Cookie in the same Worker response headers",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					if !containsFoldASCII(f.Content, "set-cookie") || !containsFoldASCII(f.Content, "cache-control") {
						continue
					}
					lines := strings.Split(f.Content, "\n")
					for idx, line := range lines {
						if !containsFoldASCII(line, "set-cookie") {
							continue
						}
						start := max(0, idx-5)
						end := min(len(lines), idx+6)
						window := strings.Join(lines[start:end], "\n")
						if publicCacheControlRe.MatchString(window) {
							out = append(out, Finding{
								Rule:     "worker/no-cache-set-cookie",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     idx + 1,
								Message:  "sets Cache-Control: public in the same response block as Set-Cookie (risks caching cookies across visitors)",
								Hint:     `always set "Cache-Control": "no-store" (or "private, no-store") on responses that emit Set-Cookie`,
							})
							break
						}
					}
				}
				return out
			},
		},
		{
			ID:          "worker/no-referrer-origin-conflict",
			Severity:    SeverityError,
			Description: "Prohibit Referrer-Policy: no-referrer in Workers serving HTML POST forms while validating the Origin header (browsers send Origin: null)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					if !originHeaderCheckRe.MatchString(f.Content) || !htmlPostFormRe.MatchString(f.Content) {
						continue
					}
					if loc := noReferrerPolicyRe.FindStringIndex(f.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "worker/no-referrer-origin-conflict",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineNumberAt(f.Content, loc[0]),
							Message:  `sets Referrer-Policy: "no-referrer" on an HTML POST form Worker that validates the Origin header (browsers send Origin: null)`,
							Hint:     `use Referrer-Policy: "same-origin" or "strict-origin-when-cross-origin" so same-origin HTML POST forms include a valid Origin header`,
						})
					}
				}
				return out
			},
		},
		{
			ID:          "worker/cache-waituntil",
			Severity:    SeverityWarn,
			Description: "Pass Worker ctx to cache.getOrFetch(key, fetcher, ctx) so cache writes and SWR refreshes run in waitUntil",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.WorkerSources {
					if isVendoredReaiPath(f.RelPath) || strings.Contains(f.RelPath, ".test.") {
						continue
					}
					if !strings.Contains(f.Content, ".getOrFetch(") {
						continue
					}
					code := f.Content
					for offset := 0; offset < len(code); {
						idx := strings.Index(code[offset:], ".getOrFetch(")
						if idx < 0 {
							break
						}
						openParen := offset + idx + len(".getOrFetch")
						lineStart := strings.LastIndexByte(code[:openParen], '\n') + 1
						trimmedLine := strings.TrimSpace(code[lineStart:openParen])
						if strings.HasPrefix(trimmedLine, "//") || strings.HasPrefix(trimmedLine, "*") {
							offset = openParen + 1
							continue
						}
						closePos := callEnd(code, openParen)
						if closePos <= openParen+1 {
							break
						}
						args := code[openParen+1 : closePos-1]
						if countTopLevelCommas(args) < 2 {
							out = append(out, Finding{
								Rule:     "worker/cache-waituntil",
								Severity: SeverityWarn,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNumberAt(code, openParen),
								Message:  "getOrFetch() is called without ctx (blocks responses on cache.put and disables background SWR)",
								Hint:     "pass the Worker execution context as the 3rd argument: cache.getOrFetch(key, fetcher, ctx)",
							})
						}
						offset = closePos
					}
				}
				return out
			},
		},
	}
}

func countTopLevelCommas(s string) int {
	commas := 0
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' {
				i++
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if c == '/' && i+1 < len(s) {
			if s[i+1] == '/' {
				if nl := strings.IndexByte(s[i+2:], '\n'); nl >= 0 {
					i += 2 + nl
				} else {
					break
				}
				continue
			}
			if s[i+1] == '*' {
				if end := strings.Index(s[i+2:], "*/"); end >= 0 {
					i += 3 + end
				} else {
					break
				}
				continue
			}
		}
		switch c {
		case '\'', '"', '`':
			quote = c
		case '(', '{', '[':
			depth++
		case ')', '}', ']':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				commas++
			}
		}
	}
	return commas
}
