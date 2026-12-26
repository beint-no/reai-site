package lint

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	jsonv2 "encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var staticLocalAssetRefRe = regexp.MustCompile(`(?i)\b(?:src|href)\s*=\s*["'](/[^"'#?]+\.(?:avif|webp|png|jpe?g|svg|css|js|mjs|woff2))["']`)

const (
	oversizedImageBytes = 500 * 1024 // 500 KB
	maxCSSBytes         = 150 * 1024 // 150 KB (inspired by Shopify Theme Check AssetSizeCSS)
	maxJSBytes          = 100 * 1024 // 100 KB (inspired by Shopify Theme Check AssetSizeJavaScript)
)

// isSocialOrFavicon reports whether relPath is a favicon, app icon, web manifest icon,
// Open Graph / social preview card, or email-client image (e.g. email-logo.png) where
// PNG/JPEG compatibility is intentionally required instead of AVIF.
func isSocialOrFavicon(relPath string) bool {
	if containsFoldASCII(relPath, "/email/") || containsFoldASCII(relPath, "/emails/") {
		return true
	}
	base := relPath
	if idx := strings.LastIndexByte(base, '/'); idx >= 0 {
		base = base[idx+1:]
	}
	if containsFoldASCII(base, "favicon") ||
		hasPrefixFoldASCII(base, "apple-touch-icon") ||
		hasPrefixFoldASCII(base, "mask-icon") ||
		hasPrefixFoldASCII(base, "mstile") ||
		hasPrefixFoldASCII(base, "android-chrome") ||
		hasPrefixFoldASCII(base, "manifest") {
		return true
	}
	if len(base) >= 3 && hasPrefixFoldASCII(base, "og") && (base[2] == '-' || base[2] == '_' || base[2] == '.') {
		return true
	}
	if len(base) >= 7 && hasPrefixFoldASCII(base, "social") && (base[6] == '-' || base[6] == '_' || base[6] == '.') {
		return true
	}
	if len(base) >= 6 && hasPrefixFoldASCII(base, "email") && (base[5] == '-' || base[5] == '_' || base[5] == '.') {
		return true
	}
	if len(base) >= 5 && hasPrefixFoldASCII(base, "mail") && (base[4] == '-' || base[4] == '_' || base[4] == '.') {
		return true
	}
	if len(base) >= 11 && hasPrefixFoldASCII(base, "newsletter") && (base[10] == '-' || base[10] == '_' || base[10] == '.') {
		return true
	}
	if len(base) >= 6 && hasPrefixFoldASCII(base, "icon-") && base[5] >= '0' && base[5] <= '9' {
		return true
	}
	return false
}

// buildAvifMasterSet builds an O(1)-lookup set of source paths backed by sibling .avif renditions
// (both direct "hero.avif" -> "hero" stem and responsive "hero.jpg.1440.<hash>.avif" -> "hero.jpg").
func buildAvifMasterSet(assets []PublicAsset) (directAvif map[string]bool, renditionMasters map[string]bool) {
	for _, a := range assets {
		if a.Ext != ".avif" {
			continue
		}
		if directAvif == nil {
			directAvif = make(map[string]bool, 8)
		}
		directAvif[a.RelPath] = true
		// Match "<source.ext>.<width>.<hash>.avif" (e.g. "hero.jpg.1440.deadbeef.avif").
		for _, srcExt := range [...]string{".jpg.", ".jpeg.", ".png.", ".webp."} {
			if idx := indexFoldASCII(a.RelPath, srcExt); idx > 0 {
				if renditionMasters == nil {
					renditionMasters = make(map[string]bool, 8)
				}
				renditionMasters[a.RelPath[:idx+len(srcExt)-1]] = true
				break
			}
		}
	}
	return directAvif, renditionMasters
}

func hasAvifSiblingFast(a PublicAsset, directAvif, renditionMasters map[string]bool) bool {
	if len(directAvif) == 0 {
		return false
	}
	if renditionMasters[a.RelPath] {
		return true
	}
	stem := a.RelPath[:len(a.RelPath)-len(a.Ext)]
	return directAvif[stem+".avif"]
}

// findLegacyLibrary scans s with zero allocations for lazysizes, jquery(.min).js, or moment(.min).js.
func findLegacyLibrary(s string) (string, int) {
	if idx := indexFoldASCII(s, "lazysizes"); idx >= 0 {
		return s[idx : idx+len("lazysizes")], idx
	}
	for _, lib := range [...]string{"jquery", "moment"} {
		for i := 0; i < len(s); {
			rel := indexFoldASCII(s[i:], lib)
			if rel < 0 {
				break
			}
			pos := i + rel
			rest := s[pos+len(lib):]
			if hasPrefixFoldASCII(rest, ".min.js") {
				return s[pos : pos+len(lib)+7], pos
			}
			if hasPrefixFoldASCII(rest, ".js") {
				return s[pos : pos+len(lib)+3], pos
			}
			i = pos + len(lib)
		}
	}
	return "", -1
}

