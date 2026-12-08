package lint

import (
	"runtime"
	"sort"
	"strings"
	"sync"
)

// Options controls which rules and repositories are evaluated.
type Options struct {
	RepoFilter string
	RulePrefix string
	Live       bool
	CheckLinks bool
}

// AllRules returns every registered lint rule in deterministic order.
// To add a new rule, register it in the appropriate rules_*.go file.
func AllRules() []Rule {
	var all []Rule
	all = append(all, hubRules()...)
	all = append(all, structureRules()...)
	all = append(all, wranglerRules()...)
	all = append(all, packageRules()...)
	all = append(all, ciRules()...)
	all = append(all, workerRules()...)
	all = append(all, frontendRules()...)
	all = append(all, assetRules()...)
	all = append(all, linkRules()...)
	all = append(all, liveRules()...)
	return all
}

func familyEnabled(familyPrefix, rulePrefix string) bool {
	if rulePrefix == "" {
		return true
	}
	return strings.HasPrefix(rulePrefix, familyPrefix) || strings.HasPrefix(familyPrefix, rulePrefix)
}

// Run evaluates all matching rules against the discovered hub in parallel and returns sorted findings.
func Run(hub *HubContext, opts Options) []Finding {
	all := AllRules()
	var hubRuleList []Rule
	var repoRuleList []Rule

	for _, rule := range all {
		if rule.LiveOnly && !opts.Live {
			continue
		}
		if rule.LinksOnly && !opts.CheckLinks {
			continue
		}
		if opts.RulePrefix != "" && !strings.HasPrefix(rule.ID, opts.RulePrefix) {
			continue
		}
		if rule.RunHub != nil && (opts.RepoFilter == "" || opts.RepoFilter == "customer-sites") {
			hubRuleList = append(hubRuleList, rule)
		}
		if rule.RunRepo != nil {
			repoRuleList = append(repoRuleList, rule)
		}
	}

	runCSS := familyEnabled("css/", opts.RulePrefix)
	runHTML := familyEnabled("html/", opts.RulePrefix)
	runJS := familyEnabled("js/", opts.RulePrefix)

	var targetRepos []*RepoContext
	for _, repo := range hub.Repos {
		if !repo.Initialized {
			continue
		}
		if opts.RepoFilter != "" && repo.Name != opts.RepoFilter {
			continue
		}
		targetRepos = append(targetRepos, repo)
	}

	var (
		mu       sync.Mutex
		findings []Finding
		wg       sync.WaitGroup
	)
	appendFindings := func(batch []Finding) {
		if len(batch) == 0 {
			return
		}
		mu.Lock()
		findings = append(findings, batch...)
		mu.Unlock()
	}

	// Run hub-level rules concurrently alongside repo-level workers.
	if len(hubRuleList) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var local []Finding
			for _, rule := range hubRuleList {
				local = append(local, rule.RunHub(hub)...)
			}
			appendFindings(local)
		}()
	}

	if len(targetRepos) > 0 && (len(repoRuleList) > 0 || runCSS || runHTML || runJS) {
		workers := min(runtime.GOMAXPROCS(0), len(targetRepos))
		if workers < 1 {
			workers = 1
		}
		jobs := make(chan *RepoContext, len(targetRepos))
		for _, repo := range targetRepos {
			jobs <- repo
		}
		close(jobs)

		wg.Add(workers)
		for range workers {
			go func() {
				defer wg.Done()
				var local []Finding
				for repo := range jobs {
					for _, rule := range repoRuleList {
						local = append(local, rule.RunRepo(hub, repo)...)
					}
					if runCSS {
						local = append(local, runCSSBatch(repo, opts.RulePrefix)...)
					}
					if runHTML {
						local = append(local, runHTMLBatch(repo, opts.RulePrefix)...)
					}
					if runJS {
						local = append(local, runJSBatch(repo, opts.RulePrefix)...)
					}
				}
				appendFindings(local)
			}()
		}
	}

	wg.Wait()

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Severity != findings[j].Severity {
			return findings[i].Severity == SeverityError
		}
		if findings[i].Repo != findings[j].Repo {
			return findings[i].Repo < findings[j].Repo
		}
		if findings[i].Rule != findings[j].Rule {
			return findings[i].Rule < findings[j].Rule
		}
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Message < findings[j].Message
	})

	return findings
}
