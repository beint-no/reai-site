package lint

import (
	"bufio"
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

const hubDirectory = "customer-sites"

// FindHubRoot locates the operator hub in the enclosing ReAI checkout.
func FindHubRoot(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	dir := abs
	for {
		hub := filepath.Join(dir, hubDirectory)
		if _, err := os.Stat(filepath.Join(hub, "resources", "reai-site", "reai", "lint", "go.mod")); err == nil {
			return hub, nil
		}
		if _, err := os.Stat(filepath.Join(hub, "tools", "reai-site-lint", "go.mod")); err == nil {
			return hub, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find ReAI's %s directory from %s", hubDirectory, start)
		}
		dir = parent
	}
}

// DiscoverHub scans ReAI's .gitmodules, tracked gitlinks, and child checkouts.
func DiscoverHub(root string, policy FleetPolicy) (*HubContext, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	hub := &HubContext{
		Root:   root,
		Policy: policy,
	}

	gitmodules, err := parseGitmodules(filepath.Join(filepath.Dir(root), ".gitmodules"))
	if err != nil {
		return nil, err
	}
	gitlinks, unmerged, indexOK := readHubGitIndex(root)
	if indexOK {
		hub.UnmergedSubmodules = unmerged
		hub.GitIndexLoaded = true
	} else {
		gitlinks = readGitlinks(root)
	}

	seen := map[string]*SubmoduleInfo{}
	ensure := func(rel string) *SubmoduleInfo {
		if info, ok := seen[rel]; ok {
			return info
		}
		kind := "site"
		if strings.HasPrefix(rel, "resources/") {
			kind = "resource"
		}
		info := &SubmoduleInfo{Path: rel, Kind: kind}
		seen[rel] = info
		return info
	}

	for path, url := range gitmodules {
		relativePath, inHub := strings.CutPrefix(path, hubDirectory+"/")
		if !inHub {
			continue
		}
		info := ensure(relativePath)
		info.URL = url
		info.InGitmodules = true
	}
	for path, sha := range gitlinks {
		info := ensure(path)
		info.PinnedSHA = sha
		info.InGitIndex = true
	}
	for _, parent := range []string{"sites", "resources"} {
		entries, err := os.ReadDir(filepath.Join(root, parent))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(parent, e.Name()))
			info := ensure(rel)
			info.OnDisk = true
		}
	}

	paths := make([]string, 0, len(seen))
	for p := range seen {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var toDiscover []SubmoduleInfo
	for _, p := range paths {
		info := seen[p]
		hub.Submodules = append(hub.Submodules, *info)
		if info.OnDisk {
			toDiscover = append(toDiscover, *info)
		}
	}

	// Discover all on-disk repositories concurrently using a bounded worker pool.
	repos := make([]*RepoContext, len(toDiscover))
	workers := min(runtime.GOMAXPROCS(0), len(toDiscover))
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan int, len(toDiscover))
	for i := range toDiscover {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for idx := range jobs {
				repos[idx] = discoverRepo(root, toDiscover[idx])
			}
		}()
	}
	wg.Wait()
	hub.Repos = repos

	return hub, nil
}

func parseGitmodules(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	res := map[string]string{}
	var curPath, curURL string
	flush := func() {
		if curPath != "" {
			res[curPath] = curURL
		}
		curPath, curURL = "", ""
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[submodule ") {
			flush()
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			switch k {
			case "path":
				curPath = filepath.ToSlash(v)
			case "url":
				curURL = v
			}
		}
	}
	flush()
	return res, scanner.Err()
}

func readGitlinks(root string) map[string]string {
	res := map[string]string{}
	cmd := exec.Command("git", "-C", root, "ls-tree", "-r", "HEAD", "--", "sites", "resources")
	out, err := cmd.Output()
	if err != nil {
		return res
	}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		meta, path, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) == 3 && fields[0] == "160000" && fields[1] == "commit" {
			res[filepath.ToSlash(path)] = fields[2]
		}
	}
	return res
}

// DiscoverSingleRepo inspects one standalone repository directory without requiring
// the enclosing ReAI customer-sites hub (for build-time checks inside individual repos).
func DiscoverSingleRepo(dir string, policy FleetPolicy) (*HubContext, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", abs)
	}
	sub := SubmoduleInfo{
		Path:   filepath.Base(abs),
		Kind:   "site",
		OnDisk: true,
	}
	repo := discoverRepoAt(abs, sub)
	return &HubContext{
		Root:   abs,
		Policy: policy,
		Repos:  []*RepoContext{repo},
	}, nil
}

