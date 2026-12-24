package lint

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	inlineBranchesRe = regexp.MustCompile(`^push:\s*\{.*\bbranches:\s*\[([^\]]*)\]`)
	actionUsesRe     = regexp.MustCompile(`(?m)^\s*-?\s*uses:\s*([^\s#]+)`)
	hexSHARe         = regexp.MustCompile(`^[0-9a-f]{40}$`)
	nodeVersionRe    = regexp.MustCompile(`(?m)^\s*node-version:\s*["']?([0-9.]+)`)
	onInlineEventsRe = regexp.MustCompile(`(?m)^(?:on|"on"|'on'):\s*\[([^\]]+)\]`)
	onSingleEventRe  = regexp.MustCompile(`(?m)^(?:on|"on"|'on'):[ \t]*([a-zA-Z0-9_-]+)[ \t\r]*(?:#.*)?$`)
)

// Public customer repositories have free GitHub Actions minutes, so any trigger is fine.
var publicAutoActionsRepos = map[string]bool{
	"evensensolution-as-modchronos": true,
	"new-movements":                 true,
	"reai-as-reop":                  true,
	"tezzy-as-tezzy-no":             true,
}

func isPublicAutoActionsRepo(repo *RepoContext) bool {
	if publicAutoActionsRepos[repo.Name] {
		return true
	}
	if repo.Package != nil && (repo.Package.Name == "new-movements" || repo.Package.Name == "modchronos") {
		return true
	}
	for _, w := range repo.Wranglers {
		if w.Name == "modchronos" || w.Name == "newmovements-storefront" {
			return true
		}
	}
	return false
}

func callsSharedBuild(workflow string) bool {
	return strings.Contains(workflow, "beint-no/reai-site/.github/workflows/build-storefront.yml@")
}

