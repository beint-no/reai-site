package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	d1UUIDRe            = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	d1MigrationPrefixRe = regexp.MustCompile(`^(\d+)_.*\.sql$`)
	cronFieldRe         = regexp.MustCompile(`^[0-9A-Za-z*/,\-?#LW]+$`)
	scheduledHandlerRe  = regexp.MustCompile(`\bscheduled\s*(?:[(:,}]|=[^=])`)
)

func isSecretVarName(key string) bool {
	u := strings.ToUpper(key)
	switch u {
	case "REAI_SITE_CREDENTIAL", "REAI_SITE_TOKEN", "TURNSTILE_SECRET_KEY", "RESEND_API_KEY":
		return true
	}
	return strings.Contains(u, "SECRET") || strings.Contains(u, "PRIVATE_KEY") || strings.Contains(u, "PASSWORD") || strings.HasSuffix(u, "_TOKEN") || strings.HasSuffix(u, "_API_KEY")
}

func wranglerRules() []Rule {
	return []Rule{
		{
			ID:          "site-api/no-nonprod-api-url",
			Severity:    SeverityError,
			Description: "Production wrangler.jsonc vars must never point REAI_API_BASE_URL / REAI_BASE_URL at localhost, ngrok, or plain http://",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || w.IsTemplate {
						continue
					}
					for _, key := range []string{"REAI_API_BASE_URL", "REAI_BASE_URL"} {
						val := strings.TrimSpace(w.Vars[key])
						if val == "" {
							continue
						}
						lower := strings.ToLower(val)
						if strings.HasPrefix(lower, "http://") || strings.Contains(lower, "localhost") || strings.Contains(lower, "127.0.0.1") || strings.Contains(lower, "ngrok") {
							out = append(out, Finding{
								Rule:     "site-api/no-nonprod-api-url",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("vars.%s points to non-production URL %q", key, val),
								Hint:     `set "https://app.reai.no" in wrangler.jsonc vars and keep local overrides in ignored .dev.vars`,
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/no-hardcoded-secrets",
			Severity:    SeverityError,
			Description: "Secrets and Site API tokens must never be committed in wrangler.jsonc vars (use wrangler secret put)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil {
						continue
					}
					for k, v := range w.Vars {
						if isSecretVarName(k) && strings.TrimSpace(v) != "" {
							out = append(out, Finding{
								Rule:     "wrangler/no-hardcoded-secrets",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("vars.%s looks like a secret committed in wrangler config", k),
								Hint:     fmt.Sprintf("remove %s from wrangler.jsonc vars and set it via `npx wrangler secret put %s`", k, k),
							})
						}
					}
					for k, v := range w.PreviewVars {
						if isSecretVarName(k) && strings.TrimSpace(v) != "" {
							out = append(out, Finding{
								Rule:     "wrangler/no-hardcoded-secrets",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("previews.vars.%s looks like a secret committed in wrangler config", k),
								Hint:     fmt.Sprintf("remove %s from previews.vars and configure it via Cloudflare Worker secrets (`npx wrangler secret put %s`)", k, k),
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/valid-jsonc",
			Severity:    SeverityError,
			Description: "All wrangler*.jsonc files must parse cleanly as valid JSONC, and cloudflare.config.ts must evaluate with node",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil && isCloudflareConfig(w) {
						out = append(out, Finding{
							Rule:     "wrangler/valid-jsonc",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  fmt.Sprintf("could not evaluate with node: %v", w.ParseErr),
							Hint:     "install Node.js and run `npm ci` next to cloudflare.config.ts so `cf/config` resolves, then fix the reported error",
						})
					} else if w.ParseErr != nil {
						out = append(out, Finding{
							Rule:     "wrangler/valid-jsonc",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  fmt.Sprintf("failed to parse JSONC: %v", w.ParseErr),
							Hint:     "fix the JSONC syntax error (trailing comma, unquoted key, or unclosed string) in wrangler.jsonc",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/observability",
			Severity:    SeverityError,
			Description: "Every Worker wrangler config must enable observability ({ enabled: true })",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil {
						continue
					}
					if w.Observability == nil || !*w.Observability {
						out = append(out, Finding{
							Rule:     "wrangler/observability",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  "missing or disabled observability",
							Hint:     `add "observability": { "enabled": true } to wrangler.jsonc`,
						})
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/compat-date",
			Severity:    SeverityError,
			Description: "compatibility_date must meet or exceed the fleet baseline",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil {
						continue
					}
					if w.CompatibilityDate == "" {
						out = append(out, Finding{
							Rule:     "wrangler/compat-date",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  "missing compatibility_date",
							Hint:     fmt.Sprintf(`add "compatibility_date": %q to wrangler.jsonc`, hub.Policy.MinCompatDate),
						})
					} else if w.CompatibilityDate < hub.Policy.MinCompatDate {
						out = append(out, Finding{
							Rule:     "wrangler/compat-date",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  fmt.Sprintf("compatibility_date %q is older than fleet baseline %q", w.CompatibilityDate, hub.Policy.MinCompatDate),
							Hint:     fmt.Sprintf(`bump "compatibility_date" to %q (or newer) in wrangler.jsonc`, hub.Policy.MinCompatDate),
						})
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/schema",
			Severity:    SeverityError,
			Description: "$schema must be present and valid (no malformed relative URLs like ../../https://...)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || isCloudflareConfig(w) {
						continue
					}
					if w.Schema == "" {
						out = append(out, Finding{
							Rule:     "wrangler/schema",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  "missing $schema property for editor validation",
							Hint:     `add "$schema": "https://unpkg.com/wrangler/config-schema.json" (or "node_modules/wrangler/config-schema.json") to wrangler.jsonc`,
						})
						continue
					}
					if strings.Contains(w.Schema, "http://") || strings.Contains(w.Schema, "https://") {
						if !strings.HasPrefix(w.Schema, "https://") {
							out = append(out, Finding{
								Rule:     "wrangler/schema",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("malformed $schema path %q", w.Schema),
								Hint:     `set "$schema": "https://unpkg.com/wrangler/config-schema.json"`,
							})
						}
						continue
					}
					if !strings.Contains(w.Schema, "node_modules/") {
						target := filepath.Join(filepath.Dir(w.AbsPath), filepath.FromSlash(w.Schema))
						if _, err := os.Stat(target); err != nil {
							out = append(out, Finding{
								Rule:     "wrangler/schema",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("local $schema %q does not exist", w.Schema),
								Hint:     `set "$schema": "https://unpkg.com/wrangler/config-schema.json" or point to an existing schema file`,
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/previews-checkout-disabled",
			Severity:    SeverityError,
			Description: "Site API wrangler configs with previews.vars must disable checkout in preview environments",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if !repo.HasSiteAPI() {
					return nil
				}
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || !w.HasPreviews || w.IsLegacy || w.IsAlias {
						continue
					}
					if repo.SiteWorkerCode() != "" {
						workerCode := repo.ActiveSiteWorkerCodeLower(w)
						if !strings.Contains(workerCode, "createcheckoutsession") && !strings.Contains(workerCode, "/checkout") {
							continue
						}
					}
					disabled := strings.EqualFold(w.PreviewVars["CHECKOUT_ENABLED"], "false") ||
						strings.EqualFold(w.PreviewVars["STOREFRONT_CHECKOUT_ENABLED"], "false") ||
						strings.EqualFold(w.PreviewVars["DEMO_CHECKOUT_ENABLED"], "false") ||
						strings.EqualFold(w.Vars["STOREFRONT_CHECKOUT_ENABLED"], "false") ||
						strings.EqualFold(w.Vars["REAI_REVIEW_ONLY"], "true")
					if !disabled {
						out = append(out, Finding{
							Rule:     "wrangler/previews-checkout-disabled",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  "previews.vars does not disable checkout",
							Hint:     `set "previews": { "vars": { "CHECKOUT_ENABLED": "false" } } in wrangler.jsonc so preview URLs can never create live orders`,
						})
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/www-domain-paired",
			Severity:    SeverityError,
			Description: "Wrangler configs binding an apex custom domain must also bind www.<apex> so www redirects work over HTTPS",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || w.IsTemplate || w.IsLegacy || w.IsAlias {
						continue
					}
					if rawBytes, err := os.ReadFile(w.AbsPath); err == nil {
						raw := strings.ToLower(string(rawBytes))
						if strings.Contains(raw, "no-www") || strings.Contains(raw, "www-redirect: external") {
							continue
						}
					}
					customDomains := map[string]bool{}
					for _, r := range w.Routes {
						if r.CustomDomain && r.Pattern != "" {
							customDomains[strings.ToLower(strings.TrimSpace(r.Pattern))] = true
						}
					}
					for _, r := range w.Routes {
						if !r.CustomDomain {
							continue
						}
						pat := strings.ToLower(strings.TrimSpace(r.Pattern))
						if pat == "" || strings.HasPrefix(pat, "www.") || strings.Contains(pat, "*") || strings.Contains(pat, "/") {
							continue
						}
						// Apex domain has exactly 2 labels (e.g. example.no, example.com).
						if strings.Count(pat, ".") != 1 {
							continue
						}
						www := "www." + pat
						if !customDomains[www] {
							out = append(out, Finding{
								Rule:     "wrangler/www-domain-paired",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("custom domain %q is missing paired %q custom domain route", pat, www),
								Hint:     fmt.Sprintf(`add { "pattern": %q, "custom_domain": true } alongside %q (or add a "// no-www" comment if www is handled externally)`, www, pat),
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/valid-assets-config",
			Severity:    SeverityError,
			Description: "Wrangler assets config must have valid directory, not_found_handling, html_handling, and run_worker_first rules",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || w.Assets == nil || w.IsLegacy || w.IsAlias {
						continue
					}
					a := w.Assets
					assetsDir := ""
					if a.Directory != "" {
						assetsDir = filepath.Join(filepath.Dir(w.AbsPath), filepath.FromSlash(a.Directory))
						if fi, err := os.Stat(assetsDir); err != nil || !fi.IsDir() {
							out = append(out, Finding{
								Rule:     "wrangler/valid-assets-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("assets.directory %q does not exist", a.Directory),
								Hint:     "point assets.directory to an existing static asset folder (e.g. \"./public\")",
							})
							assetsDir = ""
						}
					}
					if a.NotFoundHandling != "" {
						switch a.NotFoundHandling {
						case "none", "404-page", "single-page-application":
							if a.NotFoundHandling == "404-page" && assetsDir != "" {
								if _, err := os.Stat(filepath.Join(assetsDir, "404.html")); err != nil {
									out = append(out, Finding{
										Rule:     "wrangler/valid-assets-config",
										Severity: SeverityError,
										Repo:     repo.Name,
										File:     w.RelPath,
										Message:  fmt.Sprintf("assets.not_found_handling is \"404-page\" but %s/404.html does not exist", a.Directory),
										Hint:     "add a styled 404.html inside assets.directory or remove not_found_handling",
									})
								}
							}
						default:
							out = append(out, Finding{
								Rule:     "wrangler/valid-assets-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("invalid assets.not_found_handling %q", a.NotFoundHandling),
								Hint:     `use "none", "404-page", or "single-page-application"`,
							})
						}
					}
					if a.HTMLHandling != "" {
						switch a.HTMLHandling {
						case "auto-trailing-slash", "force-trailing-slash", "drop-trailing-slash", "none":
						default:
							out = append(out, Finding{
								Rule:     "wrangler/valid-assets-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("invalid assets.html_handling %q", a.HTMLHandling),
								Hint:     `use "auto-trailing-slash", "force-trailing-slash", "drop-trailing-slash", or "none"`,
							})
						}
					}
					if a.HasRunWorkerList {
						if len(a.RunWorkerPaths) == 0 {
							out = append(out, Finding{
								Rule:     "wrangler/valid-assets-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  "assets.run_worker_first array is empty",
								Hint:     `set run_worker_first to false, true, or a non-empty array of path patterns (e.g. ["/*", "!/images/*", "!/fonts/*"])`,
							})
						} else {
							nonNegative := 0
							for _, pat := range a.RunWorkerPaths {
								if strings.HasPrefix(pat, "!/") {
									continue
								}
								if strings.HasPrefix(pat, "/") {
									nonNegative++
									continue
								}
								out = append(out, Finding{
									Rule:     "wrangler/valid-assets-config",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     w.RelPath,
									Message:  fmt.Sprintf("invalid run_worker_first pattern %q (must start with \"/\" or \"!/\")", pat),
									Hint:     `prefix patterns with "/" (include) or "!/" (exclude), e.g. ["/*", "!/images/*"]`,
								})
							}
							if nonNegative == 0 {
								out = append(out, Finding{
									Rule:     "wrangler/valid-assets-config",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     w.RelPath,
									Message:  "assets.run_worker_first has only negative rules (Wrangler requires at least 1 non-negative rule)",
									Hint:     `include a base positive pattern such as "/*" before negative exclusions, e.g. ["/*", "!/images/*", "!/fonts/*"]`,
								})
							}
						}
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/no-duplicate-routes",
			Severity:    SeverityError,
			Description: "Wrangler routes must not declare duplicate route patterns",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil {
						continue
					}
					seen := map[string]bool{}
					for _, r := range w.Routes {
						key := strings.ToLower(strings.TrimSpace(r.Pattern))
						if key == "" {
							continue
						}
						if seen[key] {
							out = append(out, Finding{
								Rule:     "wrangler/no-duplicate-routes",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("duplicate route pattern %q", r.Pattern),
								Hint:     "remove the duplicate entry from wrangler.jsonc routes",
							})
						}
						seen[key] = true
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/valid-d1-config",
			Severity:    SeverityError,
			Description: "Cloudflare D1 bindings in wrangler.jsonc must have valid UUID database_id, unique bindings, valid migrations_dir, and be preserved by build-production.mjs",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				hasAnyD1 := false
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || len(w.D1Databases) == 0 {
						continue
					}
					hasAnyD1 = true
					seenBindings := map[string]bool{}
					baseDir := filepath.Dir(w.AbsPath)
					for _, db := range w.D1Databases {
						if db.Binding == "" {
							out = append(out, Finding{
								Rule:     "wrangler/valid-d1-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  "d1_databases entry is missing binding name",
								Hint:     `set "binding": "DB" on every d1_databases entry`,
							})
						} else if seenBindings[db.Binding] {
							out = append(out, Finding{
								Rule:     "wrangler/valid-d1-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("duplicate D1 binding %q in d1_databases", db.Binding),
								Hint:     "each d1_databases entry must use a distinct binding name",
							})
						} else {
							seenBindings[db.Binding] = true
						}
						if db.DatabaseName == "" {
							out = append(out, Finding{
								Rule:     "wrangler/valid-d1-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("D1 binding %q is missing database_name", db.Binding),
								Hint:     "set database_name to the provisioned Cloudflare D1 database name",
							})
						}
						if !w.IsTemplate && !d1UUIDRe.MatchString(db.DatabaseID) {
							out = append(out, Finding{
								Rule:     "wrangler/valid-d1-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("D1 binding %q has invalid database_id %q (expected UUID)", db.Binding, db.DatabaseID),
								Hint:     "provision the database with `wrangler d1 create <name>` and put its UUID in database_id",
							})
						}
						if db.MigrationsDir != "" {
							migDir := filepath.Join(baseDir, filepath.FromSlash(db.MigrationsDir))
							entries, err := os.ReadDir(migDir)
							if err != nil {
								out = append(out, Finding{
									Rule:     "wrangler/valid-d1-config",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     w.RelPath,
									Message:  fmt.Sprintf("D1 migrations_dir %q does not exist on disk", db.MigrationsDir),
									Hint:     "create the migrations directory or update migrations_dir in wrangler.jsonc",
								})
							} else {
								seenPrefix := map[string]string{}
								for _, e := range entries {
									if e.IsDir() {
										continue
									}
									m := d1MigrationPrefixRe.FindStringSubmatch(e.Name())
									if len(m) < 2 {
										continue
									}
									prefix := m[1]
									if prev, dup := seenPrefix[prefix]; dup {
										out = append(out, Finding{
											Rule:     "wrangler/valid-d1-config",
											Severity: SeverityError,
											Repo:     repo.Name,
											File:     filepath.ToSlash(filepath.Join(filepath.Dir(w.RelPath), db.MigrationsDir, e.Name())),
											Message:  fmt.Sprintf("duplicate D1 migration prefix %s (%s and %s)", prefix, prev, e.Name()),
											Hint:     "give every D1 migration file a unique numeric prefix (e.g. 0001_, 0002_)",
										})
									}
									seenPrefix[prefix] = e.Name()
								}
							}
						}
					}
				}
				if hasAnyD1 {
					buildProdPath := filepath.Join(repo.AbsPath, "tools", "build-production.mjs")
					if data, err := os.ReadFile(buildProdPath); err == nil {
						if !strings.Contains(string(data), "d1_databases") {
							out = append(out, Finding{
								Rule:     "wrangler/valid-d1-config",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     "tools/build-production.mjs",
								Message:  `wrangler.jsonc binds d1_databases, but tools/build-production.mjs does not preserve "d1_databases"`,
								Hint:     `include "d1_databases" in the copied wrangler config keys in tools/build-production.mjs so production CI deploys keep D1 bindings`,
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/valid-cron-triggers",
			Severity:    SeverityError,
			Description: "Cloudflare Worker triggers.crons must use valid 5-field cron expressions and export a scheduled() handler",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || len(w.CronTriggers) == 0 {
						continue
					}
					for _, expr := range w.CronTriggers {
						fields := strings.Fields(expr)
						valid := len(fields) == 5
						if valid {
							for _, field := range fields {
								if !cronFieldRe.MatchString(field) {
									valid = false
									break
								}
							}
						}
						if !valid {
							out = append(out, Finding{
								Rule:     "wrangler/valid-cron-triggers",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("invalid cron trigger expression %q (expected 5 whitespace-separated cron fields)", expr),
								Hint:     `use standard 5-field Cloudflare Cron Trigger syntax, e.g. "0 6 * * *"`,
							})
						}
					}
					if !w.IsTemplate && w.Main != "" {
						code := repo.ActiveSiteWorkerCodeLower(w)
						if !scheduledHandlerRe.MatchString(code) && !strings.Contains(code, "scheduled:") {
							out = append(out, Finding{
								Rule:     "wrangler/valid-cron-triggers",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     w.RelPath,
								Message:  fmt.Sprintf("declares triggers.crons but Worker entrypoint %s does not define a scheduled() handler", w.Main),
								Hint:     "export `async scheduled(controller, env, ctx) { ... }` on the Worker default export",
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "wrangler/build-production-preserves-bindings",
			Severity:    SeverityError,
			Description: "tools/build-production.mjs must preserve Wrangler runtime bindings and triggers declared in wrangler.jsonc (triggers, send_email, kv_namespaces, r2_buckets, queues)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				buildProdPath := filepath.Join(repo.AbsPath, "tools", "build-production.mjs")
				data, err := os.ReadFile(buildProdPath)
				if err != nil {
					return nil
				}
				buildScript := string(data)
				needed := map[string]bool{}
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || w.IsTemplate || w.IsLegacy || w.IsAlias {
						continue
					}
					if len(w.CronTriggers) > 0 {
						needed["triggers"] = true
					}
					if w.HasSendEmail {
						needed["send_email"] = true
					}
					if w.HasKVNamespaces {
						needed["kv_namespaces"] = true
					}
					if w.HasR2Buckets {
						needed["r2_buckets"] = true
					}
					if w.HasQueues {
						needed["queues"] = true
					}
				}
				var out []Finding
				for _, key := range []string{"triggers", "send_email", "kv_namespaces", "r2_buckets", "queues"} {
					if needed[key] && !strings.Contains(buildScript, key) {
						out = append(out, Finding{
							Rule:     "wrangler/build-production-preserves-bindings",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     "tools/build-production.mjs",
							Message:  fmt.Sprintf("wrangler.jsonc declares %q, but tools/build-production.mjs does not preserve it", key),
							Hint:     fmt.Sprintf("include %q in the copied wrangler config keys in tools/build-production.mjs so production CI deploys keep it", key),
						})
					}
				}
				return out
			},
		},
	}
}
