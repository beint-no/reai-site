package lint

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func parseVersion(version string) ([3]int, bool) {
	var result [3]int
	parts := strings.Split(version, ".")
	if len(parts) != len(result) {
		return result, false
	}
	for i, part := range parts {
		value, err := strconv.Atoi(part)
		if err != nil || value < 0 || strconv.Itoa(value) != part {
			return result, false
		}
		result[i] = value
	}
	return result, true
}

func meetsMinimum(version, minimum string) bool {
	actual, valid := parseVersion(version)
	floor, ok := parseVersion(minimum)
	return valid && ok && slices.Compare(actual[:], floor[:]) >= 0
}

func engineRule(name string, minimum func(FleetPolicy) string) Rule {
	id := "pkg/" + name + "-engine"
	return Rule{
		ID:          id,
		Severity:    SeverityError,
		Description: "package.json engines." + name + " must declare the fleet minimum or newer",
		RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
			if repo.Package == nil || repo.Package.ParseErr != nil {
				return nil
			}
			got := repo.Package.Engines[name]
			want := minimum(hub.Policy)
			if version, ok := strings.CutPrefix(got, ">="); ok && meetsMinimum(version, want) {
				return nil
			}
			return []Finding{{
				Rule: id, Severity: SeverityError, Repo: repo.Name, File: repo.Package.RelPath,
				Message: fmt.Sprintf("engines.%s is %q, expected >=%s or newer", name, got, want),
				Hint:    fmt.Sprintf("set engines.%s to >=%s and refresh package-lock.json", name, want),
			}}
		},
	}
}

