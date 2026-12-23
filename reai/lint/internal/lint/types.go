package lint

import (
	"path"
	"regexp"
	"strings"
)

// Severity distinguishes hard policy/correctness failures from advisory best-practice findings.
type Severity string

const (
	SeverityError Severity = "error"
	SeverityWarn  Severity = "warn"
)

// FleetPolicy holds the fleet-wide baseline versions and invariants checked across repositories.
type FleetPolicy struct {
	WranglerVersion     string
	WorkersTypesVersion string
	MinCompatDate       string
	ExpectedWorkerd     string
	MinNodeVersion      string
	MinNpmVersion       string
	DependabotCron      string
}

// DefaultPolicy returns the current Respiro customer-sites fleet baseline.
func DefaultPolicy() FleetPolicy {
	return FleetPolicy{
		WranglerVersion:     "4.176.0",
		WorkersTypesVersion: "5.20261217.1",
		MinCompatDate:       "2026-12-16",
		ExpectedWorkerd:     "1.20261216.1",
		MinNodeVersion:      "26.15.1",
		MinNpmVersion:       "12.2.3",
		DependabotCron:      "0 4 1 1,7 *",
	}
}

// Finding represents one concrete lint discrepancy.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Repo     string   `json:"repo"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
	Hint     string   `json:"hint,omitempty"`
}

// HubContext holds discovered state for the customer-sites operator hub and its submodules.
type HubContext struct {
	Root               string
	Policy             FleetPolicy
	Submodules         []SubmoduleInfo
	Repos              []*RepoContext
	UnmergedSubmodules []string
	GitIndexLoaded     bool
}

// SubmoduleInfo describes a submodule entry from .gitmodules and git ls-tree.
type SubmoduleInfo struct {
	Path         string
	URL          string
	Kind         string // "site" or "resource" from the hub
	PinnedSHA    string
	InGitmodules bool
	InGitIndex   bool
	OnDisk       bool
}

// WranglerAssets represents the `assets` block in wrangler.jsonc.
type WranglerAssets struct {
	Directory        string
	Binding          string
	NotFoundHandling string
	HTMLHandling     string
	RunWorkerFirst   *bool
	RunWorkerPaths   []string
	HasRunWorkerList bool
}

// WranglerD1Database represents a `d1_databases` binding in wrangler.jsonc.
type WranglerD1Database struct {
	Binding       string
	DatabaseName  string
	DatabaseID    string
	MigrationsDir string
}

// WranglerConfig is a parsed wrangler*.jsonc file.
type WranglerConfig struct {
	RelPath            string
	AbsPath            string
	Raw                string
	Name               string
	AccountID          string
	Main               string
	Schema             string
	CompatibilityDate  string
	CompatibilityFlags []string
	WorkersDev         *bool
	Observability      *bool
	Assets             *WranglerAssets
	D1Databases        []WranglerD1Database
	CronTriggers       []string
	HasSendEmail       bool
	HasKVNamespaces    bool
	HasR2Buckets       bool
	HasQueues          bool
	Routes             []WranglerRoute
	Vars               map[string]string
	PreviewVars        map[string]string
	HasPreviews        bool
	PlacementMode      string
	HasRateLimits      bool
	IsTemplate         bool
	IsLegacy           bool
	IsAlias            bool
	ParseErr           error
}

// WranglerRoute represents a route or custom_domain entry in wrangler.jsonc.
type WranglerRoute struct {
	Pattern      string
	CustomDomain bool
	ZoneName     string
	ZoneID       string
}

// PackageJSON is a parsed root package.json file.
type PackageJSON struct {
	RelPath         string
	Name            string
	Private         bool
	Type            string
	License         string
	Engines         map[string]string
	Dependencies    map[string]string
	DevDependencies map[string]string
	Scripts         map[string]string
	AllowScripts    map[string]bool
	ParseErr        error
}

// WorkflowFile represents a .github/workflows/*.yml file.
type WorkflowFile struct {
	RelPath string
	Content string
}

// SourceFile represents a relevant JS/MJS/TS/MD/CSS/HTML file read for inspection.
type SourceFile struct {
	RelPath string
	Content string
}

// PublicAsset describes a static image or font asset under a public/ directory.
type PublicAsset struct {
	RelPath string
	WebPath string
	Ext     string
	Size    int64
}

