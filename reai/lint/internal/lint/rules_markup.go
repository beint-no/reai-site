package lint

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	largeImageMinWidth = 1000
	largeImageMinBytes = 40 * 1024
)

var (
	pictureRe    = regexp.MustCompile(`(?is)<picture\b.*?</picture\s*>`)
	linkTagRe    = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	iconRelRe    = regexp.MustCompile(`(?is)\srel\s*=\s*["']?(?:shortcut )?(?:icon|apple-touch-icon)\b`)
	linkHrefRe   = regexp.MustCompile(`(?is)\shref\s*=\s*["']([^"'?#$]+)`)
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
			ID:          "html/no-object-text",
			Severity:    SeverityError,
			Description: "HTML must not contain [object Object], which JavaScript writes when an object ends up in a string",
			RunRepo: func(_ *HubContext, repo *RepoContext) []Finding {
				return findObjectText(repo)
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
		{
			ID:          "html/icon-square",
			Severity:    SeverityWarn,
			Description: "Site icons must be square; Google squeezes or crops other shapes in search results",
			RunRepo: func(_ *HubContext, repo *RepoContext) []Finding {
				return findIconsNotSquare(repo)
			},
		},
		{
			ID:          "css/field-font-size",
			Severity:    SeverityWarn,
			Description: "Form fields need text of at least 16 px on phones; iPhones zoom in on the page when a field with smaller text gets focus",
			RunRepo: func(_ *HubContext, repo *RepoContext) []Finding {
				return findSmallFieldText(repo)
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

// findObjectText reports the first "[object Object]" in each HTML document outside scripts and code samples.
func findObjectText(repo *RepoContext) []Finding {
	const text = "[object Object]"
	var out []Finding
	for _, f := range repo.FrontendHTML {
		if !strings.Contains(f.Content, text) {
			continue
		}
		content := blankMatches(literalRe, f.Content)
		offset := strings.Index(content, text)
		if offset < 0 {
			continue
		}
		out = append(out, Finding{
			Rule:     "html/no-object-text",
			Severity: SeverityError,
			Repo:     repo.Name,
			File:     f.RelPath,
			Line:     strings.Count(content[:offset], "\n") + 1,
			Message:  "the page contains [object Object]",
			Hint:     "write a field of the object, not the object itself",
		})
	}
	return out
}

// avifSize reads the image size from the AVIF header ("ispe" boxes; the largest is the full image).
func avifSize(file string) (width, height int) {
	f, err := os.Open(file)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	head := make([]byte, 4096)
	n, _ := f.Read(head)
	head = head[:n]
	for {
		at := bytes.Index(head, avifExtentID)
		if at < 0 || at+16 > len(head) {
			return width, height
		}
		if w := int(binary.BigEndian.Uint32(head[at+8 : at+12])); w > width {
			width, height = w, int(binary.BigEndian.Uint32(head[at+12:at+16]))
		}
		head = head[at+4:]
	}
}

// iconSize returns the size of a raster icon, or zeros for formats it does not read, such as SVG and ICO.
func iconSize(file, ext string) (width, height int) {
	switch ext {
	case ".avif":
		return avifSize(file)
	case ".png", ".jpg", ".jpeg":
		f, err := os.Open(file)
		if err != nil {
			return 0, 0
		}
		defer f.Close()
		config, _, err := image.DecodeConfig(f)
		if err != nil {
			return 0, 0
		}
		return config.Width, config.Height
	}
	return 0, 0
}

// findIconsNotSquare reports each local icon once, at the first page or Worker source that links to it.
func findIconsNotSquare(repo *RepoContext) []Finding {
	if len(repo.PublicAssets) == 0 {
		return nil
	}
	checked := map[string]bool{}
	var out []Finding
	check := func(f SourceFile) {
		if !strings.Contains(f.Content, "icon") {
			return
		}
		for _, span := range linkTagRe.FindAllStringIndex(f.Content, -1) {
			tag := f.Content[span[0]:span[1]]
			href := linkHrefRe.FindStringSubmatch(tag)
			if href == nil || !iconRelRe.MatchString(tag) {
				continue
			}
			for _, a := range repo.PublicAssets {
				root := strings.TrimSuffix(a.RelPath, a.WebPath)
				webPath := href[1]
				if !strings.HasPrefix(webPath, "/") {
					webPath = path.Join("/", path.Dir(strings.TrimPrefix(f.RelPath, root)), webPath)
				}
				if a.WebPath != webPath || !strings.HasPrefix(f.RelPath, strings.TrimSuffix(root, "public")) || checked[a.RelPath] {
					continue
				}
				checked[a.RelPath] = true
				width, height := iconSize(filepath.Join(repo.AbsPath, filepath.FromSlash(a.RelPath)), a.Ext)
				if 10*max(width-height, height-width) <= max(width, height) { // unreadable, or close enough to square
					continue
				}
				out = append(out, Finding{
					Rule:     "html/icon-square",
					Severity: SeverityWarn,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     strings.Count(f.Content[:span[0]], "\n") + 1,
					Message:  fmt.Sprintf("the site icon %s is %d×%d px, so search results squeeze or crop it", webPath, width, height),
					Hint:     "use a square mark, as SVG or as PNG of at least 48×48 px",
				})
			}
		}
	}
	for _, f := range repo.FrontendHTML {
		check(f)
	}
	for _, f := range repo.WorkerSources {
		if !isVendoredReaiPath(f.RelPath) {
			check(f)
		}
	}
	return out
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
					widths[asset.RelPath], _ = avifSize(filepath.Join(repo.AbsPath, filepath.FromSlash(asset.RelPath)))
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

var (
	cssCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
	fontSizeRe   = regexp.MustCompile(`(?i)(?:^|;)\s*font(?:-size)?\s*:(?:[^;]*?\s)?(\d*\.?\d+)(px|r?em)\b`)
	textFieldRe  = regexp.MustCompile(`(?i)(?:^|[\s>+~])(?:input|select|textarea)(?:[.#:\[][^\s>+~]*)?$`)
	otherFieldRe = regexp.MustCompile(`(?i)checkbox|radio|range|submit|button|file|color|::`)
)

// findSmallFieldText reports the first field rule under 16 px in each stylesheet, unless a phone rule in the
// same file raises field text to 16 px.
func findSmallFieldText(repo *RepoContext) []Finding {
	var out []Finding
	for _, f := range repo.FrontendCSS {
		content := blankMatches(cssCommentRe, f.Content)
		if !strings.Contains(content, "font") {
			continue
		}
		var small *Finding
		raised := false
		var open []string // preludes of the blocks around the current position
		start := 0
		for i := range len(content) {
			switch content[i] {
			case ';':
				if len(open) == 0 {
					start = i + 1
				}
			case '{':
				open = append(open, strings.TrimSpace(content[start:i]))
				start = i + 1
			case '}':
				if len(open) == 0 {
					start = i + 1
					continue
				}
				selector, body := open[len(open)-1], content[start:i]
				open = open[:len(open)-1]
				start = i + 1
				field := textFieldSelector(selector)
				if field == "" {
					continue
				}
				m := fontSizeRe.FindStringSubmatch(body)
				if m == nil {
					continue
				}
				size, err := strconv.ParseFloat(m[1], 64)
				if err != nil {
					continue
				}
				if !strings.EqualFold(m[2], "px") {
					size *= 16
				}
				if size >= 16 {
					raised = raised || strings.Contains(strings.Join(open, " "), "max-width") || strings.Contains(strings.Join(open, " "), "pointer")
				} else if small == nil {
					small = &Finding{
						Rule:     "css/field-font-size",
						Severity: SeverityWarn,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     strings.Count(content[:i], "\n") + 1,
						Message:  fmt.Sprintf("%s has %g px text, so iPhones zoom in when it gets focus", field, size),
						Hint:     "use font-size: 1rem for input, select and textarea, at least on phones",
					}
				}
			}
		}
		if small != nil && !raised {
			out = append(out, *small)
		}
	}
	return out
}

// textFieldSelector returns the first selector in the list that ends in a text field.
func textFieldSelector(list string) string {
	for selector := range strings.SplitSeq(list, ",") {
		selector = strings.TrimSpace(selector)
		if m := textFieldRe.FindString(selector); m != "" && !otherFieldRe.MatchString(m) {
			return selector
		}
	}
	return ""
}
