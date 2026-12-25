package main

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/beint-no/reai-site/reai/lint/internal/lint"
)

// Version is overridden at release build time via -ldflags "-X main.Version=...".
var Version = "dev"

func readDomains(file string) (map[string][]string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	domains := map[string][]string{}
	for line := range strings.Lines(string(data)) {
		if fields := strings.Fields(line); len(fields) == 2 {
			domains[fields[0]] = append(domains[fields[0]], fields[1])
		}
	}
	return domains, nil
}

func main() {
	var (
		rootFlag    = flag.String("root", "", "Path to customer-sites root (auto-detected if omitted)")
		dirFlag     = flag.String("dir", "", "Lint a single standalone site repository directory without requiring the hub")
		htmlDirFlag = flag.String("rendered-html", "", "Directory of additional rendered HTML pages, relative to the deployed web root (with -dir)")
		repoFlag    = flag.String("repo", "", "Filter to a single repository name (e.g. budmates)")
		ruleFlag    = flag.String("rule", "", "Filter to rules matching prefix (e.g. ci/ or worker/hsts)")
		liveFlag    = flag.Bool("live", false, "Also run live HTTP checks against deployed domains and workers.dev URLs")
		domainsFlag = flag.String("domains", "", "With -live: file with a repository name and a live domain per line, for domains wrangler.jsonc does not list")
		linksFlag   = flag.Bool("links", false, "Also check external https:// links in HTML for 404/410/NXDOMAIN (network)")
		jsonFlag    = flag.Bool("json", false, "Emit findings as JSON")
		listRules   = flag.Bool("list-rules", false, "List all registered lint rules and exit")
		failOnWarn  = flag.Bool("fail-on-warn", false, "Exit non-zero on warnings as well as errors")
		versionFlag = flag.Bool("version", false, "Print version and exit")
	)
	flag.Parse()

	if *versionFlag {
		fmt.Println(Version)
		return
	}

	if *listRules {
		for _, r := range lint.AllRules() {
			mode := "static"
			if r.LiveOnly {
				mode = "live"
			} else if r.LinksOnly {
				mode = "links"
			}
			fmt.Printf("%-34s [%-5s %-6s] %s\n", r.ID, r.Severity, mode, r.Description)
		}
		return
	}

	start := time.Now()
	var (
		hub *lint.HubContext
		err error
	)
	if *dirFlag != "" {
		hub, err = lint.DiscoverSingleRepo(*dirFlag, lint.DefaultPolicy())
		if err == nil && *htmlDirFlag != "" {
			err = hub.Repos[0].AddRenderedHTML(*htmlDirFlag)
		}
	} else {
		if *htmlDirFlag != "" {
			fmt.Fprintln(os.Stderr, "reai-site-lint: -rendered-html requires -dir")
			os.Exit(2)
		}
		root := *rootFlag
		if root == "" {
			cwd, wdErr := os.Getwd()
			if wdErr != nil {
				fmt.Fprintf(os.Stderr, "reai-site-lint: %v\n", wdErr)
				os.Exit(2)
			}
			root, err = lint.FindHubRoot(cwd)
			if err != nil {
				fmt.Fprintf(os.Stderr, "reai-site-lint: %v\n", err)
				os.Exit(2)
			}
		}
		hub, err = lint.DiscoverHub(root, lint.DefaultPolicy())
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "reai-site-lint: %v\n", err)
		os.Exit(2)
	}

	if *domainsFlag != "" {
		if hub.LiveDomains, err = readDomains(*domainsFlag); err != nil {
			fmt.Fprintf(os.Stderr, "reai-site-lint: %v\n", err)
			os.Exit(2)
		}
	}

	findings := lint.Run(hub, lint.Options{
		RepoFilter: *repoFlag,
		RulePrefix: *ruleFlag,
		Live:       *liveFlag,
		CheckLinks: *linksFlag,
	})

	errCount := 0
	warnCount := 0
	for _, f := range findings {
		if f.Severity == lint.SeverityError {
			errCount++
		} else {
			warnCount++
		}
	}

	elapsedMs := float64(time.Since(start).Microseconds()) / 1000.0
	if *jsonFlag {
		payload := struct {
			Root       string         `json:"root"`
			Repos      int            `json:"repos"`
			Errors     int            `json:"errors"`
			Warnings   int            `json:"warnings"`
			DurationMs float64        `json:"durationMs"`
			Findings   []lint.Finding `json:"findings"`
		}{
			Root:       hub.Root,
			Repos:      len(hub.Repos),
			Errors:     errCount,
			Warnings:   warnCount,
			DurationMs: elapsedMs,
			Findings:   findings,
		}
		_ = jsonv2.MarshalWrite(os.Stdout, payload, jsontext.WithIndent("  "))
		_, _ = os.Stdout.WriteString("\n")
	} else {
		for _, f := range findings {
			loc := f.Repo
			if f.File != "" {
				loc += ":" + f.File
				if f.Line > 0 {
					loc += fmt.Sprintf(":%d", f.Line)
				}
			}
			fmt.Printf("[%-5s] %-34s %s — %s\n", f.Severity, f.Rule, loc, f.Message)
			if f.Hint != "" {
				fmt.Printf("        hint: %s\n", f.Hint)
			}
		}
		fmt.Printf("\nChecked %d repositories in %.1fms: %d error(s), %d warning(s)\n", len(hub.Repos), elapsedMs, errCount, warnCount)
	}

	if errCount > 0 || (*failOnWarn && warnCount > 0) {
		os.Exit(1)
	}
}