func packageRules() []Rule {
	return []Rule{
		{
			ID:          "pkg/zero-runtime-deps",
			Severity:    SeverityError,
			Description: "Customer sites and starter repos should avoid runtime npm dependencies",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.Package == nil || repo.Package.ParseErr != nil {
					return nil
				}
				if len(repo.Package.Dependencies) > 0 {
					var names []string
					for k := range repo.Package.Dependencies {
						names = append(names, k)
					}
					slices.Sort(names)
					return []Finding{{
						Rule:     "pkg/zero-runtime-deps",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  fmt.Sprintf("unexpected runtime dependencies: %s", strings.Join(names, ", ")),
						Hint:     "remove runtime npm packages from `dependencies` and use native Web/Worker APIs or @reai/site-sdk (keep build/CLI tools under `devDependencies`)",
					}}
				}
				return nil
			},
		},
		{
			ID:          "pkg/wrangler-version",
			Severity:    SeverityError,
			Description: "devDependencies.wrangler must be pinned to the fleet baseline version, unless the Worker deploys with sky",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.Package == nil || repo.Package.ParseErr != nil {
					return nil
				}
				got, ok := repo.Package.DevDependencies["wrangler"]
				if !ok && deploysWithSky(repo) {
					return nil
				}
				if !ok {
					return []Finding{{
						Rule:     "pkg/wrangler-version",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  "missing wrangler in devDependencies",
						Hint:     fmt.Sprintf(`add "wrangler": %q to devDependencies and refresh package-lock.json`, hub.Policy.WranglerVersion),
					}}
				}
				if got != hub.Policy.WranglerVersion {
					return []Finding{{
						Rule:     "pkg/wrangler-version",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  fmt.Sprintf("wrangler is %q, expected exact pin %q", got, hub.Policy.WranglerVersion),
						Hint:     fmt.Sprintf(`pin devDependencies.wrangler to %q (no ^ or ~) and run npm install`, hub.Policy.WranglerVersion),
					}}
				}
				return nil
			},
		},
		{
			ID:          "pkg/workers-types-version",
			Severity:    SeverityError,
			Description: "@cloudflare/workers-types (when present) must match the fleet baseline version",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.Package == nil || repo.Package.ParseErr != nil {
					return nil
				}
				got, ok := repo.Package.DevDependencies["@cloudflare/workers-types"]
				if !ok {
					return nil
				}
				trimmed := strings.TrimPrefix(got, "^")
				if trimmed != hub.Policy.WorkersTypesVersion {
					return []Finding{{
						Rule:     "pkg/workers-types-version",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  fmt.Sprintf("@cloudflare/workers-types is %q, expected %q", got, hub.Policy.WorkersTypesVersion),
						Hint:     fmt.Sprintf(`update devDependencies["@cloudflare/workers-types"] to %q and refresh package-lock.json`, hub.Policy.WorkersTypesVersion),
					}}
				}
				return nil
			},
		},
		engineRule("node", func(p FleetPolicy) string { return p.MinNodeVersion }),
		engineRule("npm", func(p FleetPolicy) string { return p.MinNpmVersion }),
		{
			ID:          "pkg/allow-scripts-workerd",
			Severity:    SeverityError,
			Description: "If allowScripts is configured, workerd version must match the current Wrangler runtime",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.Package == nil || repo.Package.ParseErr != nil || len(repo.Package.AllowScripts) == 0 {
					return nil
				}
				var out []Finding
				hasExpected := false
				expectedKey := "workerd@" + hub.Policy.ExpectedWorkerd
				for k := range repo.Package.AllowScripts {
					if k == expectedKey {
						hasExpected = true
					} else if strings.HasPrefix(k, "workerd@") {
						out = append(out, Finding{
							Rule:     "pkg/allow-scripts-workerd",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     repo.Package.RelPath,
							Message:  fmt.Sprintf("stale allowScripts entry %q (expected %q)", k, expectedKey),
							Hint:     fmt.Sprintf(`replace %q with %q: true in package.json allowScripts`, k, expectedKey),
						})
					}
				}
				if !hasExpected && !deploysWithSky(repo) {
					out = append(out, Finding{
						Rule:     "pkg/allow-scripts-workerd",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  fmt.Sprintf("allowScripts is missing %q", expectedKey),
						Hint:     fmt.Sprintf(`add %q: true to package.json allowScripts`, expectedKey),
					})
				}
				return out
			},
		},
		{
			ID:          "pkg/no-license-field",
			Severity:    SeverityError,
			Description: "Prohibit unused \"license\" field in private site package.json files",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.Package == nil || repo.Package.ParseErr != nil || repo.Package.License == "" {
					return nil
				}
				return []Finding{{
					Rule:     "pkg/no-license-field",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     repo.Package.RelPath,
					Message:  fmt.Sprintf("package.json declares unused \"license\": %q", repo.Package.License),
					Hint:     "remove the \"license\" field from package.json",
				}}
			},
		},
		{
			ID:          "pkg/private-and-esm",
			Severity:    SeverityError,
			Description: "Site repositories must declare \"private\": true and \"type\": \"module\" in package.json",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.AbsPath == "" || repo.Package == nil || repo.Package.ParseErr != nil {
					return nil
				}
				var out []Finding
				if !repo.Package.Private {
					out = append(out, Finding{
						Rule:     "pkg/private-and-esm",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  `package.json is missing "private": true`,
						Hint:     `add "private": true to package.json so site repos can never be accidentally published to npm`,
					})
				}
				if repo.Package.Type != "module" {
					out = append(out, Finding{
						Rule:     "pkg/private-and-esm",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  `package.json is missing "type": "module"`,
						Hint:     `set "type": "module" so all site scripts and Workers run as standard ESM`,
					})
				}
				return out
			},
		},
		{
			ID:          "pkg/lint-script",
			Severity:    SeverityError,
			Description: "Every site repository must ship tools/lint.mjs, declare a \"lint\" script, and invoke lint inside \"check\"",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.AbsPath == "" || repo.Package == nil || repo.Package.ParseErr != nil {
					return nil
				}
				var out []Finding
				if !repo.HasLintRunner {
					out = append(out, Finding{
						Rule:     "pkg/lint-script",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     "tools/lint.mjs",
						Message:  "missing tools/lint.mjs runner",
						Hint:     "copy tools/lint.mjs from beint-no/reai-site",
					})
				}
				lintScript := strings.TrimSpace(repo.Package.Scripts["lint"])
				if lintScript == "" {
					out = append(out, Finding{
						Rule:     "pkg/lint-script",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  `package.json scripts is missing "lint"`,
						Hint:     `add "lint": "node tools/lint.mjs" to package.json scripts`,
					})
				}
				checkScript := strings.TrimSpace(repo.Package.Scripts["check"])
				if checkScript == "" || !strings.Contains(checkScript, "lint") {
					out = append(out, Finding{
						Rule:     "pkg/lint-script",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     repo.Package.RelPath,
						Message:  `package.json "check" script must invoke lint`,
						Hint:     `set "check": "npm run lint && ..." in package.json so every pre-deploy check runs reai-site-lint`,
					})
				}
				return out
			},
		},
	}
}
