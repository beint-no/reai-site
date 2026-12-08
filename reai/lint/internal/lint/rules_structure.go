package lint

import (
	"crypto/sha256"
	"encoding/hex"
	jsonv2 "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func structureRules() []Rule {
	return []Rule{
		{
			ID:          "structure/agents-md",
			Severity:    SeverityError,
			Description: "Every site repository must have a root AGENTS.md documenting site kind, owners, and deploy steps",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.AbsPath == "" {
					return nil
				}
				for _, doc := range repo.AgentsDocs {
					if doc.RelPath == "AGENTS.md" {
						return nil
					}
				}
				return []Finding{{
					Rule:     "structure/agents-md",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     "AGENTS.md",
					Message:  "missing root AGENTS.md",
					Hint:     "add AGENTS.md at the repository root documenting tenant/site IDs, data owners, enabled services, and deploy commands (see customer-sites/AGENTS.md)",
				}}
			},
		},
		{
			ID:          "structure/site-client-path",
			Severity:    SeverityError,
			Description: "Site API repositories must place the generated client at reai/client/index.mjs (storefront URL routes stay flexible)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if !repo.HasSiteAPI() {
					return nil
				}
				for _, src := range repo.ClientSources {
					if src.RelPath == "reai/client/index.mjs" || strings.HasSuffix(src.RelPath, "/reai/client/index.mjs") {
						return nil
					}
				}
				return []Finding{{
					Rule:     "structure/site-client-path",
					Severity: SeverityError,
					Repo:     repo.Name,
					Message:  "Site API repository is missing the canonical client at reai/client/index.mjs",
					Hint:     "install @reai/site-sdk (`npm run sync:sdk` or `node tools/sync-sdk.mjs`) so the generated Site API client lives at reai/client/index.mjs",
				}}
			},
		},
		{
			ID:          "structure/no-legacy-packages-dir",
			Severity:    SeverityError,
			Description: "Prohibit legacy packages/reai-site-client and packages/reai-site-sdk directories; use the unified reai/ namespace",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.AbsPath == "" {
					return nil
				}
				var out []Finding
				for _, legacy := range []string{"packages/reai-site-sdk", "packages/reai-site-client"} {
					if _, err := os.Stat(filepath.Join(repo.AbsPath, filepath.FromSlash(legacy))); err == nil {
						out = append(out, Finding{
							Rule:     "structure/no-legacy-packages-dir",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     legacy,
							Message:  fmt.Sprintf("legacy shared library directory %q must be migrated to reai/", legacy),
							Hint:     "run `npm run sync:sdk` (or `node tools/sync-sdk.mjs`), update imports to `reai/sdk/index.mjs` / `reai/client/index.mjs`, and remove `packages/reai-site-*`",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "structure/wrangler-entrypoints",
			Severity:    SeverityError,
			Description: "Every non-template wrangler*.jsonc main entrypoint must exist on disk",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.AbsPath == "" {
					return nil
				}
				var out []Finding
				for _, w := range repo.Wranglers {
					if w.ParseErr != nil || w.IsTemplate || strings.TrimSpace(w.Main) == "" {
						continue
					}
					target := filepath.Join(filepath.Dir(w.AbsPath), filepath.FromSlash(w.Main))
					if _, err := os.Stat(target); err != nil {
						out = append(out, Finding{
							Rule:     "structure/wrangler-entrypoints",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     w.RelPath,
							Message:  fmt.Sprintf("wrangler main entrypoint %q does not exist on disk", w.Main),
							Hint:     fmt.Sprintf("fix \"main\" in %s or restore the missing Worker file at %s", w.RelPath, filepath.ToSlash(w.Main)),
						})
					}
				}
				return out
			},
		},
		{
			ID:          "sdk/manifest-integrity",
			Severity:    SeverityError,
			Description: "Verify vendored reai/ files match their reai/sdk/manifest.json SHA-256 checksums (prevents accidental per-site forks)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.AbsPath == "" {
					return nil
				}
				const manifestRel = "reai/sdk/manifest.json"
				manifestData, err := os.ReadFile(filepath.Join(repo.AbsPath, filepath.FromSlash(manifestRel)))
				if err != nil {
					return nil
				}
				var manifest struct {
					Version string            `json:"version"`
					Files   map[string]string `json:"files"`
				}
				if err := jsonv2.Unmarshal(manifestData, &manifest); err != nil {
					return []Finding{{
						Rule:     "sdk/manifest-integrity",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     manifestRel,
						Message:  "reai/sdk/manifest.json is not valid JSON",
						Hint:     "re-install @reai/site-sdk from a pinned GitHub Release with tools/sync-sdk.mjs",
					}}
				}
				var out []Finding
				for rel, expectedSha := range manifest.Files {
					data, err := os.ReadFile(filepath.Join(repo.AbsPath, filepath.FromSlash(rel)))
					if err != nil {
						out = append(out, Finding{
							Rule:     "sdk/manifest-integrity",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     rel,
							Message:  fmt.Sprintf("vendored reai/ file is missing (manifest v%s)", manifest.Version),
							Hint:     "re-install @reai/site-sdk from a pinned GitHub Release with tools/sync-sdk.mjs",
						})
						continue
					}
					sum := sha256.Sum256(data)
					if hex.EncodeToString(sum[:]) != expectedSha {
						out = append(out, Finding{
							Rule:     "sdk/manifest-integrity",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     rel,
							Message:  fmt.Sprintf("vendored reai/ file was modified locally (checksum mismatch vs reai/sdk/manifest.json v%s)", manifest.Version),
							Hint:     "do not fork reai/ files per site; pass options/callbacks from site code, or upstream changes to reai-site",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "structure/no-license-file",
			Severity:    SeverityError,
			Description: "Prohibit unused LICENSE files and font *-LICENSE.txt clutter in site repositories",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.LicenseFiles {
					if repo.Kind == "apps" && f == "LICENSE" {
						// The public app source is distributed under this license.
						continue
					}
					out = append(out, Finding{
						Rule:     "structure/no-license-file",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f,
						Message:  "unused license file committed in repository",
						Hint:     "delete unused LICENSE files; customer and template repositories do not ship LICENSE files",
					})
				}
				return out
			},
		},
		{
			ID:          "structure/no-gh-pages-leftovers",
			Severity:    SeverityError,
			Description: "Prohibit obsolete GitHub Pages files (.nojekyll, CNAME) in Cloudflare Workers site repositories",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.GHPagesFiles {
					out = append(out, Finding{
						Rule:     "structure/no-gh-pages-leftovers",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f,
						Message:  "obsolete GitHub Pages file in Cloudflare Workers site",
						Hint:     "remove .nojekyll / CNAME leftovers; domains and static assets are served by Cloudflare Workers",
					})
				}
				return out
			},
		},
		{
			ID:          "structure/gitignore-secrets",
			Severity:    SeverityError,
			Description: "Every site repository .gitignore must ignore .dev.vars, .wrangler, and node_modules",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.AbsPath == "" || repo.Package == nil {
					return nil
				}
				if repo.Gitignore == nil {
					return []Finding{{
						Rule:     "structure/gitignore-secrets",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     ".gitignore",
						Message:  "missing .gitignore",
						Hint:     "create .gitignore containing `.dev.vars`, `.wrangler/`, and `node_modules/` so local secrets and build artifacts are never committed",
					}}
				}
				var missing []string
				for _, req := range []string{".dev.vars", ".wrangler", "node_modules"} {
					if !strings.Contains(repo.Gitignore.Content, req) {
						missing = append(missing, req)
					}
				}
				if len(missing) > 0 {
					return []Finding{{
						Rule:     "structure/gitignore-secrets",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     ".gitignore",
						Message:  fmt.Sprintf(".gitignore is missing required ignore entries: %s", strings.Join(missing, ", ")),
						Hint:     "add .dev.vars, .wrangler, and node_modules to .gitignore so local secrets and build artifacts are never committed",
					}}
				}
				return nil
			},
		},
	}
}