// RepoContext contains all discovered metadata for one child repository.
type RepoContext struct {
	Name                 string
	Path                 string
	AbsPath              string
	Kind                 string
	IsCustomer           bool
	Initialized          bool
	Package              *PackageJSON
	Wranglers            []WranglerConfig
	Workflows            []WorkflowFile
	Dependabot           *SourceFile
	WorkerSources        []SourceFile
	ClientSources        []SourceFile
	AgentsDocs           []SourceFile
	FrontendHTML         []SourceFile
	FrontendCSS          []SourceFile
	FrontendJS           []SourceFile
	RedirectsFiles       []SourceFile
	HeadersFiles         []SourceFile
	PublicJSONFiles      []SourceFile
	PublicSVGFiles       []SourceFile
	OversizedPublicFiles []PublicAsset
	// PublicFiles maps each discovered public root (e.g. "public" or "demo/public")
	// to the set of root-relative file paths ("/styles.css", "/assets/logo.svg") present on disk.
	PublicFiles   map[string]map[string]bool
	PublicAssets  []PublicAsset
	Gitignore     *SourceFile
	HasLintRunner bool
	LicenseFiles  []string
	GHPagesFiles  []string

	cachedWorkerCode          string
	cachedWorkerCodeLower     string
	cachedSiteWorkerCode      string
	cachedSiteWorkerCodeLower string
	cachedWorkerCodeReady     bool
	cachedActiveCode          map[string]string
	cachedActiveSiteCode      map[string]string
}

func isVendoredReaiPath(rel string) bool {
	cleaned := path.Clean(strings.ReplaceAll(rel, "\\", "/"))
	return strings.HasPrefix(cleaned, "reai/sdk/") || strings.HasPrefix(cleaned, "reai/client/")
}

// HasSiteAPI reports whether this repository uses the ReAI Site API.
func (r *RepoContext) HasSiteAPI() bool {
	if len(r.ClientSources) > 0 {
		return true
	}
	for _, w := range r.Wranglers {
		for k := range w.Vars {
			if strings.HasPrefix(k, "REAI_") && (r.Kind != "apps" || strings.HasPrefix(k, "REAI_SITE_")) {
				return true
			}
		}
		for k := range w.PreviewVars {
			if strings.HasPrefix(k, "REAI_") && (r.Kind != "apps" || strings.HasPrefix(k, "REAI_SITE_")) {
				return true
			}
		}
	}
	return false
}

// Finalize pre-computes combined Worker code once per repository so worker rules avoid repeated allocations.
func (r *RepoContext) Finalize() {
	if len(r.WorkerSources) == 0 {
		r.cachedWorkerCodeReady = true
		return
	}
	total := 0
	for _, s := range r.WorkerSources {
		total += len(s.RelPath) + len(s.Content) + 12
	}
	var b strings.Builder
	b.Grow(total)
	var siteB strings.Builder
	for _, s := range r.WorkerSources {
		b.WriteString("\n// FILE: ")
		b.WriteString(s.RelPath)
		b.WriteString("\n")
		b.WriteString(s.Content)
		if !isVendoredReaiPath(s.RelPath) {
			siteB.WriteString("\n// FILE: ")
			siteB.WriteString(s.RelPath)
			siteB.WriteString("\n")
			siteB.WriteString(s.Content)
		}
	}
	r.cachedWorkerCode = b.String()
	r.cachedWorkerCodeLower = strings.ToLower(r.cachedWorkerCode)
	r.cachedSiteWorkerCode = siteB.String()
	r.cachedSiteWorkerCodeLower = strings.ToLower(r.cachedSiteWorkerCode)
	r.cachedWorkerCodeReady = true
	if len(r.Wranglers) > 0 {
		r.cachedActiveCode = make(map[string]string, len(r.Wranglers))
		r.cachedActiveSiteCode = make(map[string]string, len(r.Wranglers))
		for _, w := range r.Wranglers {
			if w.ParseErr == nil && !w.IsLegacy && !w.IsAlias && !w.IsTemplate && w.Main != "" {
				key := w.RelPath + "|" + w.Main
				if _, exists := r.cachedActiveCode[key]; !exists {
					r.cachedActiveCode[key] = r.computeActiveWorkerCodeLower(w, false)
					r.cachedActiveSiteCode[key] = r.computeActiveWorkerCodeLower(w, true)
				}
			}
		}
	}
}

// SiteWorkerCode returns concatenated site-owned JS/MJS worker code, excluding vendored reai/sdk and reai/client files.
func (r *RepoContext) SiteWorkerCode() string {
	if r.cachedWorkerCodeReady {
		return r.cachedSiteWorkerCode
	}
	var b strings.Builder
	for _, s := range r.WorkerSources {
		if isVendoredReaiPath(s.RelPath) {
			continue
		}
		b.WriteString("\n// FILE: ")
		b.WriteString(s.RelPath)
		b.WriteString("\n")
		b.WriteString(s.Content)
	}
	return b.String()
}