func ciRules() []Rule {
	return []Rule{
		{
			ID:          "ci/manual-only",
			Severity:    SeverityError,
			Description: "Private customer-site GitHub Actions workflows must trigger only on main-branch push, workflow_dispatch, or repository_dispatch (no feature-branch push or schedule; pull_request only for the shared build that deploys previews)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if !repo.IsCustomer || isPublicAutoActionsRepo(repo) {
					return nil
				}
				var out []Finding
				for _, wf := range repo.Workflows {
					triggers := parseWorkflowTriggers(wf.Content)
					for _, t := range triggers {
						if t == "workflow_dispatch" || t == "repository_dispatch" {
							continue
						}
						if t == "push" && isPushRestrictedToMain(wf.Content) {
							continue
						}
						if t == "pull_request" && callsSharedBuild(wf.Content) {
							continue
						}
						out = append(out, Finding{
							Rule:     "ci/manual-only",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     wf.RelPath,
							Message:  fmt.Sprintf("automatic trigger %q violates private Actions policy", t),
							Hint:     "use `workflow_dispatch:`, `repository_dispatch:`, or `push: { branches: [main] }` (private customer repos must not trigger on feature-branch pushes, pull_request, or schedule)",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "ci/managed-push-main",
			Severity:    SeverityError,
			Description: "ReAI-managed storefront deploy workflows must trigger on push to main so merged PRs deploy automatically",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, wf := range repo.Workflows {
					if !callsSharedBuild(wf.Content) {
						continue
					}
					triggers := parseWorkflowTriggers(wf.Content)
					hasPush := false
					for _, t := range triggers {
						if t == "push" {
							hasPush = true
							break
						}
					}
					if !hasPush || !isPushRestrictedToMain(wf.Content) {
						out = append(out, Finding{
							Rule:     "ci/managed-push-main",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     wf.RelPath,
							Message:  "managed storefront deploy workflow is missing `push: { branches: [main] }`",
							Hint:     "add `push:\\n    branches: [main]` under `on:` so merges to main deploy automatically",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "ci/pinned-actions",
			Severity:    SeverityError,
			Description: "All GitHub Actions uses: references must be pinned to a full 40-char commit SHA",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, wf := range repo.Workflows {
					for _, m := range actionUsesRe.FindAllStringSubmatch(wf.Content, -1) {
						ref := strings.Trim(m[1], "\"'")
						if strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "docker://") {
							continue
						}
						_, sha, ok := strings.Cut(ref, "@")
						if !ok || !hexSHARe.MatchString(sha) {
							out = append(out, Finding{
								Rule:     "ci/pinned-actions",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     wf.RelPath,
								Message:  fmt.Sprintf("action %q is not pinned to a 40-char commit SHA", ref),
								Hint:     "pin every `uses:` to its full 40-char commit SHA with a version comment (e.g. `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`)",
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "ci/node-version",
			Severity:    SeverityError,
			Description: "Workflow node-version must meet the fleet Node minimum",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, wf := range repo.Workflows {
					for _, m := range nodeVersionRe.FindAllStringSubmatch(wf.Content, -1) {
						if !meetsMinimum(m[1], hub.Policy.MinNodeVersion) {
							out = append(out, Finding{
								Rule:     "ci/node-version",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     wf.RelPath,
								Message:  fmt.Sprintf("workflow uses node-version %s, expected >=%s", m[1], hub.Policy.MinNodeVersion),
								Hint:     fmt.Sprintf("set `node-version: \"%s\"` in actions/setup-node to match package.json engines.node", hub.Policy.MinNodeVersion),
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "ci/dependabot-policy",
			Severity:    SeverityError,
			Description: "Dependabot must run twice a year (0 4 1 1,7 *) and watch exactly what the repo uses: workflows and npm packages",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				file, content := ".github/dependabot.yml", ""
				if repo.Dependabot != nil {
					file, content = repo.Dependabot.RelPath, repo.Dependabot.Content
				}
				var out []Finding
				report := func(severity Severity, message, hint string) {
					out = append(out, Finding{Rule: "ci/dependabot-policy", Severity: severity, Repo: repo.Name, File: file, Message: message, Hint: hint})
				}
				hasPackages := repo.Package != nil && len(repo.Package.Dependencies)+len(repo.Package.DevDependencies) > 0
				for _, ecosystem := range []struct {
					name string
					used bool
				}{{"npm", hasPackages}, {"github-actions", len(repo.Workflows) > 0}} {
					entry := "package-ecosystem: " + ecosystem.name
					if watched := strings.Contains(content, entry); ecosystem.used && !watched {
						report(SeverityError, "does not watch "+ecosystem.name, fmt.Sprintf("add `%s` as in beint-no/reai-site", entry))
					} else if watched && !ecosystem.used {
						report(SeverityWarn, "watches "+ecosystem.name+", which the repo does not use", fmt.Sprintf("remove the `%s` entry, or the file if it is the only one", entry))
					}
				}
				if repo.Dependabot != nil && !strings.Contains(content, hub.Policy.DependabotCron) {
					report(SeverityError, fmt.Sprintf("missing twice-yearly cron schedule %q", hub.Policy.DependabotCron),
						fmt.Sprintf("set `schedule: { interval: cron, cronjob: %q }` in .github/dependabot.yml", hub.Policy.DependabotCron))
				}
				if strings.Contains(content, "dependency-type: development") || strings.Contains(content, `dependency-type: "development"`) {
					report(SeverityError, "Dependabot npm group restricts to development dependencies only",
						"replace `dependency-type: development` with `patterns: ['*']` so all npm dependencies stay updated")
				}
				return out
			},
		},
	}
}

// isWorkflowOnKey reports whether a comment-free or commented top-level line opens the `on:` block.
func isWorkflowOnKey(line string) bool {
	line, _, _ = strings.Cut(line, " #")
	switch strings.TrimSpace(line) {
	case "on:", `"on":`, "'on':":
		return true
	}
	return false
}

func parseWorkflowTriggers(yaml string) []string {
	if m := onInlineEventsRe.FindStringSubmatch(yaml); len(m) == 2 {
		parts := strings.Split(m[1], ",")
		var out []string
		for _, p := range parts {
			if t := strings.Trim(strings.TrimSpace(p), "\"'"); t != "" {
				out = append(out, t)
			}
		}
		return out
	}
	if m := onSingleEventRe.FindStringSubmatch(yaml); len(m) == 2 {
		return []string{strings.TrimSpace(m[1])}
	}

	var triggers []string
	lines := strings.Split(yaml, "\n")
	inOn := false
	childIndent := -1
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if !inOn {
			if indent == 0 && isWorkflowOnKey(trimmed) {
				inOn = true
			}
			continue
		}
		if indent == 0 && !strings.HasPrefix(trimmed, "- ") {
			break
		}
		if childIndent == -1 {
			childIndent = indent
		}
		if indent == childIndent {
			key, _, isMapping := strings.Cut(trimmed, ":")
			item, isItem := strings.CutPrefix(key, "- ")
			if isMapping || isItem {
				item, _, _ = strings.Cut(item, " #")
				key = strings.Trim(strings.TrimSpace(item), "\"'")
				if key != "" {
					triggers = append(triggers, key)
				}
			}
		}
	}
	return triggers
}

// isPushRestrictedToMain reports whether the workflow's `on.push` block explicitly restricts
// `branches` to only `main` (or `master`), preventing WIP feature-branch pushes from running Actions.
func isPushRestrictedToMain(yaml string) bool {
	lines := strings.Split(yaml, "\n")
	inOn := false
	inPush := false
	pushIndent := -1
	inBranches := false
	branchesIndent := -1
	var branches []string

	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if idx := strings.Index(trimmed, " #"); idx >= 0 {
			trimmed = strings.TrimSpace(trimmed[:idx])
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if !inOn {
			if indent == 0 && isWorkflowOnKey(trimmed) {
				inOn = true
			}
			continue
		}
		if indent == 0 {
			break
		}
		if !inPush {
			if trimmed == "push:" || strings.HasPrefix(trimmed, "push:") {
				inPush = true
				pushIndent = indent
				if m := inlineBranchesRe.FindStringSubmatch(trimmed); m != nil {
					branch := strings.Trim(strings.TrimSpace(m[1]), "\"'")
					return branch == "main" || branch == "master"
				}
			}
			continue
		}
		if indent <= pushIndent {
			break
		}
		if !inBranches {
			if rest, ok := strings.CutPrefix(trimmed, "branches:"); ok {
				rest = strings.TrimSpace(rest)
				if strings.HasPrefix(rest, "[") && strings.HasSuffix(rest, "]") {
					inner := strings.TrimSpace(rest[1 : len(rest)-1])
					for _, item := range strings.Split(inner, ",") {
						b := strings.Trim(strings.TrimSpace(item), "\"'")
						if b != "" {
							branches = append(branches, b)
						}
					}
					break
				}
				inBranches = true
				branchesIndent = indent
			}
			continue
		}
		if indent <= branchesIndent {
			break
		}
		if item, ok := strings.CutPrefix(trimmed, "-"); ok {
			b := strings.Trim(strings.TrimSpace(item), "\"'")
			if b != "" {
				branches = append(branches, b)
			}
		}
	}
	if len(branches) != 1 {
		return false
	}
	return branches[0] == "main" || branches[0] == "master"
}
