package lint

import (
	"encoding/json/v2"
	"fmt"
	"net/url"
	"strings"
)

type htmlAttr struct {
	name string
	val  string
}

type labelForRef struct {
	id   string
	line int
}

type anchorRef struct {
	id   string
	line int
}

type idRefAttr struct {
	attr string
	id   string
	line int
}

// runHTMLBatch evaluates all enabled html/* rules in a single zero-allocation byte-level pass
// over each HTML file, skipping HTML comments and <script>/<style> rawtext bodies.
func runHTMLBatch(repo *RepoContext, rulePrefix string) []Finding {
	if len(repo.FrontendHTML) == 0 {
		return nil
	}
	var out []Finding
	for _, f := range repo.FrontendHTML {
		out = scanHTMLFile(repo, f, rulePrefix, out)
	}
	return out
}

func ruleEnabled(ruleID, prefix string) bool {
	return prefix == "" || strings.HasPrefix(ruleID, prefix)
}

func isInlineEventAttr(name string) bool {
	if len(name) < 5 || len(name) > 32 || asciiLower[name[0]] != 'o' || asciiLower[name[1]] != 'n' {
		return false
	}
	for i := 2; i < len(name); i++ {
		c := asciiLower[name[i]]
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return true
}

func isDeprecatedHTMLTag(name string) bool {
	switch len(name) {
	case 2:
		return equalFoldASCII(name, "tt")
	case 3:
		return equalFoldASCII(name, "big")
	case 4:
		return equalFoldASCII(name, "font")
	case 5:
		return equalFoldASCII(name, "blink") || equalFoldASCII(name, "frame")
	case 6:
		return equalFoldASCII(name, "center") || equalFoldASCII(name, "strike")
	case 7:
		return equalFoldASCII(name, "marquee")
	case 8:
		return equalFoldASCII(name, "frameset")
	}
	return false
}

// isExecutableScriptType reports whether an inline <script> with this lowercased type runs as code.
// Every other type is a data block (https://html.spec.whatwg.org/multipage/scripting.html#attr-script-type).
func isExecutableScriptType(scriptType string) bool {
	switch scriptType {
	case "", "module",
		"application/ecmascript", "application/javascript", "application/x-ecmascript", "application/x-javascript",
		"text/ecmascript", "text/javascript", "text/javascript1.0", "text/javascript1.1", "text/javascript1.2",
		"text/javascript1.3", "text/javascript1.4", "text/javascript1.5", "text/jscript", "text/livescript",
		"text/x-ecmascript", "text/x-javascript":
		return true
	}
	return false
}

// indexAnchorEnd finds the next </a> end tag without matching </article>, </aside>, or </abbr>.
func indexAnchorEnd(s string) int {
	for i := 0; ; {
		rel := indexFoldASCII(s[i:], "</a")
		if rel < 0 {
			return -1
		}
		end := i + rel + len("</a")
		if end == len(s) || !isHTMLTagByte[s[end]] {
			return i + rel
		}
		i = end
	}
}

// percentDecoded decodes %XX escapes the way browsers match URLs to ids and files.
func percentDecoded(s string) string {
	if decoded, err := url.PathUnescape(s); err == nil {
		return decoded
	}
	return s
}

func isCheckedStaticAssetExt(path string) bool {
	dot := strings.LastIndexByte(path, '.')
	if dot < 0 {
		return false
	}
	ext := path[dot:]
	switch len(ext) {
	case 3:
		return equalFoldASCII(ext, ".js")
	case 4:
		return equalFoldASCII(ext, ".css") || equalFoldASCII(ext, ".mjs") ||
			equalFoldASCII(ext, ".svg") || equalFoldASCII(ext, ".png") ||
			equalFoldASCII(ext, ".jpg") || equalFoldASCII(ext, ".ico")
	case 5:
		return equalFoldASCII(ext, ".webp") || equalFoldASCII(ext, ".jpeg") || equalFoldASCII(ext, ".avif")
	case 6:
		return equalFoldASCII(ext, ".woff2")
	}
	return false
}

func parsePositiveIntASCII(s string) (int, bool) {
	s = trimSpaceASCII(s)
	if len(s) == 0 {
		return 0, false
	}
	if s[0] == '+' {
		s = s[1:]
		if len(s) == 0 {
			return 0, false
		}
	}
	val := 0
	for i := range len(s) {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		val = val*10 + int(c-'0')
		if val > 1_000_000 {
			return val, true
		}
	}
	return val, val > 0
}

func viewportDisablesZoom(content string) bool {
	// Check user-scalable=no / user-scalable=0 / maximum-scale=1 / maximum-scale=1.0
	if idx := indexFoldASCII(content, "user-scalable"); idx >= 0 {
		j := idx + len("user-scalable")
		for j < len(content) && isSpaceByte[content[j]] {
			j++
		}
		if j < len(content) && content[j] == '=' {
			j++
			for j < len(content) && isSpaceByte[content[j]] {
				j++
			}
			rest := content[j:]
			if hasPrefixFoldASCII(rest, "no") && (len(rest) == 2 || !isCSSIdentByte[rest[2]]) {
				return true
			}
			if len(rest) >= 1 && rest[0] == '0' && (len(rest) == 1 || !isCSSIdentByte[rest[1]] && rest[1] != '.') {
				return true
			}
		}
	}
	if idx := indexFoldASCII(content, "maximum-scale"); idx >= 0 {
		j := idx + len("maximum-scale")
		for j < len(content) && isSpaceByte[content[j]] {
			j++
		}
		if j < len(content) && content[j] == '=' {
			j++
			for j < len(content) && isSpaceByte[content[j]] {
				j++
			}
			rest := content[j:]
			if len(rest) >= 1 && rest[0] == '1' {
				if len(rest) == 1 || rest[1] == ',' || isSpaceByte[rest[1]] || rest[1] == ';' {
					return true
				}
				if len(rest) >= 3 && rest[1] == '.' && rest[2] == '0' && (len(rest) == 3 || rest[3] == ',' || isSpaceByte[rest[3]] || rest[3] == ';') {
					return true
				}
			}
		}
	}
	return false
}

func scanHTMLFile(repo *RepoContext, f SourceFile, rulePrefix string, out []Finding) []Finding {
	s := f.Content
	n := len(s)

	pubRoot, inPublic := publicRootOf(f.RelPath)
	var pubFiles map[string]bool
	if inPublic {
		pubFiles = repo.PublicFiles[pubRoot]
	}

	var (
		seenMissing       map[string]bool
		seenMissingLinks  map[string]bool
		seenRedirectLinks map[string]bool
		seenIDs           map[string]bool
		labelFors         []labelForRef
		anchorRefs        []anchorRef
		idRefAttrs        []idRefAttr
		redirects         []string
		redirectsLoaded   bool
		redirectMap       map[string]string
		redirectMapLoaded bool

		isFullDoc              bool
		htmlTagLine            int
		hasLang                bool
		hasCharset             bool
		hasTitle               bool
		hasViewport            bool
		viewportZoomLockedLine int
		hasMetaDesc            bool
		inHead                 bool
		aDepth                 int
		buttonDepth            int
		svgDepth               int
		templateDepth          int
		inTextarea             bool

		reportedInlineHandler     bool
		reportedLazyLCP           bool
		reportedExternalCDN       bool
		reportedMixedContent      bool
		reportedNoopener          bool
		reportedImgAlt            bool
		reportedDeprecated        bool
		reportedDuplicateID       bool
		reportedNestedInteractive bool
		reportedEmptyHref         bool
		reportedAutoplayVideo     bool
		reportedSyncScript        bool
		reportedMetaRefresh       bool
		reportedPositiveTabindex  bool
		reportedUnlabeledIframe   bool
		reportedButtonType        bool
		reportedMissingAccName    bool
		reportedImgDims           bool
		reportedOgImage           bool
		reportedCanonical         bool
		canonicalCount            int
		reportedDupCanonical      bool
		reportedProtoRelURL       bool
		reportedLegacyScriptType  bool
		h1Count                   int
		reportedMultiH1           bool
		reportedPlaceholderText   bool
		reportedJSLeak            bool
	)

	// Incremental line tracking using SIMD strings.Count only on demand.
	line := 1
	linePos := 0
	lineAt := func(offset int) int {
		if offset > linePos {
			line += strings.Count(s[linePos:offset], "\n")
			linePos = offset
		}
		return line
	}

	checkLocalAsset := func(rawURL string, offset int) {
		if len(pubFiles) == 0 || rawURL == "" || rawURL[0] != '/' || strings.HasPrefix(rawURL, "//") || !ruleEnabled("html/local-asset-exists", rulePrefix) {
			return
		}
		clean := rawURL
		if q := strings.IndexAny(clean, "?#"); q >= 0 {
			clean = clean[:q]
		}
		// /cdn-cgi/ is served by Cloudflare (e.g. /cdn-cgi/image/<options>/<source>), never from disk.
		if !isCheckedStaticAssetExt(clean) || pubFiles[clean] || pubFiles[percentDecoded(clean)] || seenMissing[clean] || strings.HasPrefix(clean, "/cdn-cgi/") {
			return
		}
		if seenMissing == nil {
			seenMissing = map[string]bool{}
		}
		seenMissing[clean] = true
		out = append(out, Finding{
			Rule:     "html/local-asset-exists",
			Severity: SeverityError,
			Repo:     repo.Name,
			File:     f.RelPath,
			Line:     lineAt(offset),
			Message:  fmt.Sprintf("references missing static asset %q (not found under %s/)", clean, pubRoot),
			Hint:     fmt.Sprintf("add the missing file at %s%s or fix the href/src path", pubRoot, clean),
		})
	}

	checkSrcset := func(srcset string, offset int) {
		if strings.ContainsAny(srcset, "{}$") {
			return // unrendered template
		}
		for srcset = trimSpaceASCII(srcset); srcset != ""; {
			end := 0
			for end < len(srcset) && !isSpaceByte[srcset[end]] {
				end++
			}
			// A URL may contain commas; only a trailing one ends the candidate, otherwise descriptors follow.
			candidate := strings.TrimRight(srcset[:end], ",")
			checkLocalAsset(candidate, offset)
			srcset = srcset[end:]
			if len(candidate) == end {
				if comma := strings.IndexByte(srcset, ','); comma >= 0 {
					srcset = srcset[comma+1:]
				} else {
					return
				}
			}
			srcset = strings.TrimLeft(srcset, ", \t\r\n\f")
		}
	}

	var attrBuf [32]htmlAttr

	for i := 0; i < n; {
		var rel int
		if inTextarea {
			rel = indexFoldASCII(s[i:], "</textarea") // contents are text, not markup
			inTextarea = false
		} else {
			rel = strings.IndexByte(s[i:], '<')
		}
		textEnd := n
		if rel >= 0 {
			textEnd = i + rel
		}
		if !reportedPlaceholderText && textEnd > i && ruleEnabled("html/no-placeholder-text", rulePrefix) {
			if matched, off := findHTMLPlaceholder(s[i:textEnd]); matched != "" {
				reportedPlaceholderText = true
				out = append(out, Finding{
					Rule:     "html/no-placeholder-text",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     lineAt(i + off),
					Message:  fmt.Sprintf("contains leftover placeholder text %q", matched),
					Hint:     "replace Lorem ipsum / TODO: / FIXME: / placeholder.com markers with real storefront content",
				})
			}
		}
		if !reportedJSLeak && textEnd > i && ruleEnabled("html/no-js-leak", rulePrefix) {
			if leaked, off := findHTMLJSLeak(s[i:textEnd]); leaked != "" {
				reportedJSLeak = true
				out = append(out, Finding{
					Rule:     "html/no-js-leak",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     lineAt(i + off),
					Message:  fmt.Sprintf("HTML text contains leaked JavaScript value %q", leaked),
					Hint:     "guard nullable template interpolations so undefined, NaN, or [object Object] never render into HTML",
				})
			}
		}
		if rel < 0 {
			break
		}
		lt := textEnd
		i = lt + 1
		if i >= n {
			break
		}

		c := s[i]
		// Comments and declarations (<!doctype ...>, <!-- ... -->)
		if c == '!' {
			if i+2 < n && s[i+1] == '-' && s[i+2] == '-' {
				end := strings.Index(s[i+3:], "-->")
				if end < 0 {
					break
				}
				i = i + 3 + end + 3
				continue
			}
			if hasPrefixFoldASCII(s[i+1:], "doctype") {
				end := strings.IndexByte(s[i+1:], '>')
				if end < 0 {
					break
				}
				decl := s[i+1 : i+1+end]
				if containsFoldASCII(decl, "html") {
					isFullDoc = true
				}
				i = i + 1 + end + 1
				continue
			}
			end := strings.IndexByte(s[i+1:], '>')
			if end < 0 {
				break
			}
			i = i + 1 + end + 1
			continue
		}

		// Processing instruction <?...?>
		if c == '?' {
			end := strings.IndexByte(s[i+1:], '>')
			if end < 0 {
				break
			}
			i = i + 1 + end + 1
			continue
		}

		// Closing tag </...>
		if c == '/' {
			j := i + 1
			nameStart := j
			for j < n && isHTMLTagByte[s[j]] {
				j++
			}
			tagName := s[nameStart:j]
			if equalFoldASCII(tagName, "head") {
				inHead = false
			} else if equalFoldASCII(tagName, "a") {
				if aDepth > 0 {
					aDepth--
				}
			} else if equalFoldASCII(tagName, "button") {
				if buttonDepth > 0 {
					buttonDepth--
				}
			} else if equalFoldASCII(tagName, "svg") {
				if svgDepth > 0 {
					svgDepth--
				}
			} else if equalFoldASCII(tagName, "template") {
				if templateDepth > 0 {
					templateDepth--
				}
			}
			end := strings.IndexByte(s[j:], '>')
			if end < 0 {
				break
			}
			i = j + end + 1
			continue
		}

		// Must start with ASCII letter to be an HTML open tag.
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			continue
		}

		nameStart := i
		for i < n && isHTMLTagByte[s[i]] {
			i++
		}
		tagName := s[nameStart:i]

		// Parse attributes into stack buffer (0 allocations for tags with <=32 attrs).
		attrs := attrBuf[:0]
		selfClosing := false
		for i < n {
			for i < n && isSpaceByte[s[i]] {
				i++
			}
			if i >= n {
				break
			}
			ch := s[i]
			if ch == '>' {
				i++
				break
			}
			if ch == '/' {
				if i+1 < n && s[i+1] == '>' {
					selfClosing = true
					i += 2
					break
				}
				i++
				continue
			}
			aStart := i
			for i < n && isHTMLAttrByte[s[i]] {
				i++
			}
			aName := s[aStart:i]
			if len(aName) == 0 {
				i++
				continue
			}
			for i < n && isSpaceByte[s[i]] {
				i++
			}
			var aVal string
			if i < n && s[i] == '=' {
				i++
				for i < n && isSpaceByte[s[i]] {
					i++
				}
				if i < n {
					q := s[i]
					if q == '"' || q == '\'' {
						i++
						vStart := i
						endQ := strings.IndexByte(s[i:], q)
						if endQ < 0 {
							aVal = s[vStart:]
							i = n
						} else {
							aVal = s[vStart : i+endQ]
							i += endQ + 1
						}
					} else {
						vStart := i
						for i < n && !isSpaceByte[s[i]] && s[i] != '>' {
							i++
						}
						aVal = s[vStart:i]
					}
				}
			}
			attrs = append(attrs, htmlAttr{name: aName, val: aVal})
		}

		// Scan common attributes once per tag.
		var (
			hasAlt           bool
			hasWidth         bool
			hasHeight        bool
			hasHref          bool
			hrefVal          string
			hasSrc           bool
			srcVal           string
			hasType          bool
			typeVal          string
			languageVal      string
			hasDefer         bool
			hasAsync         bool
			hasAutoplay      bool
			hasMuted         bool
			targetVal        string
			relVal           string
			titleVal         string
			charsetVal       string
			httpEquiv        string
			metaName         string
			metaProp         string
			metaContent      string
			forVal           string
			loadingVal       string
			fetchPriorityVal string
			hasLangAttr      bool
			hasAriaName      bool
			isAriaHidden     bool
			isHidden         bool
		)

		for _, a := range attrs {
			an := a.name
			if !reportedJSLeak && ruleEnabled("html/no-js-leak", rulePrefix) {
				if strings.Contains(a.val, "[object Object]") {
					reportedJSLeak = true
					out = append(out, Finding{
						Rule:     "html/no-js-leak",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  fmt.Sprintf("attribute %s contains leaked \"[object Object]\"", an),
						Hint:     "format object properties explicitly before interpolating into HTML attributes",
					})
				} else if (equalFoldASCII(an, "href") || equalFoldASCII(an, "src") || equalFoldASCII(an, "action") || equalFoldASCII(an, "content")) &&
					(trimSpaceASCII(a.val) == "undefined" || trimSpaceASCII(a.val) == "NaN") {
					reportedJSLeak = true
					out = append(out, Finding{
						Rule:     "html/no-js-leak",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  fmt.Sprintf("attribute %s has leaked JavaScript value %q", an, trimSpaceASCII(a.val)),
						Hint:     "ensure the interpolated value is defined before rendering the attribute",
					})
				}
			}
			// Inline event handler check (onclick=, onerror=, ...)
			if !reportedInlineHandler && isInlineEventAttr(an) && ruleEnabled("html/no-inline-event-handlers", rulePrefix) {
				reportedInlineHandler = true
				out = append(out, Finding{
					Rule:     "html/no-inline-event-handlers",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     lineAt(lt),
					Message:  fmt.Sprintf("contains inline event handler %q", an+"="),
					Hint:     "attach listeners with addEventListener() in an external JS module so strict CSP script-src 'self' stays enforceable",
				})
			}

			switch len(an) {
			case 2:
				if equalFoldASCII(an, "id") && a.val != "" {
					if seenIDs == nil {
						seenIDs = make(map[string]bool, 16)
					}
					if templateDepth > 0 {
						// Template contents are separate trees; an id may repeat between them.
						if _, seen := seenIDs[a.val]; !seen {
							seenIDs[a.val] = false
						}
					} else if seenIDs[a.val] {
						if !reportedDuplicateID && ruleEnabled("html/no-duplicate-id", rulePrefix) {
							reportedDuplicateID = true
							out = append(out, Finding{
								Rule:     "html/no-duplicate-id",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(lt),
								Message:  fmt.Sprintf("duplicate id=%q in HTML document", a.val),
								Hint:     "IDs must be unique per document so <label for>, aria-labelledby, and getElementById() target the right element",
							})
						}
					} else {
						seenIDs[a.val] = true
					}
				}
			case 3:
				if equalFoldASCII(an, "alt") {
					hasAlt = true
				} else if equalFoldASCII(an, "src") {
					hasSrc = true
					srcVal = a.val
				} else if equalFoldASCII(an, "rel") {
					relVal = a.val
				} else if equalFoldASCII(an, "for") {
					forVal = a.val
				}
			case 4:
				if equalFoldASCII(an, "href") {
					hasHref = true
					hrefVal = a.val
				} else if equalFoldASCII(an, "type") {
					hasType = true
					typeVal = a.val
				} else if equalFoldASCII(an, "lang") && trimSpaceASCII(a.val) != "" {
					hasLangAttr = true
				} else if equalFoldASCII(an, "name") {
					metaName = a.val
				}
			case 5:
				if equalFoldASCII(an, "defer") {
					hasDefer = true
				} else if equalFoldASCII(an, "async") {
					hasAsync = true
				} else if equalFoldASCII(an, "muted") {
					hasMuted = true
				} else if equalFoldASCII(an, "title") {
					titleVal = a.val
				} else if equalFoldASCII(an, "width") {
					hasWidth = true
				}
			case 6:
				if equalFoldASCII(an, "srcset") {
					checkSrcset(a.val, lt)
				} else if equalFoldASCII(an, "poster") {
					checkLocalAsset(trimSpaceASCII(a.val), lt)
				} else if equalFoldASCII(an, "target") {
					targetVal = a.val
				} else if equalFoldASCII(an, "height") {
					hasHeight = true
				} else if equalFoldASCII(an, "hidden") {
					isHidden = true
				}
			case 7:
				if equalFoldASCII(an, "charset") {
					charsetVal = a.val
				} else if equalFoldASCII(an, "content") {
					metaContent = a.val
				} else if equalFoldASCII(an, "loading") {
					loadingVal = a.val
				}
			case 8:
				if equalFoldASCII(an, "autoplay") {
					hasAutoplay = true
				} else if equalFoldASCII(an, "language") {
					languageVal = a.val
				} else if equalFoldASCII(an, "property") {
					metaProp = a.val
				} else if equalFoldASCII(an, "tabindex") && !reportedPositiveTabindex && ruleEnabled("html/no-positive-tabindex", rulePrefix) {
					if ti, positive := parsePositiveIntASCII(a.val); positive {
						reportedPositiveTabindex = true
						out = append(out, Finding{
							Rule:     "html/no-positive-tabindex",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(lt),
							Message:  fmt.Sprintf("uses positive tabindex=\"%d\"", ti),
							Hint:     "use only tabindex=\"0\" or tabindex=\"-1\" and preserve natural DOM focus order",
						})
					}
				}
			case 10:
				if equalFoldASCII(an, "http-equiv") {
					httpEquiv = a.val
				} else if equalFoldASCII(an, "aria-label") && trimSpaceASCII(a.val) != "" {
					hasAriaName = true
				} else if equalFoldASCII(an, "commandfor") && trimSpaceASCII(a.val) != "" {
					idRefAttrs = appendIDRefs(idRefAttrs, "commandfor", a.val, lineAt(lt))
				}
			case 11:
				if equalFoldASCII(an, "imagesrcset") {
					checkSrcset(a.val, lt)
				} else if equalFoldASCII(an, "aria-hidden") && equalFoldASCII(trimSpaceASCII(a.val), "true") {
					isAriaHidden = true
				}
			case 13:
				if equalFoldASCII(an, "fetchpriority") {
					fetchPriorityVal = a.val
				} else if equalFoldASCII(an, "aria-controls") && trimSpaceASCII(a.val) != "" {
					idRefAttrs = appendIDRefs(idRefAttrs, "aria-controls", a.val, lineAt(lt))
				} else if equalFoldASCII(an, "popovertarget") && trimSpaceASCII(a.val) != "" {
					idRefAttrs = appendIDRefs(idRefAttrs, "popovertarget", a.val, lineAt(lt))
				}
			case 15:
				if equalFoldASCII(an, "aria-labelledby") && trimSpaceASCII(a.val) != "" {
					hasAriaName = true
					idRefAttrs = appendIDRefs(idRefAttrs, "aria-labelledby", a.val, lineAt(lt))
				}
			case 16:
				if equalFoldASCII(an, "aria-describedby") && trimSpaceASCII(a.val) != "" {
					idRefAttrs = appendIDRefs(idRefAttrs, "aria-describedby", a.val, lineAt(lt))
				}
			}
		}

		if !selfClosing {
			if equalFoldASCII(tagName, "svg") {
				svgDepth++
			} else if equalFoldASCII(tagName, "template") {
				templateDepth++
			} else if equalFoldASCII(tagName, "textarea") {
				inTextarea = true
			}
		}

		// URL attribute checks (local asset existence, mixed content, external CDN).
		for uIdx := range 2 {
			var rawURL string
			if uIdx == 0 {
				if !hasSrc {
					continue
				}
				rawURL = srcVal
			} else {
				if !hasHref {
					continue
				}
				rawURL = hrefVal
			}
			if len(rawURL) == 0 {
				continue
			}
			checkLocalAsset(rawURL, lt)
			if !reportedMixedContent && hasPrefixFoldASCII(rawURL, "http://") && ruleEnabled("html/no-mixed-content", rulePrefix) {
				if !hasPrefixFoldASCII(rawURL, "http://localhost") &&
					!hasPrefixFoldASCII(rawURL, "http://127.0.0.1") &&
					!hasPrefixFoldASCII(rawURL, "http://www.w3.org") {
					reportedMixedContent = true
					out = append(out, Finding{
						Rule:     "html/no-mixed-content",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  fmt.Sprintf("uses insecure http:// URL %q", rawURL),
						Hint:     "upgrade the URL to https:// so browsers do not block mixed content",
					})
				}
			}
			if !reportedProtoRelURL && len(rawURL) >= 3 && rawURL[0] == '/' && rawURL[1] == '/' && ruleEnabled("html/no-protocol-relative-urls", rulePrefix) {
				reportedProtoRelURL = true
				out = append(out, Finding{
					Rule:     "html/no-protocol-relative-urls",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     lineAt(lt),
					Message:  fmt.Sprintf("uses legacy protocol-relative URL %q", rawURL),
					Hint:     "replace //host/... with an explicit https://host/... URL",
				})
			}
			if !reportedExternalCDN && !equalFoldASCII(tagName, "a") && ruleEnabled("html/no-external-cdn", rulePrefix) {
				if matched, _ := findBannedCDNURL(rawURL); matched != "" {
					reportedExternalCDN = true
					out = append(out, Finding{
						Rule:     "html/no-external-cdn",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  fmt.Sprintf("loads asset from third-party CDN %q", matched),
						Hint:     "self-host fonts, styles, and scripts under public/ to eliminate third-party runtime dependencies and GDPR IP leaks",
					})
				}
			}
		}

		// Tag-specific rules (dispatch by tag length for speed).
		if !reportedDeprecated && isDeprecatedHTMLTag(tagName) && ruleEnabled("html/no-deprecated-tags", rulePrefix) {
			reportedDeprecated = true
			out = append(out, Finding{
				Rule:     "html/no-deprecated-tags",
				Severity: SeverityError,
				Repo:     repo.Name,
				File:     f.RelPath,
				Line:     lineAt(lt),
				Message:  fmt.Sprintf("uses deprecated HTML tag <%s>", strings.ToLower(tagName)),
				Hint:     "replace with semantic HTML elements and CSS styling",
			})
		}

		switch len(tagName) {
		case 1:
			if equalFoldASCII(tagName, "a") {
				if !reportedNestedInteractive && (aDepth > 0 || buttonDepth > 0) && ruleEnabled("html/no-nested-interactive", rulePrefix) {
					reportedNestedInteractive = true
					out = append(out, Finding{
						Rule:     "html/no-nested-interactive",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "nests <a> inside another interactive <a> or <button>",
						Hint:     "keep links and buttons siblings rather than nesting interactive elements (invalid HTML5 & broken accessibility)",
					})
				}
				if !selfClosing {
					aDepth++
					if !reportedMissingAccName && hasHref && !hasAriaName && trimSpaceASCII(titleVal) == "" && !isAriaHidden && !isHidden && ruleEnabled("html/accessible-interactive-name", rulePrefix) {
						if closeRel := indexAnchorEnd(s[i:]); closeRel >= 0 {
							if !hasAccessibleInnerName(s[i : i+closeRel]) {
								reportedMissingAccName = true
								out = append(out, Finding{
									Rule:     "html/accessible-interactive-name",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineAt(lt),
									Message:  "<a> link has no visible text, aria-label, title, or non-empty image alt text",
									Hint:     "add visible text or aria-label=\"...\" so screen readers can announce the link destination (WCAG 2.4.4 / 4.1.2)",
								})
							}
						}
					}
				}
				if !reportedNoopener && equalFoldASCII(targetVal, "_blank") && !containsWordFoldASCII(relVal, "noopener") && ruleEnabled("html/link-noopener", rulePrefix) {
					reportedNoopener = true
					out = append(out, Finding{
						Rule:     "html/link-noopener",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "contains <a target=\"_blank\"> without rel=\"noopener\"",
						Hint:     "add rel=\"noopener noreferrer\" to links that open in a new tab",
					})
				}
				if !reportedEmptyHref && hasHref && (hrefVal == "" || hrefVal == "#") && ruleEnabled("html/no-empty-href", rulePrefix) {
					reportedEmptyHref = true
					out = append(out, Finding{
						Rule:     "html/no-empty-href",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "contains anchor with empty or '#' href",
						Hint:     "use <button type=\"button\"> for interactive actions, or provide a real destination URL/fragment",
					})
				} else if hasHref {
					trimmedHref := trimSpaceASCII(hrefVal)
					if len(trimmedHref) > 1 && trimmedHref[0] == '#' {
						frag, _, _ := strings.Cut(trimmedHref[1:], ":~:") // drop text fragment directives
						if frag != "" && !equalFoldASCII(frag, "top") && !strings.ContainsAny(frag, "{}$") {
							anchorRefs = append(anchorRefs, anchorRef{id: frag, line: lineAt(lt)})
						}
					} else if len(trimmedHref) > 0 && len(pubFiles) > 0 && (ruleEnabled("html/internal-link-exists", rulePrefix) || ruleEnabled("html/no-link-to-redirect", rulePrefix)) {
						if target, isExplicitHTML, ok := resolveInternalPageLink(f.RelPath, pubRoot, trimmedHref); ok {
							if ruleEnabled("html/no-link-to-redirect", rulePrefix) {
								if !redirectMapLoaded {
									redirectMapLoaded = true
									redirectMap = loadStaticRedirectMap(repo, pubRoot)
								}
								if len(redirectMap) > 0 {
									trimmedTarget := strings.TrimSuffix(target, "/")
									dest, isRedir := redirectMap[target]
									if !isRedir && trimmedTarget != "" {
										dest, isRedir = redirectMap[trimmedTarget]
									}
									if isRedir && dest != target {
										if seenRedirectLinks == nil {
											seenRedirectLinks = map[string]bool{}
										}
										if !seenRedirectLinks[target] {
											seenRedirectLinks[target] = true
											out = append(out, Finding{
												Rule:     "html/no-link-to-redirect",
												Severity: SeverityError,
												Repo:     repo.Name,
												File:     f.RelPath,
												Line:     lineAt(lt),
												Message:  fmt.Sprintf("internal link %q points to redirected source %q (-> %q in _redirects)", trimmedHref, target, dest),
												Hint:     fmt.Sprintf("link directly to the canonical destination %q instead of the redirect", dest),
											})
										}
									}
								}
							}
							checkClean := !repo.HasSiteAPI() && pubFiles["/index.html"] && !hasPrefixFoldASCII(target, "/api/") && !hasPrefixFoldASCII(target, "/auth/")
							if ruleEnabled("html/internal-link-exists", rulePrefix) && (isExplicitHTML || checkClean) {
								if !redirectsLoaded {
									redirectsLoaded = true
									redirects = loadPublicRedirects(repo, pubRoot)
								}
								if !staticInternalTargetExists(target, pubFiles, redirects) && !staticInternalTargetExists(percentDecoded(target), pubFiles, redirects) {
									if seenMissingLinks == nil {
										seenMissingLinks = map[string]bool{}
									}
									if !seenMissingLinks[target] {
										seenMissingLinks[target] = true
										out = append(out, Finding{
											Rule:     "html/internal-link-exists",
											Severity: SeverityError,
											Repo:     repo.Name,
											File:     f.RelPath,
											Line:     lineAt(lt),
											Message:  fmt.Sprintf("broken internal link %q (no matching page under %s/)", trimmedHref, pubRoot),
											Hint:     fmt.Sprintf("create the target page under %s/ or fix the href", pubRoot),
										})
									}
								}
							}
						}
					}
				}
			}
		case 2:
			if equalFoldASCII(tagName, "h1") {
				if templateDepth == 0 {
					h1Count++
				}
				if h1Count > 1 && !reportedMultiH1 && ruleEnabled("html/no-multiple-h1", rulePrefix) {
					reportedMultiH1 = true
					out = append(out, Finding{
						Rule:     "html/no-multiple-h1",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "HTML document contains multiple <h1> elements",
						Hint:     "use a single primary <h1> per page and <h2>-<h6> for section hierarchy",
					})
				}
			}
		case 3:
			if equalFoldASCII(tagName, "img") {
				if !reportedImgAlt && !hasAlt && ruleEnabled("html/img-alt", rulePrefix) {
					reportedImgAlt = true
					out = append(out, Finding{
						Rule:     "html/img-alt",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "contains <img> without an alt attribute",
						Hint:     "add descriptive alt=\"...\" text for content images, or alt=\"\" for purely decorative images",
					})
				}
				if !reportedImgDims && (!hasWidth || !hasHeight) && ruleEnabled("html/img-dimensions", rulePrefix) {
					reportedImgDims = true
					out = append(out, Finding{
						Rule:     "html/img-dimensions",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "<img> is missing explicit width and/or height attributes",
						Hint:     "add intrinsic width and height attributes to prevent Cumulative Layout Shift (CLS)",
					})
				}
				if !reportedLazyLCP && equalFoldASCII(trimSpaceASCII(loadingVal), "lazy") && equalFoldASCII(trimSpaceASCII(fetchPriorityVal), "high") && ruleEnabled("html/no-lazy-lcp", rulePrefix) {
					reportedLazyLCP = true
					out = append(out, Finding{
						Rule:     "html/no-lazy-lcp",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  `<img> combines loading="lazy" with fetchpriority="high"`,
						Hint:     `remove loading="lazy" from high-priority above-the-fold LCP images so the browser fetches them immediately`,
					})
				}
			}
		case 4:
			if equalFoldASCII(tagName, "head") {
				if !selfClosing {
					inHead = true
				}
			} else if equalFoldASCII(tagName, "body") {
				inHead = false // </head> is optional
			} else if equalFoldASCII(tagName, "html") {
				htmlTagLine = lineAt(lt)
				if hasLangAttr {
					hasLang = true
				}
			} else if equalFoldASCII(tagName, "meta") {
				if equalFoldASCII(charsetVal, "utf-8") {
					hasCharset = true
				}
				if !reportedMetaRefresh && equalFoldASCII(httpEquiv, "refresh") && ruleEnabled("html/no-meta-refresh", rulePrefix) {
					reportedMetaRefresh = true
					out = append(out, Finding{
						Rule:     "html/no-meta-refresh",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "uses <meta http-equiv=\"refresh\"> redirect",
						Hint:     "use HTTP 301/308 redirects in the Cloudflare Worker instead of meta refresh (WCAG & SEO)",
					})
				}
				if equalFoldASCII(metaName, "viewport") {
					hasViewport = true
					if viewportZoomLockedLine == 0 && viewportDisablesZoom(metaContent) {
						viewportZoomLockedLine = lineAt(lt)
					}
				} else if equalFoldASCII(metaName, "description") && trimSpaceASCII(metaContent) != "" {
					hasMetaDesc = true
				}
				if equalFoldASCII(metaProp, "og:image") && ruleEnabled("html/og-image-format", rulePrefix) {
					if address, _, _ := strings.Cut(trimSpaceASCII(metaContent), "?"); hasSuffixFoldASCII(address, ".avif") || hasSuffixFoldASCII(address, ".svg") {
						out = append(out, Finding{
							Rule:     "html/og-image-format",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(lt),
							Message:  fmt.Sprintf("og:image %q is in a format that LinkedIn, Slack and others do not show", address),
							Hint:     "use a JPEG or PNG of about 1200x630; for ReAI product images use shareImageUrl(url) from @reai/site-sdk",
						})
					}
				}
				if !reportedOgImage && equalFoldASCII(metaProp, "og:image") && ruleEnabled("html/og-image-absolute", rulePrefix) {
					val := trimSpaceASCII(metaContent)
					if val != "" && !hasPrefixFoldASCII(val, "https://") {
						reportedOgImage = true
						out = append(out, Finding{
							Rule:     "html/og-image-absolute",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(lt),
							Message:  fmt.Sprintf("og:image %q is not an absolute https:// URL", val),
							Hint:     "use a full https://<domain>/... URL for og:image so social crawlers can fetch the preview image",
						})
					}
				}
			} else if equalFoldASCII(tagName, "link") {
				if !reportedLegacyScriptType && equalFoldASCII(trimSpaceASCII(typeVal), "text/css") && ruleEnabled("html/no-legacy-script-type", rulePrefix) {
					reportedLegacyScriptType = true
					out = append(out, Finding{
						Rule:     "html/no-legacy-script-type",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  `<link> declares obsolete type="text/css"`,
						Hint:     `remove redundant type="text/css" from <link rel="stylesheet">`,
					})
				}
				if containsWordFoldASCII(relVal, "canonical") {
					canonicalCount++
					if canonicalCount > 1 && !reportedDupCanonical && ruleEnabled("html/no-duplicate-canonical", rulePrefix) {
						reportedDupCanonical = true
						out = append(out, Finding{
							Rule:     "html/no-duplicate-canonical",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(lt),
							Message:  "contains duplicate <link rel=\"canonical\"> elements in the same document",
							Hint:     "keep a single canonical <link rel=\"canonical\"> per HTML document so search engines do not ignore both",
						})
					}
					if !reportedCanonical && ruleEnabled("html/canonical-https", rulePrefix) {
						val := trimSpaceASCII(hrefVal)
						if !hasPrefixFoldASCII(val, "https://") {
							reportedCanonical = true
							out = append(out, Finding{
								Rule:     "html/canonical-https",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(lt),
								Message:  fmt.Sprintf("canonical link href %q is not an absolute https:// URL", val),
								Hint:     "use a full https://<canonical-domain>/... URL for <link rel=\"canonical\">",
							})
						}
					}
				}
			}
		case 5:
			if equalFoldASCII(tagName, "title") && !selfClosing {
				closeRel := indexFoldASCII(s[i:], "</title")
				if closeRel >= 0 {
					if svgDepth == 0 && trimSpaceASCII(s[i:i+closeRel]) != "" {
						hasTitle = true
					}
					gt := strings.IndexByte(s[i+closeRel:], '>')
					if gt < 0 {
						i = n
					} else {
						i = i + closeRel + gt + 1
					}
				}
			} else if equalFoldASCII(tagName, "video") {
				if !reportedAutoplayVideo && hasAutoplay && !hasMuted && ruleEnabled("html/no-autoplay-unmuted-video", rulePrefix) {
					reportedAutoplayVideo = true
					out = append(out, Finding{
						Rule:     "html/no-autoplay-unmuted-video",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "<video autoplay> is missing the muted attribute",
						Hint:     "add muted playsinline to autoplaying <video> elements so browsers permit playback without startling users",
					})
				}
			} else if equalFoldASCII(tagName, "style") {
				if !reportedLegacyScriptType && equalFoldASCII(trimSpaceASCII(typeVal), "text/css") && ruleEnabled("html/no-legacy-script-type", rulePrefix) {
					reportedLegacyScriptType = true
					out = append(out, Finding{
						Rule:     "html/no-legacy-script-type",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  `<style> declares obsolete type="text/css"`,
						Hint:     `remove redundant type="text/css" from <style>`,
					})
				}
				if !selfClosing {
					closeRel := indexFoldASCII(s[i:], "</style")
					if closeRel < 0 {
						i = n
					} else {
						gt := strings.IndexByte(s[i+closeRel:], '>')
						if gt < 0 {
							i = n
						} else {
							i = i + closeRel + gt + 1
						}
					}
				}
			} else if equalFoldASCII(tagName, "label") && forVal != "" && !strings.Contains(forVal, "${") && !strings.Contains(forVal, "{{") {
				labelFors = append(labelFors, labelForRef{id: forVal, line: lineAt(lt)})
			}
		case 6:
			if equalFoldASCII(tagName, "script") {
				if !reportedLegacyScriptType && (equalFoldASCII(trimSpaceASCII(typeVal), "text/javascript") || equalFoldASCII(trimSpaceASCII(typeVal), "application/javascript")) && ruleEnabled("html/no-legacy-script-type", rulePrefix) {
					reportedLegacyScriptType = true
					out = append(out, Finding{
						Rule:     "html/no-legacy-script-type",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  fmt.Sprintf(`<script> declares obsolete type=%q`, trimSpaceASCII(typeVal)),
						Hint:     `omit legacy type="text/javascript" (or use type="module" for ES modules)`,
					})
				}
				if !reportedLegacyScriptType && equalFoldASCII(trimSpaceASCII(languageVal), "javascript") && ruleEnabled("html/no-legacy-script-type", rulePrefix) {
					reportedLegacyScriptType = true
					out = append(out, Finding{
						Rule:     "html/no-legacy-script-type",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  fmt.Sprintf(`<script> declares obsolete language=%q`, trimSpaceASCII(languageVal)),
						Hint:     `remove the obsolete language attribute (or use type="module" for ES modules)`,
					})
				}
				if inHead && !reportedSyncScript && hasSrc && !hasDefer && !hasAsync &&
					!containsFoldASCII(typeVal, "module") && !containsFoldASCII(typeVal, "ld+json") &&
					ruleEnabled("html/no-sync-script-in-head", rulePrefix) {
					reportedSyncScript = true
					out = append(out, Finding{
						Rule:     "html/no-sync-script-in-head",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "render-blocking <script src> in <head> without defer, async, or type=\"module\"",
						Hint:     "add defer or type=\"module\" to <script> tags in <head> so HTML parsing is not blocked",
					})
				}
				if !selfClosing {
					closeRel := indexFoldASCII(s[i:], "</script")
					if closeRel < 0 {
						i = n
					} else {
						if !hasSrc {
							scriptType := strings.ToLower(trimSpaceASCII(typeVal))
							body := trimSpaceASCII(s[i : i+closeRel])
							if scriptType == "application/ld+json" && ruleEnabled("html/valid-jsonld", rulePrefix) {
								if len(body) > 0 && !strings.Contains(body, "${") && !strings.Contains(body, "{{") {
									var v any
									if err := json.Unmarshal([]byte(body), &v); err != nil {
										out = append(out, Finding{
											Rule:     "html/valid-jsonld",
											Severity: SeverityError,
											Repo:     repo.Name,
											File:     f.RelPath,
											Line:     lineAt(lt),
											Message:  fmt.Sprintf("invalid JSON-LD inside <script type=\"application/ld+json\">: %v", err),
											Hint:     "fix the JSON syntax error so search engines can parse the structured data",
										})
									}
								}
							} else if len(body) > 0 && isExecutableScriptType(scriptType) &&
								!containsFoldASCII(s[lt:i], "nonce=") &&
								ruleEnabled("html/no-inline-script", rulePrefix) {
								out = append(out, Finding{
									Rule:     "html/no-inline-script",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineAt(lt),
									Message:  "contains an executable inline <script> block that strict CSP script-src 'self' blocks at runtime",
									Hint:     "move executable JavaScript to an external file in public/ and load it via <script src=\"/...\" type=\"module\"> (or defer)",
								})
							}
						}
						gt := strings.IndexByte(s[i+closeRel:], '>')
						if gt < 0 {
							i = n
						} else {
							i = i + closeRel + gt + 1
						}
					}
				}
			} else if equalFoldASCII(tagName, "iframe") {
				if !reportedUnlabeledIframe && trimSpaceASCII(titleVal) == "" && ruleEnabled("html/no-unlabeled-iframe", rulePrefix) {
					reportedUnlabeledIframe = true
					out = append(out, Finding{
						Rule:     "html/no-unlabeled-iframe",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "<iframe> is missing a non-empty title attribute",
						Hint:     "add title=\"...\" describing the embedded content for screen readers (WCAG 4.1.2)",
					})
				}
			} else if equalFoldASCII(tagName, "button") {
				if !reportedNestedInteractive && (aDepth > 0 || buttonDepth > 0) && ruleEnabled("html/no-nested-interactive", rulePrefix) {
					reportedNestedInteractive = true
					out = append(out, Finding{
						Rule:     "html/no-nested-interactive",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "nests <button> inside another interactive <a> or <button>",
						Hint:     "keep links and buttons siblings rather than nesting interactive elements (invalid HTML5 & broken accessibility)",
					})
				}
				if !selfClosing {
					buttonDepth++
					if !reportedMissingAccName && !hasAriaName && trimSpaceASCII(titleVal) == "" && !isAriaHidden && !isHidden && ruleEnabled("html/accessible-interactive-name", rulePrefix) {
						if closeRel := indexFoldASCII(s[i:], "</button"); closeRel >= 0 {
							if !hasAccessibleInnerName(s[i : i+closeRel]) {
								reportedMissingAccName = true
								out = append(out, Finding{
									Rule:     "html/accessible-interactive-name",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineAt(lt),
									Message:  "<button> has no visible text, aria-label, title, or non-empty image alt text",
									Hint:     "add visible text or aria-label=\"...\" on icon-only buttons so screen readers can announce the action (WCAG 4.1.2)",
								})
							}
						}
					}
				}
				if !reportedButtonType && !hasType && ruleEnabled("html/button-type", rulePrefix) {
					reportedButtonType = true
					out = append(out, Finding{
						Rule:     "html/button-type",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(lt),
						Message:  "<button> is missing an explicit type attribute",
						Hint:     "set type=\"button\", type=\"submit\", or type=\"reset\" to prevent accidental form submissions",
					})
				}
			}
		}
	}

	hasID := func(id string) bool {
		_, ok := seenIDs[id]
		return ok
	}

	// Cross-check <label for="x"> against IDs collected in this document.
	if len(labelFors) > 0 && ruleEnabled("html/label-for-exists", rulePrefix) {
		for _, lf := range labelFors {
			if !hasID(lf.id) {
				out = append(out, Finding{
					Rule:     "html/label-for-exists",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     lf.line,
					Message:  fmt.Sprintf("<label for=%q> references an id that does not exist in this document", lf.id),
					Hint:     fmt.Sprintf("ensure an element with id=%q exists or wrap the input inside <label>", lf.id),
				})
				break
			}
		}
	}

	// Cross-check same-page <a href="#x"> links against IDs collected in this document.
	// Only enforce on full HTML documents; header/nav fragments reference IDs defined in the parent layout.
	if isFullDoc && len(anchorRefs) > 0 && ruleEnabled("html/anchor-target-exists", rulePrefix) {
		var seenBrokenAnchor map[string]bool
		for _, ar := range anchorRefs {
			if !hasID(ar.id) && !hasID(percentDecoded(ar.id)) {
				if seenBrokenAnchor == nil {
					seenBrokenAnchor = map[string]bool{}
				}
				if !seenBrokenAnchor[ar.id] {
					seenBrokenAnchor[ar.id] = true
					out = append(out, Finding{
						Rule:     "html/anchor-target-exists",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     ar.line,
						Message:  fmt.Sprintf("<a href=\"#%s\"> targets an id that does not exist in this document", ar.id),
						Hint:     fmt.Sprintf("add id=%q to the destination element or fix the anchor link", ar.id),
					})
				}
			}
		}
	}

	// Cross-check aria-labelledby / aria-describedby / aria-controls / popovertarget / commandfor IDREFs.
	if isFullDoc && len(idRefAttrs) > 0 && ruleEnabled("html/idref-exists", rulePrefix) {
		var seenBrokenIDRef map[string]bool
		for _, ref := range idRefAttrs {
			if !hasID(ref.id) {
				if seenBrokenIDRef == nil {
					seenBrokenIDRef = map[string]bool{}
				}
				key := ref.attr + ":" + ref.id
				if !seenBrokenIDRef[key] {
					seenBrokenIDRef[key] = true
					out = append(out, Finding{
						Rule:     "html/idref-exists",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     ref.line,
						Message:  fmt.Sprintf("%s=%q references an id that does not exist in this document", ref.attr, ref.id),
						Hint:     fmt.Sprintf("add id=%q to the target element or fix the %s attribute", ref.id, ref.attr),
					})
				}
			}
		}
	}

	if isFullDoc {
		if htmlTagLine > 0 && !hasLang && ruleEnabled("html/lang-attr", rulePrefix) {
			out = append(out, Finding{
				Rule:     "html/lang-attr",
				Severity: SeverityError,
				Repo:     repo.Name,
				File:     f.RelPath,
				Line:     htmlTagLine,
				Message:  "<html> element is missing a lang attribute",
				Hint:     "set <html lang=\"nb\"> or <html lang=\"en\"> for screen readers and search engines",
			})
		}
		if !hasTitle && ruleEnabled("html/page-title", rulePrefix) {
			out = append(out, Finding{
				Rule:     "html/page-title",
				Severity: SeverityError,
				Repo:     repo.Name,
				File:     f.RelPath,
				Line:     1,
				Message:  "HTML document is missing a non-empty <title> element",
				Hint:     "add a descriptive <title> inside <head> for SEO and browser tab accessibility",
			})
		}
		if !hasCharset && ruleEnabled("html/charset-utf8", rulePrefix) {
			out = append(out, Finding{
				Rule:     "html/charset-utf8",
				Severity: SeverityError,
				Repo:     repo.Name,
				File:     f.RelPath,
				Line:     1,
				Message:  "missing <meta charset=\"utf-8\">",
				Hint:     "add <meta charset=\"utf-8\"> as the first element inside <head> so Norwegian characters (æøå) always render cleanly",
			})
		}
		if !hasMetaDesc && ruleEnabled("html/meta-description", rulePrefix) {
			if !hasSuffixFoldASCII(f.RelPath, "/404.html") && !equalFoldASCII(f.RelPath, "404.html") {
				out = append(out, Finding{
					Rule:     "html/meta-description",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     1,
					Message:  "missing non-empty <meta name=\"description\">",
					Hint:     "add <meta name=\"description\" content=\"...\"> inside <head> for search engine snippets",
				})
			}
		}
		if ruleEnabled("html/viewport-meta", rulePrefix) {
			if !hasViewport {
				out = append(out, Finding{
					Rule:     "html/viewport-meta",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     1,
					Message:  "missing <meta name=\"viewport\">",
					Hint:     "add <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"> inside <head>",
				})
			} else if viewportZoomLockedLine > 0 {
				out = append(out, Finding{
					Rule:     "html/viewport-meta",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     viewportZoomLockedLine,
					Message:  "viewport meta disables user zooming (user-scalable=no / maximum-scale=1)",
					Hint:     "use content=\"width=device-width, initial-scale=1\" without restricting pinch-to-zoom",
				})
			}
		}
	}

	return out
}