// SiteWorkerCodeLower returns lowercased site-owned JS/MJS worker code (excluding vendored reai/sdk and reai/client).
func (r *RepoContext) SiteWorkerCodeLower() string {
	if r.cachedWorkerCodeReady {
		return r.cachedSiteWorkerCodeLower
	}
	return strings.ToLower(r.SiteWorkerCode())
}

// ActiveSiteWorkerCodeLower returns lowercased site-owned JS/MJS code reachable from w.Main,
// excluding vendored reai/sdk and reai/client internals so importing an unrelated SDK helper
// cannot accidentally satisfy security or caching rules.
func (r *RepoContext) ActiveSiteWorkerCodeLower(w WranglerConfig) string {
	if w.Main == "" || len(r.WorkerSources) == 0 {
		return r.SiteWorkerCodeLower()
	}
	if r.cachedActiveSiteCode != nil {
		if cached, ok := r.cachedActiveSiteCode[w.RelPath+"|"+w.Main]; ok {
			return cached
		}
	}
	return r.computeActiveWorkerCodeLower(w, true)
}

// AllWorkerCode returns concatenated JS/MJS worker code (cached when Finalize was called).
func (r *RepoContext) AllWorkerCode() string {
	if r.cachedWorkerCodeReady {
		return r.cachedWorkerCode
	}
	var b strings.Builder
	for _, s := range r.WorkerSources {
		b.WriteString("\n// FILE: ")
		b.WriteString(s.RelPath)
		b.WriteString("\n")
		b.WriteString(s.Content)
	}
	return b.String()
}

// AllWorkerCodeLower returns lowercased concatenated JS/MJS worker code (cached when Finalize was called).
func (r *RepoContext) AllWorkerCodeLower() string {
	if r.cachedWorkerCodeReady {
		return r.cachedWorkerCodeLower
	}
	return strings.ToLower(r.AllWorkerCode())
}

var relativeJSImportRe = regexp.MustCompile(`(?m)(?:from|import)\s*\(?\s*["'](\.[^"']+)["']`)

// ActiveWorkerCodeLower returns lowercased JS/MJS code reachable from w.Main via relative imports.
// Falls back to AllWorkerCodeLower if w.Main is empty or not present in WorkerSources.
func (r *RepoContext) ActiveWorkerCodeLower(w WranglerConfig) string {
	if w.Main == "" || len(r.WorkerSources) == 0 {
		return r.AllWorkerCodeLower()
	}
	if r.cachedActiveCode != nil {
		if cached, ok := r.cachedActiveCode[w.RelPath+"|"+w.Main]; ok {
			return cached
		}
	}
	return r.computeActiveWorkerCodeLower(w, false)
}

func (r *RepoContext) computeActiveWorkerCodeLower(w WranglerConfig, siteOnly bool) string {
	byPath := make(map[string]SourceFile, len(r.WorkerSources))
	for _, s := range r.WorkerSources {
		byPath[path.Clean(strings.ReplaceAll(s.RelPath, "\\", "/"))] = s
	}
	baseDir := path.Dir(strings.ReplaceAll(w.RelPath, "\\", "/"))
	entry := path.Clean(path.Join(baseDir, strings.ReplaceAll(w.Main, "\\", "/")))
	if _, ok := byPath[entry]; !ok {
		if siteOnly {
			return r.SiteWorkerCodeLower()
		}
		return r.AllWorkerCodeLower()
	}

	visited := map[string]bool{entry: true}
	queue := []string{entry}
	var b strings.Builder
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if siteOnly && isVendoredReaiPath(cur) {
			continue
		}
		sf := byPath[cur]
		b.WriteString("\n// FILE: ")
		b.WriteString(sf.RelPath)
		b.WriteString("\n")
		b.WriteString(sf.Content)

		dir := path.Dir(cur)
		for _, m := range relativeJSImportRe.FindAllStringSubmatch(sf.Content, -1) {
			if len(m) < 2 {
				continue
			}
			target := path.Clean(path.Join(dir, m[1]))
			candidates := []string{target, target + ".js", target + ".mjs", target + "/index.mjs", target + "/index.js"}
			for _, cand := range candidates {
				if _, ok := byPath[cand]; ok && !visited[cand] {
					if siteOnly && isVendoredReaiPath(cand) {
						continue
					}
					visited[cand] = true
					queue = append(queue, cand)
					break
				}
			}
		}
	}
	return strings.ToLower(b.String())
}

// Rule defines a single pluggable lint check.
type Rule struct {
	ID          string
	Severity    Severity
	Description string
	LiveOnly    bool
	LinksOnly   bool
	RunHub      func(hub *HubContext) []Finding
	RunRepo     func(hub *HubContext, repo *RepoContext) []Finding
}