// isKebabFilename reports whether base matches ^[a-z0-9][a-z0-9.-]*$ with zero allocations.
func isKebabFilename(base string) bool {
	if len(base) == 0 {
		return false
	}
	c0 := base[0]
	if !((c0 >= 'a' && c0 <= 'z') || (c0 >= '0' && c0 <= '9')) {
		return false
	}
	for i := 1; i < len(base); i++ {
		c := base[i]
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

func assetRules() []Rule {
	return []Rule{
		{
			ID:          "assets/kebab-case-filename",
			Severity:    SeverityError,
			Description: "Require lowercase ASCII kebab-case filenames (^[a-z0-9][a-z0-9.-]*$) for public images, fonts, CSS, and JS",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				checkPath := func(relPath string) {
					base := relPath
					if idx := strings.LastIndexByte(base, '/'); idx >= 0 {
						base = base[idx+1:]
					}
					if !isKebabFilename(base) {
						out = append(out, Finding{
							Rule:     "assets/kebab-case-filename",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     relPath,
							Message:  fmt.Sprintf("filename %q is not lowercase ASCII kebab-case", base),
							Hint:     "rename using only lowercase letters, digits, hyphens (-), and dots (.) to avoid case-sensitivity 404s and URL encoding bugs",
						})
					}
				}
				for _, a := range repo.PublicAssets {
					checkPath(a.RelPath)
				}
				for _, f := range repo.FrontendCSS {
					checkPath(f.RelPath)
				}
				for _, f := range repo.FrontendJS {
					checkPath(f.RelPath)
				}
				return out
			},
		},
		{
			ID:          "assets/no-legacy-bitmap",
			Severity:    SeverityError,
			Description: "Prohibit obsolete bitmap/animation formats (.bmp, .tif, .tiff, .gif) under public/",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, a := range repo.PublicAssets {
					switch a.Ext {
					case ".bmp", ".tif", ".tiff", ".gif":
						out = append(out, Finding{
							Rule:     "assets/no-legacy-bitmap",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     a.RelPath,
							Message:  fmt.Sprintf("uses obsolete image format %q", a.Ext),
							Hint:     "convert static images to .avif (or .svg for vectors) and animations to muted <video>",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "assets/no-empty-web-assets",
			Severity:    SeverityError,
			Description: "Prohibit empty (0-byte or whitespace-only) CSS, JS, MJS, and HTML files under public/ (prevents accidental asset truncation)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				check := func(files []SourceFile) {
					for _, f := range files {
						if len(strings.TrimSpace(f.Content)) == 0 {
							out = append(out, Finding{
								Rule:     "assets/no-empty-web-assets",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Message:  "web asset file is empty (0 bytes or whitespace-only)",
								Hint:     "restore the intended file contents or delete the unused empty file so visitors do not receive a blank stylesheet, script, or page",
							})
						}
					}
				}
				check(repo.FrontendCSS)
				check(repo.FrontendJS)
				check(repo.FrontendHTML)
				return out
			},
		},
		{
			ID:          "assets/max-css-size",
			Severity:    SeverityError,
			Description: "Enforce a 150 KB size budget on public CSS stylesheets (inspired by Shopify Theme Check AssetSizeCSS)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.FrontendCSS {
					if len(f.Content) > maxCSSBytes {
						out = append(out, Finding{
							Rule:     "assets/max-css-size",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Message:  fmt.Sprintf("stylesheet is %d KB (exceeds 150 KB budget)", len(f.Content)/1024),
							Hint:     "split route-specific CSS or remove unused styles to keep first paint fast",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "assets/max-js-size",
			Severity:    SeverityError,
			Description: "Enforce a 100 KB size budget on public browser JS files (inspired by Shopify Theme Check AssetSizeJavaScript)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.FrontendJS {
					if len(f.Content) > maxJSBytes {
						out = append(out, Finding{
							Rule:     "assets/max-js-size",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Message:  fmt.Sprintf("browser script is %d KB (exceeds 100 KB budget)", len(f.Content)/1024),
							Hint:     "split scripts per route or move logic server-side into the Worker to keep INP/TBT fast",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "assets/no-legacy-libraries",
			Severity:    SeverityError,
			Description: "Prohibit legacy browser libraries (lazysizes, jQuery, Moment.js) in public HTML and JS",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				check := func(files []SourceFile) {
					for _, f := range files {
						if matched, off := findLegacyLibrary(f.Content); matched != "" {
							out = append(out, Finding{
								Rule:     "assets/no-legacy-libraries",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNumberAt(f.Content, off),
								Message:  fmt.Sprintf("references legacy library %q", matched),
								Hint:     "use native browser APIs (<img loading=\"lazy\">, querySelector, fetch, Intl.DateTimeFormat / Temporal) instead",
							})
						}
					}
				}
				check(repo.FrontendHTML)
				check(repo.FrontendJS)
				return out
			},
		},
		{
			ID:          "assets/prefer-avif",
			Severity:    SeverityError,
			Description: "Require AVIF over JPEG, PNG, and WebP for web raster images under public/ (excluding favicons, OG cards, SVG-backed email/brand logos, and AVIF-backed masters)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.PublicAssets) == 0 {
					return nil
				}
				directAvif, renditionMasters := buildAvifMasterSet(repo.PublicAssets)
				svgWebPaths := map[string]bool{}
				for _, files := range repo.PublicFiles {
					for wp := range files {
						if strings.HasSuffix(strings.ToLower(wp), ".svg") {
							svgWebPaths[wp[:len(wp)-4]] = true
						}
					}
				}
				var nonAvif []string
				for _, a := range repo.PublicAssets {
					switch a.Ext {
					case ".jpg", ".jpeg", ".png", ".webp":
						webStem := a.WebPath[:len(a.WebPath)-len(a.Ext)]
						if isSocialOrFavicon(a.RelPath) || hasAvifSiblingFast(a, directAvif, renditionMasters) || (a.Ext == ".png" && svgWebPaths[webStem]) {
							continue
						}
						nonAvif = append(nonAvif, a.RelPath)
					}
				}
				if len(nonAvif) == 0 {
					return nil
				}
				examples := nonAvif
				if len(examples) > 3 {
					examples = examples[:3]
				}
				return []Finding{{
					Rule:     "assets/prefer-avif",
					Severity: SeverityError,
					Repo:     repo.Name,
					Message:  fmt.Sprintf("%d non-AVIF raster image(s) under public/ (e.g. %s)", len(nonAvif), strings.Join(examples, ", ")),
					Hint:     "convert web raster images to .avif (e.g. `magick in.webp tmp.png && avifenc -q 62 -s 6 tmp.png out.avif`), update HTML/CSS/JS references, and delete legacy .jpg/.png/.webp files (keep PNG/JPEG only for favicons, og:image cards, or email-* assets)",
				}}
			},
		},
		{
			ID:          "assets/no-oversized-image",
			Severity:    SeverityError,
			Description: "Prohibit raster images larger than 500 KB under public/ that hurt LCP and bandwidth (excluding AVIF-backed source masters)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.PublicAssets) == 0 {
					return nil
				}
				var directAvif, renditionMasters map[string]bool
				var avifSetBuilt bool
				var out []Finding
				for _, a := range repo.PublicAssets {
					switch a.Ext {
					case ".jpg", ".jpeg", ".png", ".webp", ".avif":
						if a.Size > oversizedImageBytes {
							if a.Ext != ".avif" {
								if !avifSetBuilt {
									directAvif, renditionMasters = buildAvifMasterSet(repo.PublicAssets)
									avifSetBuilt = true
								}
								if hasAvifSiblingFast(a, directAvif, renditionMasters) {
									continue
								}
							}
							out = append(out, Finding{
								Rule:     "assets/no-oversized-image",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     a.RelPath,
								Message:  fmt.Sprintf("raster image is %d KB (exceeds 500 KB budget)", a.Size/1024),
								Hint:     "resize to display dimensions and re-encode as .avif (quality ~60-70) to protect LCP",
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "assets/no-duplicate-font",
			Severity:    SeverityError,
			Description: "Prohibit the same font file under several names, which browsers download once per name; a variable font needs one @font-face with a weight range",
			RunRepo: func(_ *HubContext, repo *RepoContext) []Finding {
				return findDuplicateFonts(repo)
			},
		},
		{
			ID:          "assets/prefer-woff2-fonts",
			Severity:    SeverityError,
			Description: "Prohibit legacy webfont formats (.ttf, .otf, .eot, .woff) under public/; use .woff2",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, a := range repo.PublicAssets {
					switch a.Ext {
					case ".ttf", ".otf", ".eot", ".woff":
						out = append(out, Finding{
							Rule:     "assets/prefer-woff2-fonts",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     a.RelPath,
							Message:  fmt.Sprintf("uses legacy webfont format %q", a.Ext),
							Hint:     "convert to .woff2 (30%+ smaller with universal modern browser support) and drop legacy font files",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "assets/local-refs-case-match",
			Severity:    SeverityError,
			Description: "Static asset references in HTML/Worker markup must match on-disk public/ filenames case-sensitively (prevents Cloudflare Workers 404s on macOS)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if len(repo.PublicFiles) == 0 {
					return nil
				}
				exactAll := map[string]bool{}
				lowerToExact := map[string]string{}
				for _, files := range repo.PublicFiles {
					for p := range files {
						exactAll[p] = true
						lowerToExact[strings.ToLower(p)] = p
					}
				}
				var out []Finding
				checkFiles := func(files []SourceFile) {
					for _, f := range files {
						if !strings.Contains(f.Content, `="/`) && !strings.Contains(f.Content, `='/`) {
							continue
						}
						for m := range staticLocalAssetRefRe.AllStringSubmatchIndex(f.Content) {
							ref := f.Content[m[2]:m[3]]
							if strings.Contains(ref, "${") || strings.Contains(ref, "{{") {
								continue
							}
							if exactAll[ref] {
								continue
							}
							if actual, ok := lowerToExact[strings.ToLower(ref)]; ok {
								out = append(out, Finding{
									Rule:     "assets/local-refs-case-match",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineNumberAt(f.Content, m[2]),
									Message:  fmt.Sprintf("asset reference %q differs in case from on-disk file %q (will 404 on Cloudflare Workers)", ref, actual),
									Hint:     fmt.Sprintf("update the reference to %q", actual),
								})
							}
						}
					}
				}
				checkFiles(repo.FrontendHTML)
				checkFiles(repo.WorkerSources)
				return out
			},
		},
		{
			ID:          "assets/no-duplicate-files",
			Severity:    SeverityError,
			Description: "Prohibit byte-identical duplicate image assets under public/ (same SHA-256) to keep bundles lean",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if repo.AbsPath == "" || len(repo.PublicAssets) < 2 {
					return nil
				}
				// Fast pre-filter by (publicRoot, exact byte size) so unique assets require zero file reads
				// and independent Workers/templates in a monorepo do not false-positive against each other.
				type sizeKey struct {
					root string
					size int64
				}
				publicRootOf := func(rel string) string {
					if idx := strings.Index(rel, "/public/"); idx >= 0 {
						return rel[:idx+len("/public")]
					}
					if strings.HasPrefix(rel, "public/") {
						return "public"
					}
					return ""
				}
				bySize := make(map[sizeKey][]PublicAsset, len(repo.PublicAssets))
				for _, a := range repo.PublicAssets {
					switch a.Ext {
					case ".avif", ".webp", ".png", ".jpg", ".jpeg", ".svg":
						if a.Size > 0 {
							k := sizeKey{root: publicRootOf(a.RelPath), size: a.Size}
							bySize[k] = append(bySize[k], a)
						}
					}
				}
				type hashKey struct {
					root string
					hash string
				}
				byHash := map[hashKey][]string{}
				for k, group := range bySize {
					if len(group) < 2 {
						continue
					}
					for _, a := range group {
						data, err := os.ReadFile(filepath.Join(repo.AbsPath, filepath.FromSlash(a.RelPath)))
						if err != nil {
							continue
						}
						sum := sha256.Sum256(data)
						h := hex.EncodeToString(sum[:8])
						hk := hashKey{root: k.root, hash: h}
						byHash[hk] = append(byHash[hk], a.RelPath)
					}
				}
				if len(byHash) == 0 {
					return nil
				}
				var groups [][]string
				for _, paths := range byHash {
					if len(paths) > 1 {
						sort.Strings(paths)
						groups = append(groups, paths)
					}
				}
				sort.Slice(groups, func(i, j int) bool { return groups[i][0] < groups[j][0] })
				var out []Finding
				for _, g := range groups {
					out = append(out, Finding{
						Rule:     "assets/no-duplicate-files",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     g[1],
						Message:  fmt.Sprintf("byte-identical duplicate of %s (%d copies)", g[0], len(g)),
						Hint:     "reference a single shared asset path and delete duplicate copies",
					})
				}
				return out
			},
		},
		{
			ID:          "assets/valid-redirects",
			Severity:    SeverityError,
			Description: "Validate Cloudflare Workers public/_redirects syntax, status codes, self-redirects, and rule limits",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.RedirectsFiles {
					sc := bufio.NewScanner(strings.NewReader(f.Content))
					lineNo := 0
					staticCount := 0
					dynamicCount := 0
					seenSources := map[string]int{}
					for sc.Scan() {
						lineNo++
						line := strings.TrimSpace(sc.Text())
						if line == "" || strings.HasPrefix(line, "#") {
							continue
						}
						fields := redirectFields(line)
						if len(fields) < 2 || len(fields) > 3 {
							out = append(out, Finding{
								Rule:     "assets/valid-redirects",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("expected 2 or 3 fields (<source> <destination> [status]), got %d", len(fields)),
								Hint:     "use format `/old-path /new-path 301` (one rule per line)",
							})
							continue
						}
						src, dst := fields[0], fields[1]
						if !strings.HasPrefix(src, "/") && !strings.HasPrefix(src, "https://") {
							out = append(out, Finding{
								Rule:     "assets/valid-redirects",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("redirect source %q must start with \"/\" or \"https://\"", src),
								Hint:     "start relative redirect sources with a leading slash (e.g. `/old-page`)",
							})
						}
						if !strings.HasPrefix(dst, "/") && !strings.HasPrefix(dst, "https://") {
							out = append(out, Finding{
								Rule:     "assets/valid-redirects",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("redirect destination %q must start with \"/\" or \"https://\"", dst),
								Hint:     "start relative redirect destinations with `/` or use a full `https://` URL",
							})
						}
						if prevLine, dup := seenSources[src]; dup {
							out = append(out, Finding{
								Rule:     "assets/valid-redirects",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("duplicate redirect source %q (already defined on line %d; Cloudflare ignores later duplicates)", src, prevLine),
								Hint:     "remove the duplicate redirect rule or keep a single canonical destination",
							})
						} else {
							seenSources[src] = lineNo
						}
						if src == dst {
							out = append(out, Finding{
								Rule:     "assets/valid-redirects",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("self-redirect %q -> %q causes an infinite loop", src, dst),
								Hint:     "point the destination to a different path or remove the redundant rule",
							})
						}
						if len(fields) == 3 {
							switch fields[2] {
							case "200", "301", "302", "303", "307", "308":
							default:
								out = append(out, Finding{
									Rule:     "assets/valid-redirects",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineNo,
									Message:  fmt.Sprintf("unsupported redirect status %q", fields[2]),
									Hint:     "Cloudflare _redirects supports 200, 301, 302, 303, 307, or 308",
								})
							}
						}
						// Wrangler counts every rule after the first dynamic one as dynamic.
						if dynamicCount > 0 || isDynamicRedirectSource(src) {
							dynamicCount++
						} else {
							staticCount++
						}
					}
					if staticCount > 2000 {
						out = append(out, Finding{
							Rule:     "assets/valid-redirects",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Message:  fmt.Sprintf("contains %d static redirect rules (Cloudflare limit is 2000)", staticCount),
							Hint:     "consolidate rules with wildcards or move bulk redirects to Cloudflare Bulk Redirects",
						})
					}
					if dynamicCount > 100 {
						out = append(out, Finding{
							Rule:     "assets/valid-redirects",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Message:  fmt.Sprintf("contains %d dynamic redirect rules (Cloudflare limit is 100)", dynamicCount),
							Hint:     "move static rules above the first wildcard/placeholder rule (later ones count as dynamic) and keep 100 or fewer dynamic rules",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "assets/valid-headers",
			Severity:    SeverityError,
			Description: "Validate Cloudflare Workers public/_headers syntax and rule limits",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.HeadersFiles {
					sc := bufio.NewScanner(strings.NewReader(f.Content))
					lineNo := 0
					ruleCount := 0
					inRule := false
					for sc.Scan() {
						lineNo++
						raw := sc.Text()
						trimmed := strings.TrimSpace(raw)
						if trimmed == "" || strings.HasPrefix(trimmed, "#") {
							continue
						}
						indented := raw[0] == ' ' || raw[0] == '\t'
						if !indented {
							if !strings.HasPrefix(trimmed, "/") && !strings.HasPrefix(trimmed, "https://") {
								out = append(out, Finding{
									Rule:     "assets/valid-headers",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineNo,
									Message:  fmt.Sprintf("URL pattern %q must start with \"/\" or \"https://\" (or indent header lines)", trimmed),
									Hint:     "indent header lines under a URL pattern starting with `/` (e.g. `/images/*`)",
								})
								inRule = false
								continue
							}
							inRule = true
							ruleCount++
							continue
						}
						if !inRule {
							out = append(out, Finding{
								Rule:     "assets/valid-headers",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  "header rule appears before any URL pattern",
								Hint:     "add a URL pattern line (e.g. `/*` or `/images/*`) above the indented headers",
							})
							continue
						}
						if strings.HasPrefix(trimmed, "!") {
							if strings.TrimSpace(trimmed[1:]) == "" {
								out = append(out, Finding{
									Rule:     "assets/valid-headers",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineNo,
									Message:  "empty header removal directive `!`",
									Hint:     "specify the header name to remove, e.g. `! X-Powered-By`",
								})
							}
							continue
						}
						name, _, hasColon := strings.Cut(trimmed, ":")
						if !hasColon || strings.TrimSpace(name) == "" || strings.ContainsAny(strings.TrimSpace(name), " \t") {
							out = append(out, Finding{
								Rule:     "assets/valid-headers",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("malformed header line %q", trimmed),
								Hint:     "use `Header-Name: value` (or `! Header-Name` to remove)",
							})
						}
					}
					if ruleCount > 100 {
						out = append(out, Finding{
							Rule:     "assets/valid-headers",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Message:  fmt.Sprintf("contains %d URL rules (Cloudflare limit is 100)", ruleCount),
							Hint:     "consolidate header blocks under shared path prefixes",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "assets/valid-json",
			Severity:    SeverityError,
			Description: "All public/*.json and *.webmanifest files must parse cleanly as valid JSON",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.PublicJSONFiles {
					var v any
					if err := jsonv2.Unmarshal([]byte(f.Content), &v); err != nil {
						out = append(out, Finding{
							Rule:     "assets/valid-json",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Message:  fmt.Sprintf("invalid JSON: %v", err),
							Hint:     "fix the JSON syntax error (trailing comma, unquoted key, or truncated payload)",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "assets/no-svg-script",
			Severity:    SeverityError,
			Description: "Prohibit <script>, inline event handlers, and javascript: URIs inside public/**/*.svg (prevents stored XSS)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.PublicSVGFiles {
					if loc := svgScriptRe.FindStringIndex(f.Content); loc != nil {
						out = append(out, Finding{
							Rule:     "assets/no-svg-script",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineNumberAt(f.Content, loc[0]),
							Message:  "SVG asset contains executable script, inline event handler, or javascript: URI",
							Hint:     "remove <script>, on*= handlers, and javascript: links from static SVG files",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "assets/headers-no-immutable-html",
			Severity:    SeverityError,
			Description: "Prohibit Cache-Control: immutable on catch-all or HTML rules in public/_headers",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.HeadersFiles {
					currentPattern := ""
					lineNo := 0
					for raw := range strings.SplitSeq(f.Content, "\n") {
						lineNo++
						trimmed := strings.TrimSpace(raw)
						if trimmed == "" || strings.HasPrefix(trimmed, "#") {
							continue
						}
						if raw[0] != ' ' && raw[0] != '\t' {
							currentPattern = trimmed
							continue
						}
						if !isHTMLHeaderPattern(currentPattern) {
							continue
						}
						name, val, hasColon := strings.Cut(trimmed, ":")
						if hasColon && strings.EqualFold(strings.TrimSpace(name), "Cache-Control") &&
							containsFoldASCII(val, "immutable") {
							out = append(out, Finding{
								Rule:     "assets/headers-no-immutable-html",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("sets Cache-Control immutable on HTML/catch-all pattern %q", currentPattern),
								Hint:     "reserve `immutable` for fingerprinted or dedicated asset prefixes (e.g. /fonts/*), never `/*` or HTML routes",
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "assets/css-js-revalidate",
			Severity:    SeverityError,
			Description: "CSS and JavaScript must not be kept by the browser without checking for a new version, unless the file name has a content hash",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.HeadersFiles {
					files := repo.PublicFiles[path.Dir(f.RelPath)]
					pattern, lineNo := "", 0
					for raw := range strings.SplitSeq(f.Content, "\n") {
						lineNo++
						trimmed := strings.TrimSpace(raw)
						if trimmed == "" || strings.HasPrefix(trimmed, "#") {
							continue
						}
						if raw[0] != ' ' && raw[0] != '\t' {
							pattern = trimmed
							continue
						}
						name, val, _ := strings.Cut(trimmed, ":")
						if !strings.EqualFold(strings.TrimSpace(name), "Cache-Control") {
							continue
						}
						for _, file := range slices.Sorted(maps.Keys(files)) {
							if !headerPatternMatches(pattern, file) || cssJSCacheOK(file, val) {
								continue
							}
							out = append(out, Finding{
								Rule:     "assets/css-js-revalidate",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("%q lets browsers keep %s after a deploy", pattern, file),
								Hint:     "remove Cache-Control for CSS and JavaScript; Cloudflare then makes the browser check for a new version (docs/cloudflare-deployment.md#caching)",
							})
							break
						}
					}
				}
				return out
			},
		},
		{
			ID:          "assets/no-version-query",
			Severity:    SeverityError,
			Description: "CSS and JavaScript addresses must not carry hand-written version numbers such as ?v=12",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, files := range [][]SourceFile{repo.FrontendHTML, repo.FrontendJS, repo.WorkerSources} {
					for _, f := range files {
						if isVendoredReaiPath(f.RelPath) {
							continue
						}
						if loc := findVersionQuery(f.Content); loc != nil {
							out = append(out, Finding{
								Rule:     "assets/no-version-query",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNumberAt(f.Content, loc[0]),
								Message:  fmt.Sprintf("%q has a version number", f.Content[loc[0]:loc[1]]),
								Hint:     "remove it: browsers always check for new CSS and JavaScript, and two versions of one module address load it twice (docs/cloudflare-deployment.md#caching)",
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "assets/headers-no-noindex-on-live-domain",
			Severity:    SeverityError,
			Description: "Prohibit X-Robots-Tag: noindex on catch-all/HTML rules in public/_headers when wrangler.jsonc binds a live custom domain",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				if !repoHasCustomDomain(repo) {
					return nil
				}
				var out []Finding
				for _, f := range repo.HeadersFiles {
					currentPattern := ""
					lineNo := 0
					for raw := range strings.SplitSeq(f.Content, "\n") {
						lineNo++
						trimmed := strings.TrimSpace(raw)
						if trimmed == "" || strings.HasPrefix(trimmed, "#") {
							continue
						}
						if raw[0] != ' ' && raw[0] != '\t' {
							currentPattern = trimmed
							continue
						}
						if !isHTMLHeaderPattern(currentPattern) {
							continue
						}
						name, val, hasColon := strings.Cut(trimmed, ":")
						if hasColon && strings.EqualFold(strings.TrimSpace(name), "X-Robots-Tag") &&
							containsFoldASCII(val, "noindex") {
							out = append(out, Finding{
								Rule:     "assets/headers-no-noindex-on-live-domain",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("sets X-Robots-Tag noindex on live-domain pattern %q in public/_headers", currentPattern),
								Hint:     "remove draft X-Robots-Tag noindex from public/_headers once a custom domain is live; let the Worker emit noindex only on *.workers.dev previews",
							})
						}
					}
				}
				return out
			},
		},
		{
			ID:          "assets/headers-security",
			Severity:    SeverityError,
			Description: "Prohibit 'unsafe-eval' CSP and wildcard CORS + credentials in public/_headers",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, f := range repo.HeadersFiles {
					currentPattern := ""
					hasWildcardOrigin := false
					hasCredentials := false
					wildcardLine := 0
					flushCORS := func() {
						if hasWildcardOrigin && hasCredentials {
							out = append(out, Finding{
								Rule:     "assets/headers-security",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     wildcardLine,
								Message:  fmt.Sprintf("pattern %q combines Access-Control-Allow-Origin: * with Access-Control-Allow-Credentials: true", currentPattern),
								Hint:     "use an explicit trusted origin instead of `*` when credentials are enabled",
							})
						}
						hasWildcardOrigin = false
						hasCredentials = false
						wildcardLine = 0
					}
					lineNo := 0
					for raw := range strings.SplitSeq(f.Content, "\n") {
						lineNo++
						trimmed := strings.TrimSpace(raw)
						if trimmed == "" || strings.HasPrefix(trimmed, "#") {
							continue
						}
						if raw[0] != ' ' && raw[0] != '\t' {
							flushCORS()
							currentPattern = trimmed
							continue
						}
						name, val, hasColon := strings.Cut(trimmed, ":")
						if !hasColon {
							continue
						}
						hName := strings.TrimSpace(name)
						hVal := strings.TrimSpace(val)
						if strings.EqualFold(hName, "Content-Security-Policy") &&
							containsFoldASCII(hVal, "'unsafe-eval'") {
							out = append(out, Finding{
								Rule:     "assets/headers-security",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("pattern %q sets 'unsafe-eval' in Content-Security-Policy", currentPattern),
								Hint:     "remove 'unsafe-eval' from Content-Security-Policy",
							})
						}
						if strings.EqualFold(hName, "Access-Control-Allow-Origin") && hVal == "*" {
							hasWildcardOrigin = true
							wildcardLine = lineNo
						}
						if strings.EqualFold(hName, "Access-Control-Allow-Credentials") && strings.EqualFold(hVal, "true") {
							hasCredentials = true
							if wildcardLine == 0 {
								wildcardLine = lineNo
							}
						}
					}
					flushCORS()
				}
				return out
			},
		},
		{
			ID:          "wrangler/assets-limits",
			Severity:    SeverityError,
			Description: "Enforce Cloudflare Workers Static Assets hard limits (25 MiB/file, 20,000 files/dir, 1,000 chars/line in _redirects, 2,000 in _headers)",
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				var out []Finding
				for _, a := range repo.OversizedPublicFiles {
					out = append(out, Finding{
						Rule:     "wrangler/assets-limits",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     a.RelPath,
						Message:  fmt.Sprintf("static asset is %.1f MiB (exceeds Cloudflare Workers Static Assets 25 MiB per-file limit)", float64(a.Size)/(1024*1024)),
						Hint:     "compress the asset or host large media externally (e.g. R2) so Wrangler deploys do not fail",
					})
				}
				for pubRoot, files := range repo.PublicFiles {
					if len(files) > 20000 {
						out = append(out, Finding{
							Rule:     "wrangler/assets-limits",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     pubRoot,
							Message:  fmt.Sprintf("%s contains %d files (exceeds Cloudflare Workers Static Assets 20,000-file limit)", pubRoot, len(files)),
							Hint:     "reduce generated static files or serve dynamic routes through the Worker",
						})
					}
				}
				checkLineLength := func(f SourceFile, limit int, limitText string) {
					lineNo := 0
					for raw := range strings.SplitSeq(f.Content, "\n") {
						lineNo++
						if len(raw) > limit {
							out = append(out, Finding{
								Rule:     "wrangler/assets-limits",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineNo,
								Message:  fmt.Sprintf("line is %d characters (exceeds Cloudflare's %s-character limit)", len(raw), limitText),
								Hint:     fmt.Sprintf("shorten the rule line to %s characters or fewer", limitText),
							})
						}
					}
				}
				for _, f := range repo.RedirectsFiles {
					checkLineLength(f, 1000, "1,000")
				}
				for _, f := range repo.HeadersFiles {
					checkLineLength(f, 2000, "2,000")
				}
				return out
			},
		},
	}
}

var svgScriptRe = regexp.MustCompile(`(?i)<script\b|\bon[a-z]{3,}\s*=|\bjavascript\s*:`)

var (
	cssJSRe       = regexp.MustCompile(`(?i)\.(?:css|m?js)$`)
	hashedCSSJSRe = regexp.MustCompile(`(?i)[.-][0-9a-f]{8,}\.(?:css|m?js)$`)
)

// cssJSCacheOK reports whether a browser checks for a new version of a CSS or JavaScript file.
func cssJSCacheOK(file, cacheControl string) bool {
	if !cssJSRe.MatchString(file) || hashedCSSJSRe.MatchString(file) {
		return true
	}
	cc := strings.ReplaceAll(strings.ToLower(cacheControl), " ", "")
	return strings.Contains(cc, "no-store") || strings.Contains(cc, "no-cache") ||
		slices.Contains(strings.Split(cc, ","), "max-age=0") && !strings.Contains(cc, "stale-while-revalidate")
}

// headerPatternMatches reports whether a _headers URL pattern without placeholders matches a file.
func headerPatternMatches(pattern, file string) bool {
	re := strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*")
	ok, _ := regexp.MatchString("^"+re+"$", file)
	return ok
}

func isHTMLHeaderPattern(pattern string) bool {
	p := strings.ToLower(strings.TrimSpace(pattern))
	return p == "/*" || p == "/" || p == "/*.html" || strings.HasSuffix(p, "/*.html") || strings.HasSuffix(p, ".html")
}

func repoHasCustomDomain(repo *RepoContext) bool {
	for _, w := range activeMainWranglers(repo) {
		if w.ParseErr != nil || w.IsTemplate {
			continue
		}
		for _, r := range w.Routes {
			if r.CustomDomain && strings.TrimSpace(r.Pattern) != "" {
				return true
			}
		}
	}
	return false
}

// findVersionQuery returns the first CSS or JavaScript address with a version number.
// Looking for the plain text first keeps the pattern away from files without one.
func findVersionQuery(content string) []int {
	for from := 0; ; {
		i := strings.Index(content[from:], "?v=")
		if i < 0 {
			return nil
		}
		i += from
		start := i
		for start > 0 && isAddressByte(content[start-1]) {
			start--
		}
		if name := strings.ToLower(content[start:i]); strings.HasSuffix(name, ".css") || strings.HasSuffix(name, ".js") || strings.HasSuffix(name, ".mjs") {
			return []int{start, i + len("?v=")}
		}
		from = i + len("?v=")
	}
}

func isAddressByte(b byte) bool {
	return b == '/' || b == '.' || b == '-' || b == '_' || '0' <= b && b <= '9' || 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

// findDuplicateFonts reports font files with identical bytes in the same public directory.
func findDuplicateFonts(repo *RepoContext) []Finding {
	bySize := map[string][]PublicAsset{} // public root and size -> fonts
	for _, a := range repo.PublicAssets {
		if a.Ext == ".woff2" && a.Size > 0 {
			key := fmt.Sprint(strings.TrimSuffix(a.RelPath, a.WebPath), a.Size)
			bySize[key] = append(bySize[key], a)
		}
	}
	var out []Finding
	for _, key := range slices.Sorted(maps.Keys(bySize)) {
		if len(bySize[key]) < 2 {
			continue
		}
		first := map[[32]byte]PublicAsset{}
		for _, a := range bySize[key] {
			data, err := os.ReadFile(filepath.Join(repo.AbsPath, filepath.FromSlash(a.RelPath)))
			if err != nil {
				continue
			}
			sum := sha256.Sum256(data)
			original, seen := first[sum]
			if !seen {
				first[sum] = a
				continue
			}
			out = append(out, Finding{
				Rule:     "assets/no-duplicate-font",
				Severity: SeverityError,
				Repo:     repo.Name,
				File:     a.RelPath,
				Message:  fmt.Sprintf("is the same file as %s, so visitors download %d KB twice", original.WebPath, a.Size/1024),
				Hint:     "keep one file and one @font-face; for a variable font give the range, such as font-weight: 400 700",
			})
		}
	}
	return out
}
