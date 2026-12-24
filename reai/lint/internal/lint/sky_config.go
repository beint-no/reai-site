package lint

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/beint-no/sky/pkg/config"
)

func isSkyConfig(w WranglerConfig) bool {
	return filepath.Base(w.RelPath) == "sky.toml"
}

// deploysWithSky reports whether the repository's Workers are deployed with sky, which needs no npm packages.
func deploysWithSky(repo *RepoContext) bool {
	for _, w := range repo.Wranglers {
		if isSkyConfig(w) {
			return true
		}
	}
	return false
}

func parseSkyConfig(rel, abs string, data []byte) WranglerConfig {
	cfg := WranglerConfig{RelPath: rel, AbsPath: abs, Raw: string(data), IsTemplate: strings.HasPrefix(rel, "templates/")}
	c, err := config.Load(abs)
	if err != nil {
		cfg.ParseErr = err
		return cfg
	}
	cfg.Name = c.Name
	cfg.AccountID = c.AccountID
	cfg.Main = c.Main
	cfg.CompatibilityDate = c.CompatibilityDate
	cfg.CompatibilityFlags = c.CompatibilityFlags
	cfg.WorkersDev = c.WorkersDev
	cfg.CronTriggers = c.Crons
	cfg.HasSendEmail = len(c.SendEmail) > 0
	cfg.HasKVNamespaces = len(c.KVNamespaces) > 0
	cfg.HasR2Buckets = len(c.R2Buckets) > 0
	cfg.HasRateLimits = len(c.RateLimits) > 0
	cfg.Vars = map[string]string{}
	for key, value := range c.Vars {
		cfg.Vars[key] = value
	}
	for key, value := range c.JSONVars {
		text, _ := json.Marshal(value)
		cfg.Vars[key] = string(text)
	}
	if c.Observability != nil {
		cfg.Observability = c.Observability.Enabled
	}
	if c.Placement != nil {
		cfg.PlacementMode = c.Placement.Mode
	}
	if a := c.Assets; a != nil {
		cfg.Assets = &WranglerAssets{Directory: a.Directory, Binding: a.Binding, NotFoundHandling: a.NotFoundHandling, HTMLHandling: a.HTMLHandling}
		if r := a.RunWorkerFirst; r != nil {
			cfg.Assets.RunWorkerFirst = r.All
			cfg.Assets.RunWorkerPaths = r.Patterns
			cfg.Assets.HasRunWorkerList = r.All == nil
		}
	}
	for _, db := range c.D1Databases {
		cfg.D1Databases = append(cfg.D1Databases, WranglerD1Database{Binding: db.Binding, DatabaseName: db.DatabaseName, DatabaseID: db.DatabaseID})
	}
	for _, domain := range c.Domains {
		cfg.Routes = append(cfg.Routes, WranglerRoute{Pattern: domain, CustomDomain: true})
	}
	for _, r := range c.Routes {
		cfg.Routes = append(cfg.Routes, WranglerRoute{Pattern: r.Pattern, ZoneName: r.ZoneName, ZoneID: r.ZoneID})
	}
	return cfg
}