// AddRenderedHTML adds offline snapshots of pages served by a Worker. Map filenames to
// their deployed paths so the ordinary HTML rules can resolve references to static assets.
func (repo *RepoContext) AddRenderedHTML(dir string) error {
	root := "public"
	if repo.Kind == "apps" {
		root = "web/public"
	}
	return filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, file)
		if err != nil {
			return err
		}
		slashRel := filepath.ToSlash(rel)
		if repo.PublicFiles[root] == nil {
			repo.PublicFiles[root] = map[string]bool{}
		}
		repo.PublicFiles[root]["/"+slashRel] = true
		if filepath.Ext(file) != ".html" {
			return nil
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		repo.FrontendHTML = append(repo.FrontendHTML, SourceFile{
			RelPath: filepath.ToSlash(filepath.Join(root, rel)),
			Content: string(data),
		})
		return nil
	})
}

func discoverRepo(hubRoot string, sub SubmoduleInfo) *RepoContext {
	return discoverRepoAt(filepath.Join(hubRoot, filepath.FromSlash(sub.Path)), sub)
}

func discoverRepoAt(abs string, sub SubmoduleInfo) *RepoContext {
	name := filepath.Base(sub.Path)
	repo := &RepoContext{
		Name:        name,
		Path:        sub.Path,
		AbsPath:     abs,
		Kind:        sub.Kind,
		IsCustomer:  sub.Kind == "site",
		PublicFiles: map[string]map[string]bool{},
	}

	entries, err := os.ReadDir(abs)
	if err == nil && len(entries) > 0 {
		repo.Initialized = true
	}
	if !repo.Initialized {
		return repo
	}

	if data, err := os.ReadFile(filepath.Join(abs, "package.json")); err == nil {
		repo.Package = parsePackageJSON("package.json", data)
		if repo.Package.Name == "reai-site" {
			repo.Kind = "resource"
			repo.IsCustomer = false
		}
	}
	if data, err := os.ReadFile(filepath.Join(abs, "web", "package.json")); err == nil {
		pkg := parsePackageJSON("web/package.json", data)
		if pkg.Name == "reai-apps-web" {
			repo.Kind = "apps"
			repo.IsCustomer = false
			repo.Package = pkg
		}
	}

	for _, depName := range []string{".github/dependabot.yml", ".github/dependabot.yaml"} {
		if data, err := os.ReadFile(filepath.Join(abs, filepath.FromSlash(depName))); err == nil {
			repo.Dependabot = &SourceFile{RelPath: depName, Content: string(data)}
			break
		}
	}
	if data, err := os.ReadFile(filepath.Join(abs, ".gitignore")); err == nil {
		repo.Gitignore = &SourceFile{RelPath: ".gitignore", Content: string(data)}
	}
	if _, err := os.Stat(filepath.Join(abs, "tools", "lint.mjs")); err == nil {
		repo.HasLintRunner = true
	}

	wfDir := filepath.Join(abs, ".github", "workflows")
	if wfEntries, err := os.ReadDir(wfDir); err == nil {
		for _, e := range wfEntries {
			if e.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext != ".yml" && ext != ".yaml" {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(".github", "workflows", e.Name()))
			if data, err := os.ReadFile(filepath.Join(wfDir, e.Name())); err == nil {
				repo.Workflows = append(repo.Workflows, WorkflowFile{RelPath: rel, Content: string(data)})
			}
		}
	}

	_ = filepath.WalkDir(abs, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			if repo.Kind == "apps" && filepath.Dir(p) == abs && d.Name() != "web" {
				return filepath.SkipDir
			}
			switch d.Name() {
			case "dist", "build", "coverage":
				// Generated output is not linted, but under public/ it is still deployed and linkable.
				if rel, err := filepath.Rel(abs, p); err == nil {
					repo.addPublicFiles(abs, filepath.ToSlash(rel))
				}
				return filepath.SkipDir
			case ".git", "node_modules", ".wrangler", ".cloudflare", ".lyn", ".idea":
				return filepath.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(abs, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if repo.Kind == "apps" && strings.HasPrefix(rel, "web/layouts/") {
			// Lyn templates contain source directives. Inspect the generated HTML in web/public.
			return nil
		}
		base := d.Name()
		ext := strings.ToLower(filepath.Ext(base))
		lowerBase := strings.ToLower(base)
		if lowerBase == "license" || lowerBase == "license.md" || lowerBase == "license.txt" || strings.HasSuffix(lowerBase, "-license.txt") {
			repo.LicenseFiles = append(repo.LicenseFiles, rel)
		}
		if base == ".nojekyll" || base == "CNAME" {
			repo.GHPagesFiles = append(repo.GHPagesFiles, rel)
		}

		if pubRoot, webPath, inPublic := splitPublicPath(rel); inPublic {
			if repo.PublicFiles[pubRoot] == nil {
				repo.PublicFiles[pubRoot] = map[string]bool{}
			}
			repo.PublicFiles[pubRoot][webPath] = true
			var fileSize int64 = -1
			if isSizedRasterExt(ext) || ext == ".svg" || !isTrackedAssetExt(ext) {
				if fi, err := d.Info(); err == nil {
					fileSize = fi.Size()
					if fileSize > 25*1024*1024 {
						repo.OversizedPublicFiles = append(repo.OversizedPublicFiles, PublicAsset{
							RelPath: rel,
							WebPath: webPath,
							Ext:     ext,
							Size:    fileSize,
						})
					}
				}
			}
			if isTrackedAssetExt(ext) {
				var sz int64
				if fileSize >= 0 {
					sz = fileSize
				} else if fi, err := d.Info(); err == nil {
					sz = fi.Size()
					if sz > 25*1024*1024 {
						repo.OversizedPublicFiles = append(repo.OversizedPublicFiles, PublicAsset{
							RelPath: rel,
							WebPath: webPath,
							Ext:     ext,
							Size:    sz,
						})
					}
				}
				repo.PublicAssets = append(repo.PublicAssets, PublicAsset{
					RelPath: rel,
					WebPath: webPath,
					Ext:     ext,
					Size:    sz,
				})
			}
			if !strings.HasSuffix(rel, ".test.js") && !strings.HasSuffix(rel, ".test.mjs") {
				switch ext {
				case ".html":
					if data, err := os.ReadFile(p); err == nil {
						repo.FrontendHTML = append(repo.FrontendHTML, SourceFile{RelPath: rel, Content: string(data)})
					}
				case ".css":
					if data, err := os.ReadFile(p); err == nil {
						repo.FrontendCSS = append(repo.FrontendCSS, SourceFile{RelPath: rel, Content: string(data)})
					}
				case ".js", ".mjs":
					if repo.Kind == "apps" && strings.HasPrefix(webPath, "/app/shared/vendor/") {
						return nil
					}
					if data, err := os.ReadFile(p); err == nil {
						repo.FrontendJS = append(repo.FrontendJS, SourceFile{RelPath: rel, Content: string(data)})
					}
				case ".json", ".webmanifest":
					if data, err := os.ReadFile(p); err == nil {
						repo.PublicJSONFiles = append(repo.PublicJSONFiles, SourceFile{RelPath: rel, Content: string(data)})
					}
				case ".svg":
					if data, err := os.ReadFile(p); err == nil {
						repo.PublicSVGFiles = append(repo.PublicSVGFiles, SourceFile{RelPath: rel, Content: string(data)})
					}
				}
				switch base {
				case "_redirects":
					if data, err := os.ReadFile(p); err == nil {
						repo.RedirectsFiles = append(repo.RedirectsFiles, SourceFile{RelPath: rel, Content: string(data)})
					}
				case "_headers":
					if data, err := os.ReadFile(p); err == nil {
						repo.HeadersFiles = append(repo.HeadersFiles, SourceFile{RelPath: rel, Content: string(data)})
					}
				}
			}
			return nil
		}

		switch {
		case strings.HasPrefix(base, "wrangler") && (strings.HasSuffix(base, ".jsonc") || strings.HasSuffix(base, ".json")):
			if data, err := os.ReadFile(p); err == nil {
				repo.Wranglers = append(repo.Wranglers, parseWranglerJSONC(rel, p, data))
			}
		case base == "sky.toml":
			if data, err := os.ReadFile(p); err == nil {
				repo.Wranglers = append(repo.Wranglers, parseSkyConfig(rel, p, data))
			}
		case base == "AGENTS.md":
			if data, err := os.ReadFile(p); err == nil {
				repo.AgentsDocs = append(repo.AgentsDocs, SourceFile{RelPath: rel, Content: string(data)})
			}
		case rel == "reai/client/index.mjs" || strings.HasSuffix(rel, "/reai/client/index.mjs") || strings.HasSuffix(rel, "reai-site-client/client.mjs") || strings.HasSuffix(rel, "reai-site-client/client.js"):
			if data, err := os.ReadFile(p); err == nil {
				repo.ClientSources = append(repo.ClientSources, SourceFile{RelPath: rel, Content: string(data)})
			}
		case isWorkerSourcePath(rel):
			if data, err := os.ReadFile(p); err == nil {
				repo.WorkerSources = append(repo.WorkerSources, SourceFile{RelPath: rel, Content: string(data)})
			}
		case ext == ".html":
			if data, err := os.ReadFile(p); err == nil {
				repo.FrontendHTML = append(repo.FrontendHTML, SourceFile{RelPath: rel, Content: string(data)})
			}
		case ext == ".css":
			if data, err := os.ReadFile(p); err == nil {
				repo.FrontendCSS = append(repo.FrontendCSS, SourceFile{RelPath: rel, Content: string(data)})
			}
		}
		return nil
	})

	sort.Slice(repo.Wranglers, func(i, j int) bool { return repo.Wranglers[i].RelPath < repo.Wranglers[j].RelPath })
	sort.Slice(repo.Workflows, func(i, j int) bool { return repo.Workflows[i].RelPath < repo.Workflows[j].RelPath })
	sort.Slice(repo.WorkerSources, func(i, j int) bool { return repo.WorkerSources[i].RelPath < repo.WorkerSources[j].RelPath })
	sort.Slice(repo.FrontendHTML, func(i, j int) bool { return repo.FrontendHTML[i].RelPath < repo.FrontendHTML[j].RelPath })
	sort.Slice(repo.FrontendCSS, func(i, j int) bool { return repo.FrontendCSS[i].RelPath < repo.FrontendCSS[j].RelPath })
	sort.Slice(repo.FrontendJS, func(i, j int) bool { return repo.FrontendJS[i].RelPath < repo.FrontendJS[j].RelPath })
	sort.Slice(repo.RedirectsFiles, func(i, j int) bool { return repo.RedirectsFiles[i].RelPath < repo.RedirectsFiles[j].RelPath })
	sort.Slice(repo.HeadersFiles, func(i, j int) bool { return repo.HeadersFiles[i].RelPath < repo.HeadersFiles[j].RelPath })
	sort.Slice(repo.PublicJSONFiles, func(i, j int) bool { return repo.PublicJSONFiles[i].RelPath < repo.PublicJSONFiles[j].RelPath })
	sort.Slice(repo.PublicSVGFiles, func(i, j int) bool { return repo.PublicSVGFiles[i].RelPath < repo.PublicSVGFiles[j].RelPath })
	sort.Slice(repo.OversizedPublicFiles, func(i, j int) bool {
		return repo.OversizedPublicFiles[i].RelPath < repo.OversizedPublicFiles[j].RelPath
	})
	sort.Slice(repo.PublicAssets, func(i, j int) bool { return repo.PublicAssets[i].RelPath < repo.PublicAssets[j].RelPath })
	repo.Finalize()

	return repo
}

// addPublicFiles records the files under dir as existing web paths without linting them.
func (repo *RepoContext) addPublicFiles(abs, dir string) {
	if _, inPublic := publicRootOf(dir); !inPublic {
		return
	}
	_ = filepath.WalkDir(filepath.Join(abs, filepath.FromSlash(dir)), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(abs, p)
		if err != nil {
			return nil
		}
		if pubRoot, webPath, ok := splitPublicPath(filepath.ToSlash(rel)); ok {
			if repo.PublicFiles[pubRoot] == nil {
				repo.PublicFiles[pubRoot] = map[string]bool{}
			}
			repo.PublicFiles[pubRoot][webPath] = true
		}
		return nil
	})
}