// findHTMLPlaceholder checks a visible HTML text node (outside comments/scripts/styles)
// with zero allocations for Lorem ipsum, TODO:, FIXME:, or via.placeholder.com.
func findHTMLPlaceholder(text string) (string, int) {
	if len(text) < 5 {
		return "", -1
	}
	if idx := indexFoldASCII(text, "lorem"); idx >= 0 {
		j := idx + 5
		if j < len(text) && isSpaceByte[text[j]] {
			for j < len(text) && isSpaceByte[text[j]] {
				j++
			}
			if hasPrefixFoldASCII(text[j:], "ipsum") {
				return text[idx : j+5], idx
			}
		}
	}
	if idx := indexFoldASCII(text, "via.placeholder.com"); idx >= 0 {
		return text[idx : idx+len("via.placeholder.com")], idx
	}
	for _, marker := range [...]string{"todo", "fixme"} {
		for i := 0; i < len(text); {
			rel := indexFoldASCII(text[i:], marker)
			if rel < 0 {
				break
			}
			pos := i + rel
			prevOK := pos == 0 || !isIdentByte[text[pos-1]]
			j := pos + len(marker)
			for j < len(text) && isSpaceByte[text[j]] {
				j++
			}
			if prevOK && j < len(text) && text[j] == ':' {
				return text[pos : j+1], pos
			}
			i = pos + len(marker)
		}
	}
	return "", -1
}

