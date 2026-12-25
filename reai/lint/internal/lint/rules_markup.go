package lint

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	largeImageMinWidth = 1000
	largeImageMinBytes = 40 * 1024
)

var (
	pictureRe    = regexp.MustCompile(`(?is)<picture\b.*?</picture\s*>`)
	imgTagRe     = regexp.MustCompile(`(?is)<img\b[^>]*>`)
	imgSrcRe     = regexp.MustCompile(`(?is)\ssrc\s*=\s*["']([^"'?#]+)`)
	imgSrcsetRe  = regexp.MustCompile(`(?is)\ssrcset\s*=`)
	literalRe    = regexp.MustCompile(`(?is)<!--.*?-->|<(?:script)\b.*?</script\s*>|<(?:style)\b.*?</style\s*>|<(?:pre)\b.*?</pre\s*>|<(?:code)\b.*?</code\s*>|<(?:textarea)\b.*?</textarea\s*>`)
	doubleEscRe  = regexp.MustCompile(`(?i)&amp;(?:amp|lt|gt|quot|nbsp|#\d+|#x[0-9a-f]+);`)
	shownTextRe  = regexp.MustCompile(`(?is)>[^<]+|\s(?:content|alt|title|aria-label|placeholder)\s*=\s*(?:"[^"]*"|'[^']*')`)
	avifExtentID = []byte("ispe")
)

func markupRules() []Rule {
	return []Rule{
		{
			ID:          "html/no-double-escape",
			Severity:    SeverityError,
			Description: "Prohibit text that is HTML-escaped twice (&amp;amp;), which visitors and search results show as a literal &amp;",
			RunRepo: func(_ *HubContext, repo *RepoContext) []Finding {
				return findDoubleEscapes(repo)
			},
		},
		{
			ID:          "html/img-srcset",
			Severity:    SeverityWarn,
			Description: "Large local images (1000 px or wider, 40 KB or more) should offer smaller versions through srcset so phones do not download the desktop file",
			RunRepo: func(_ *HubContext, repo *RepoContext) []Finding {
				return findLargeImagesWithoutSrcset(repo)
			},
		},
	}
}

// blankMatches replaces matches with spaces and keeps newlines, so offsets and line numbers still hold.
func blankMatches(re *regexp.Regexp, s string) string {
	return re.ReplaceAllStringFunc(s, func(m string) string {
		return strings.Map(func(r rune) rune {
			if r == '\n' {
				return r
			}
			return ' '
		}, m)
	})
}

// findDoubleEscapes reports the first doubly escaped text in each HTML document. Only text a visitor
// or crawler reads counts: a data attribute may hold escaped HTML on purpose, and code samples show entities.
func findDoubleEscapes(repo *RepoContext) []Finding {
	var out []Finding
	for _, f := range repo.FrontendHTML {
		if !doubleEscRe.MatchString(f.Content) {
			continue
		}
		content := blankMatches(literalRe, f.Content)
		for _, span := range shownTextRe.FindAllStringIndex(content, -1) {
			loc := doubleEscRe.FindStringIndex(content[span[0]:span[1]])
			if loc == nil {
				continue
			}
			offset := span[0] + loc[0]
			out = append(out, Finding{
				Rule:     "html/no-double-escape",
				Severity: SeverityError,
				Repo:     repo.Name,
				File:     f.RelPath,
				Line:     strings.Count(content[:offset], "\n") + 1,
				Message:  fmt.Sprintf("text is escaped twice: %q", content[offset:span[0]+loc[1]]),
				Hint:     "escape once, where the text is written into HTML, and keep plain text such as \"Bakst & Glede\" in the source data",
			})
			break
		}
	}
	return out
}

// avifWidth reads the image width from the AVIF header ("ispe" boxes; the largest is the full image).
func avifWidth(file string) int {
	f, err := os.Open(file)
	if err != nil {
		return 0
	}
	defer f.Close()
	head := make([]byte, 4096)
	n, _ := f.Read(head)
	head = head[:n]
	width := 0
	for {
		at := bytes.Index(head, avifExtentID)
		if at < 0 || at+12 > len(head) {
			return width
		}
		if at+16 <= len(head) {
			width = max(width, int(binary.BigEndian.Uint32(head[at+8:at+12])))
		}
		head = head[at+4:]
	}
}

func findLargeImagesWithoutSrcset(repo *RepoContext) []Finding {
	large := map[string]map[string]PublicAsset{} // public root -> web path -> asset
	for _, a := range repo.PublicAssets {
		if a.Ext != ".avif" || a.Size < largeImageMinBytes {
			continue
		}
		root := strings.TrimSuffix(a.RelPath, a.WebPath)
		if large[root] == nil {
			large[root] = map[string]PublicAsset{}
		}
		large[root][a.WebPath] = a
	}
	if len(large) == 0 {
		return nil
	}

	widths := map[string]int{}
	reported := map[string]bool{}
	var out []Finding
	check := func(f SourceFile, isHTML bool) {
		if !strings.Contains(f.Content, "<img") {
			return
		}
		content := blankMatches(pictureRe, f.Content) // the <source> elements there carry the smaller versions
		for _, span := range imgTagRe.FindAllStringIndex(content, -1) {
			tag := content[span[0]:span[1]]
			src := imgSrcRe.FindStringSubmatch(tag)
			if src == nil || strings.Contains(src[1], "${") || imgSrcsetRe.MatchString(tag) {
				continue
			}
			for root, assets := range large {
				inRoot := strings.HasPrefix(f.RelPath, root+"/")
				if isHTML && !inRoot || !isHTML && !strings.HasPrefix(f.RelPath, strings.TrimSuffix(root, "public")) {
					continue
				}
				webPath := src[1]
				if !strings.HasPrefix(webPath, "/") {
					if !isHTML {
						continue
					}
					webPath = path.Join(path.Dir(strings.TrimPrefix(f.RelPath, root)), webPath)
				}
				asset, ok := assets[webPath]
				if !ok || reported[asset.RelPath] {
					continue
				}
				if _, seen := widths[asset.RelPath]; !seen {
					widths[asset.RelPath] = avifWidth(filepath.Join(repo.AbsPath, filepath.FromSlash(asset.RelPath)))
				}
				if widths[asset.RelPath] < largeImageMinWidth {
					continue
				}
				reported[asset.RelPath] = true
				out = append(out, Finding{
					Rule:     "html/img-srcset",
					Severity: SeverityWarn,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     strings.Count(content[:span[0]], "\n") + 1,
					Message:  fmt.Sprintf("%s is %d px wide (%d KB) and has no smaller version for phones", webPath, widths[asset.RelPath], asset.Size/1024),
					Hint:     "make an 800 px copy with customer-sites/tools/avif.sh and add srcset and sizes",
				})
			}
		}
	}
	for _, f := range repo.FrontendHTML {
		check(f, true)
	}
	for _, f := range repo.WorkerSources {
		if !isVendoredReaiPath(f.RelPath) {
			check(f, false)
		}
	}
	return out
}