func isTrackedAssetExt(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".avif", ".svg", ".bmp", ".tif", ".tiff", ".gif", ".ttf", ".otf", ".eot", ".woff", ".woff2":
		return true
	}
	return false
}

func isSizedRasterExt(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".avif":
		return true
	}
	return false
}

// publicRootOf returns the enclosing public directory prefix (e.g. "public" or "demo/public")
// without allocating a web-root string.
func publicRootOf(rel string) (string, bool) {
	if strings.HasPrefix(rel, "public/") {
		return "public", true
	}
	if idx := strings.Index(rel, "/public/"); idx != -1 {
		return rel[:idx+len("/public")], true
	}
	return "", false
}

// splitPublicPath splits a repo-relative path inside any "public/" directory into
// its public root (e.g. "public" or "demo/public") and web-root path (e.g. "/styles.css").
func splitPublicPath(rel string) (pubRoot, webPath string, ok bool) {
	if strings.HasPrefix(rel, "public/") {
		return "public", "/" + strings.TrimPrefix(rel, "public/"), true
	}
	if idx := strings.Index(rel, "/public/"); idx != -1 {
		return rel[:idx+len("/public")], "/" + rel[idx+len("/public/"):], true
	}
	return "", "", false
}

func isWorkerSourcePath(rel string) bool {
	if strings.HasSuffix(rel, ".test.js") || strings.HasSuffix(rel, ".test.mjs") || strings.HasSuffix(rel, ".type-test.mjs") || strings.HasSuffix(rel, ".d.ts") {
		return false
	}
	if strings.HasPrefix(rel, "tools/") || strings.HasPrefix(rel, ".github/") || strings.HasPrefix(rel, "scripts/") || strings.Contains(rel, "/tools/") || strings.Contains(rel, "/.github/") {
		return false
	}
	ext := filepath.Ext(rel)
	if ext != ".js" && ext != ".mjs" {
		return false
	}
	base := filepath.Base(rel)
	if strings.Contains(base, "worker") || strings.Contains(base, "routes") || strings.Contains(base, "market") || strings.Contains(base, "redirect") || strings.Contains(base, "checkout") || strings.Contains(base, "storefront") {
		return true
	}
	if strings.HasPrefix(rel, "src/") || strings.HasPrefix(rel, "web/worker/") || strings.HasPrefix(rel, "lib/") || strings.HasPrefix(rel, "packages/") || strings.HasPrefix(rel, "reai/sdk/") || strings.HasPrefix(rel, "demo/src/") || strings.HasPrefix(rel, "templates/") {
		return true
	}
	return false
}