func findHTMLJSLeak(text string) (string, int) {
	if idx := strings.Index(text, "[object Object]"); idx >= 0 {
		return "[object Object]", idx
	}
	trimmed := trimSpaceASCII(text)
	if trimmed == "undefined" || trimmed == "NaN" {
		return trimmed, strings.Index(text, trimmed)
	}
	return "", -1
}

// hasAccessibleInnerName reports whether the inner HTML of a <button> or <a href>
// provides an accessible name via visible text, non-empty img alt, aria-label, or SVG <title>.
func hasAccessibleInnerName(inner string) bool {
	if strings.Contains(inner, "${") || strings.Contains(inner, "{{") {
		return true
	}
	n := len(inner)
	inSVG := false
	for i := 0; i < n; {
		if inner[i] == '<' {
			if strings.HasPrefix(inner[i:], "<!--") {
				end := strings.Index(inner[i+4:], "-->")
				if end < 0 {
					return false
				}
				i = i + 4 + end + 3
				continue
			}
			gt := strings.IndexByte(inner[i:], '>')
			if gt < 0 {
				return false
			}
			tag := inner[i+1 : i+gt]
			lowerTag := strings.ToLower(tag)
			trimmedTag := strings.TrimSpace(lowerTag)
			if strings.HasPrefix(trimmedTag, "svg") && (len(trimmedTag) == 3 || isSpaceByte[trimmedTag[3]] || trimmedTag[3] == '/') {
				inSVG = true
			} else if strings.HasPrefix(trimmedTag, "/svg") {
				inSVG = false
			} else if inSVG && strings.HasPrefix(trimmedTag, "title") {
				if closeRel := indexFoldASCII(inner[i+gt+1:], "</title"); closeRel >= 0 {
					if trimSpaceASCII(inner[i+gt+1:i+gt+1+closeRel]) != "" {
						return true
					}
				}
			}
			// Check non-empty alt="...", aria-label="...", or aria-labelledby="..." on child elements (e.g. <img> / <svg>).
			for _, attr := range [...]string{"alt=", "aria-label=", "aria-labelledby="} {
				if idx := strings.Index(lowerTag, attr); idx >= 0 {
					rest := strings.TrimSpace(tag[idx+len(attr):])
					if rest != "" && attr == "alt=" && rest[0] != '"' && rest[0] != '\'' {
						return true // unquoted, so never empty
					}
					if len(rest) >= 2 && (rest[0] == '"' || rest[0] == '\'') {
						q := rest[0]
						if endQ := strings.IndexByte(rest[1:], q); endQ > 0 && trimSpaceASCII(rest[1:1+endQ]) != "" {
							return true
						}
					}
				}
			}
			i += gt + 1
			continue
		}
		if !inSVG && !isSpaceByte[inner[i]] {
			return true
		}
		i++
	}
	return false
}

func appendIDRefs(dst []idRefAttr, attr, val string, line int) []idRefAttr {
	if strings.Contains(val, "${") || strings.Contains(val, "{{") {
		return dst
	}
	for tok := range strings.FieldsSeq(val) {
		if tok != "" {
			dst = append(dst, idRefAttr{attr: attr, id: tok, line: line})
		}
	}
	return dst
}