func parsePackageJSON(rel string, data []byte) *PackageJSON {
	var raw struct {
		Name            string            `json:"name"`
		Private         bool              `json:"private"`
		Type            string            `json:"type"`
		License         string            `json:"license"`
		Engines         map[string]string `json:"engines"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
		Scripts         map[string]string `json:"scripts"`
		AllowScripts    map[string]bool   `json:"allowScripts"`
	}
	pkg := &PackageJSON{RelPath: rel}
	if err := jsonv2.Unmarshal(data, &raw); err != nil {
		pkg.ParseErr = err
		return pkg
	}
	pkg.Name = raw.Name
	pkg.Private = raw.Private
	pkg.Type = strings.TrimSpace(raw.Type)
	pkg.License = strings.TrimSpace(raw.License)
	pkg.Engines = raw.Engines
	pkg.Dependencies = raw.Dependencies
	pkg.DevDependencies = raw.DevDependencies
	pkg.Scripts = raw.Scripts
	pkg.AllowScripts = raw.AllowScripts
	return pkg
}

// varStrings flattens wrangler vars, which may be text or any JSON value, to strings.
func varStrings(vars map[string]jsontext.Value) map[string]string {
	if vars == nil {
		return nil
	}
	out := make(map[string]string, len(vars))
	for key, value := range vars {
		var text string
		if jsonv2.Unmarshal(value, &text) != nil {
			text = string(value)
		}
		out[key] = text
	}
	return out
}

func parseWranglerJSONC(rel, abs string, data []byte) WranglerConfig {
	cfg := WranglerConfig{
		RelPath:    rel,
		AbsPath:    abs,
		Raw:        string(data),
		IsTemplate: strings.HasPrefix(rel, "templates/"),
		IsLegacy:   strings.Contains(rel, "legacy"),
		IsAlias:    strings.Contains(rel, "alias"),
	}

	var raw struct {
		Schema             string                    `json:"$schema"`
		Name               string                    `json:"name"`
		AccountID          string                    `json:"account_id"`
		Main               string                    `json:"main"`
		CompatibilityDate  string                    `json:"compatibility_date"`
		CompatibilityFlags []string                  `json:"compatibility_flags"`
		WorkersDev         *bool                     `json:"workers_dev"`
		Vars               map[string]jsontext.Value `json:"vars"`
		Observability      *struct {
			Enabled *bool `json:"enabled"`
		} `json:"observability"`
		Placement *struct {
			Mode string `json:"mode"`
		} `json:"placement"`
		Previews *struct {
			Vars map[string]jsontext.Value `json:"vars"`
		} `json:"previews"`
		Assets *struct {
			Directory        string         `json:"directory"`
			Binding          string         `json:"binding"`
			NotFoundHandling string         `json:"not_found_handling"`
			HTMLHandling     string         `json:"html_handling"`
			RunWorkerFirst   jsontext.Value `json:"run_worker_first"`
		} `json:"assets"`
		D1Databases []struct {
			Binding       string `json:"binding"`
			DatabaseName  string `json:"database_name"`
			DatabaseID    string `json:"database_id"`
			MigrationsDir string `json:"migrations_dir"`
		} `json:"d1_databases"`
		Triggers *struct {
			Crons []string `json:"crons"`
		} `json:"triggers"`
		SendEmail    []jsontext.Value `json:"send_email"`
		KVNamespaces []jsontext.Value `json:"kv_namespaces"`
		R2Buckets    []jsontext.Value `json:"r2_buckets"`
		Queues       jsontext.Value   `json:"queues"`
		RateLimits   []jsontext.Value `json:"ratelimits"`
		Routes       []jsontext.Value `json:"routes"`
	}

	if err := UnmarshalJSONC(data, &raw); err != nil {
		cfg.ParseErr = err
		return cfg
	}

	cfg.Schema = raw.Schema
	cfg.Name = raw.Name
	cfg.AccountID = raw.AccountID
	cfg.Main = raw.Main
	cfg.CompatibilityDate = raw.CompatibilityDate
	cfg.CompatibilityFlags = raw.CompatibilityFlags
	cfg.WorkersDev = raw.WorkersDev
	cfg.Vars = varStrings(raw.Vars)
	if raw.Observability != nil && raw.Observability.Enabled != nil {
		cfg.Observability = raw.Observability.Enabled
	}
	if raw.Placement != nil {
		cfg.PlacementMode = raw.Placement.Mode
	}
	if raw.Previews != nil {
		cfg.HasPreviews = true
		cfg.PreviewVars = varStrings(raw.Previews.Vars)
	}
	if raw.Assets != nil {
		a := &WranglerAssets{
			Directory:        strings.TrimSpace(raw.Assets.Directory),
			Binding:          strings.TrimSpace(raw.Assets.Binding),
			NotFoundHandling: strings.TrimSpace(raw.Assets.NotFoundHandling),
			HTMLHandling:     strings.TrimSpace(raw.Assets.HTMLHandling),
		}
		if len(raw.Assets.RunWorkerFirst) > 0 {
			var b bool
			var list []string
			if jsonv2.Unmarshal(raw.Assets.RunWorkerFirst, &b) == nil {
				a.RunWorkerFirst = &b
			} else if jsonv2.Unmarshal(raw.Assets.RunWorkerFirst, &list) == nil {
				a.HasRunWorkerList = true
				a.RunWorkerPaths = list
			}
		}
		cfg.Assets = a
	}
	for _, db := range raw.D1Databases {
		cfg.D1Databases = append(cfg.D1Databases, WranglerD1Database{
			Binding:       strings.TrimSpace(db.Binding),
			DatabaseName:  strings.TrimSpace(db.DatabaseName),
			DatabaseID:    strings.TrimSpace(db.DatabaseID),
			MigrationsDir: strings.TrimSpace(db.MigrationsDir),
		})
	}
	if raw.Triggers != nil {
		for _, c := range raw.Triggers.Crons {
			cfg.CronTriggers = append(cfg.CronTriggers, strings.TrimSpace(c))
		}
	}
	cfg.HasSendEmail = len(raw.SendEmail) > 0
	cfg.HasKVNamespaces = len(raw.KVNamespaces) > 0
	cfg.HasR2Buckets = len(raw.R2Buckets) > 0
	cfg.HasQueues = len(raw.Queues) > 0 && strings.TrimSpace(string(raw.Queues)) != "null"
	cfg.HasRateLimits = len(raw.RateLimits) > 0

	for _, r := range raw.Routes {
		var str string
		if jsonv2.Unmarshal(r, &str) == nil && str != "" {
			cfg.Routes = append(cfg.Routes, WranglerRoute{Pattern: str})
			continue
		}
		var obj struct {
			Pattern      string `json:"pattern"`
			CustomDomain bool   `json:"custom_domain"`
			ZoneName     string `json:"zone_name"`
			ZoneID       string `json:"zone_id"`
		}
		if jsonv2.Unmarshal(r, &obj) == nil && obj.Pattern != "" {
			cfg.Routes = append(cfg.Routes, WranglerRoute{
				Pattern:      obj.Pattern,
				CustomDomain: obj.CustomDomain,
				ZoneName:     obj.ZoneName,
				ZoneID:       obj.ZoneID,
			})
		}
	}

	return cfg
}
