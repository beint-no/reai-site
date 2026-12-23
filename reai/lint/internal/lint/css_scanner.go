package lint

import (
	"fmt"
	"strings"
)

// runCSSBatch evaluates all enabled css/* rules in a single zero-allocation byte-level pass
// over each stylesheet, skipping /* ... */ comments on the fly with zero copies and zero regexes.
func runCSSBatch(repo *RepoContext, rulePrefix string) []Finding {
	if len(repo.FrontendCSS) == 0 {
		return nil
	}
	var out []Finding
	for _, f := range repo.FrontendCSS {
		out = scanCSSFile(repo, f, rulePrefix, out)
	}
	return out
}

func isExternalCSSVarPrefix(name string) bool {
	return strings.HasPrefix(name, "--wa-") ||
		strings.HasPrefix(name, "--sl-") ||
		strings.HasPrefix(name, "--r-") ||
		strings.HasPrefix(name, "--tw-")
}

func hasCSSVarDefinition(content, varName string, requireColon bool) bool {
	off := 0
	for off < len(content) {
		rel := strings.Index(content[off:], varName)
		if rel < 0 {
			return false
		}
		pos := off + rel
		after := pos + len(varName)
		prevOK := pos == 0 || !isCSSIdentByte[content[pos-1]]
		nextOK := after == len(content) || !isCSSIdentByte[content[after]]
		if prevOK && nextOK {
			if !requireColon || strings.HasSuffix(strings.TrimRight(content[:pos], " \t\r\n\f"), "@property") {
				return true
			}
			k := after
			for k < len(content) && isSpaceByte[content[k]] {
				k++
			}
			if k < len(content) && content[k] == ':' {
				return true
			}
		}
		off = after
	}
	return false
}

func isCSSVarDefinedInRepo(repo *RepoContext, varName string) bool {
	for _, f := range repo.FrontendCSS {
		if hasCSSVarDefinition(f.Content, varName, true) {
			return true
		}
	}
	for _, f := range repo.FrontendHTML {
		if hasCSSVarDefinition(f.Content, varName, false) {
			return true
		}
	}
	for _, f := range repo.FrontendJS {
		if hasCSSVarDefinition(f.Content, varName, false) {
			return true
		}
	}
	for _, f := range repo.WorkerSources {
		if hasCSSVarDefinition(f.Content, varName, false) {
			return true
		}
	}
	return false
}

// isCSSSelectorTail reports whether rest runs into '{' before the statement ends, so a nested
// `a:hover #faded {` is a selector rather than a declaration with a hex color.
func isCSSSelectorTail(rest string) bool {
	end := strings.IndexAny(rest, "{};")
	return end >= 0 && rest[end] == '{'
}

func isLegacyVendorPrefixProp(prop string) bool {
	if len(prop) < 7 || prop[0] != '-' {
		return false
	}
	var rest string
	if hasPrefixFoldASCII(prop, "-webkit-") {
		rest = prop[8:]
	} else if hasPrefixFoldASCII(prop, "-moz-") {
		rest = prop[5:]
	} else if hasPrefixFoldASCII(prop, "-ms-") {
		rest = prop[4:]
	} else if hasPrefixFoldASCII(prop, "-o-") {
		rest = prop[3:]
	} else {
		return false
	}
	return equalFoldASCII(rest, "transition") ||
		equalFoldASCII(rest, "transform") ||
		equalFoldASCII(rest, "border-radius") ||
		equalFoldASCII(rest, "box-shadow") ||
		equalFoldASCII(rest, "flex") ||
		equalFoldASCII(rest, "animation") ||
		equalFoldASCII(rest, "linear-gradient")
}

func deprecatedCSSPropertyReplacement(prop string) (string, bool) {
	if equalFoldASCII(prop, "word-wrap") {
		return "overflow-wrap", true
	}
	if equalFoldASCII(prop, "grid-gap") {
		return "gap", true
	}
	if equalFoldASCII(prop, "grid-row-gap") {
		return "row-gap", true
	}
	if equalFoldASCII(prop, "grid-column-gap") {
		return "column-gap", true
	}
	if equalFoldASCII(prop, "page-break-before") {
		return "break-before", true
	}
	if equalFoldASCII(prop, "page-break-after") {
		return "break-after", true
	}
	if equalFoldASCII(prop, "page-break-inside") {
		return "break-inside", true
	}
	return "", false
}

func isCheckedCSSAssetExt(path string) bool {
	dot := strings.LastIndexByte(path, '.')
	if dot < 0 {
		return false
	}
	ext := path[dot:]
	switch len(ext) {
	case 4:
		return equalFoldASCII(ext, ".svg") || equalFoldASCII(ext, ".png") ||
			equalFoldASCII(ext, ".jpg") || equalFoldASCII(ext, ".ico")
	case 5:
		return equalFoldASCII(ext, ".webp") || equalFoldASCII(ext, ".jpeg") ||
			equalFoldASCII(ext, ".avif") || equalFoldASCII(ext, ".woff")
	case 6:
		return equalFoldASCII(ext, ".woff2")
	}
	return false
}

func scanCSSFile(repo *RepoContext, f SourceFile, rulePrefix string, out []Finding) []Finding {
	s := f.Content
	n := len(s)

	pubRoot, inPublic := publicRootOf(f.RelPath)
	var pubFiles map[string]bool
	if inPublic {
		pubFiles = repo.PublicFiles[pubRoot]
	}

	var (
		seenMissing map[string]bool

		braceDepth         int
		inFontFace         bool
		fontFaceDepth      int
		fontFaceLine       int
		fontFaceHasDisplay bool
		inKeyframes        bool
		keyframesDepth     int
		pendingFontFace    bool
		pendingKeyframes   bool
		hasKeyframes       bool
		keyframesFirstLine int
		hasReducedMotion   bool
		atStmtStart        = true // true after start of file, '{', ';', or '}'
		inDeclValue        bool   // true after property ':' until ';', '}', or '{'
		curProp            string

		reportedVendorPrefix    bool
		reportedImport          bool
		reportedDeprecatedProp  bool
		reportedTransitionAll   bool
		reportedExternalCDN     bool
		reportedFontDisplay     bool
		reportedInvalidHex      bool
		reportedImportantInKF   bool
		reportedCSSExpression   bool
		reportedMagicZIndex     bool
		reported100vh           bool
		reportedFloatLayout     bool
		reportedUnbalancedBrace bool
		seenUndefinedVar        map[string]bool
	)

	line := 1
	linePos := 0
	lineAt := func(offset int) int {
		if offset > linePos {
			line += strings.Count(s[linePos:offset], "\n")
			linePos = offset
		}
		return line
	}

	for i := 0; i < n; {
		b := s[i]

		// Skip whitespace
		if isSpaceByte[b] {
			i++
			continue
		}

		// Skip CSS block comments /* ... */
		if b == '/' && i+1 < n && s[i+1] == '*' {
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				break
			}
			i = i + 2 + end + 2
			continue
		}

		// Escaped character outside strings, e.g. the quotes in .before\:content-\[\'\'\]
		if b == '\\' {
			atStmtStart = false
			i += 2
			continue
		}

		// String literals "..." or '...'
		if b == '"' || b == '\'' {
			q := b
			start := i + 1
			i++
			for i < n {
				if s[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if s[i] == q {
					break
				}
				i++
			}
			if !reportedExternalCDN && ruleEnabled("css/no-external-cdn", rulePrefix) {
				if matched, off := findBannedCDNURL(s[start:i]); matched != "" {
					reportedExternalCDN = true
					out = append(out, Finding{
						Rule:     "css/no-external-cdn",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start + off),
						Message:  fmt.Sprintf("references third-party CDN %q", matched),
						Hint:     "self-host .woff2 fonts and assets under public/ so CSP stays strict and visitor IPs are not leaked",
					})
				}
			}
			if i < n {
				i++
			}
			atStmtStart = false
			continue
		}

		if b == '{' {
			braceDepth++
			if pendingFontFace {
				inFontFace = true
				fontFaceDepth = braceDepth
				fontFaceHasDisplay = false
				pendingFontFace = false
			}
			if pendingKeyframes {
				inKeyframes = true
				keyframesDepth = braceDepth
				pendingKeyframes = false
			}
			atStmtStart = true
			inDeclValue = false
			curProp = ""
			i++
			continue
		}

		if b == '}' {
			if inFontFace && braceDepth == fontFaceDepth {
				if !fontFaceHasDisplay && !reportedFontDisplay && ruleEnabled("css/font-display-swap", rulePrefix) {
					reportedFontDisplay = true
					out = append(out, Finding{
						Rule:     "css/font-display-swap",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     fontFaceLine,
						Message:  "@font-face block is missing font-display",
						Hint:     "add font-display: swap; (or optional) inside @font-face so text renders immediately while webfonts load",
					})
				}
				inFontFace = false
			}
			if inKeyframes && braceDepth == keyframesDepth {
				inKeyframes = false
			}
			if braceDepth > 0 {
				braceDepth--
			} else if !reportedUnbalancedBrace && ruleEnabled("css/no-unbalanced-braces", rulePrefix) {
				reportedUnbalancedBrace = true
				out = append(out, Finding{
					Rule:     "css/no-unbalanced-braces",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     lineAt(i),
					Message:  "unexpected closing '}' with no matching '{'",
					Hint:     "fix unbalanced curly braces in this stylesheet",
				})
			}
			atStmtStart = true
			inDeclValue = false
			curProp = ""
			i++
			continue
		}

		if b == ';' {
			atStmtStart = true
			inDeclValue = false
			curProp = ""
			pendingFontFace = false
			pendingKeyframes = false
			i++
			continue
		}

		// At-rules: @import, @keyframes, @font-face, @media
		if b == '@' {
			start := i
			i++
			for i < n && isCSSIdentByte[s[i]] {
				i++
			}
			atName := s[start+1 : i]
			if equalFoldASCII(atName, "import") {
				if !reportedImport && ruleEnabled("css/no-import", rulePrefix) {
					reportedImport = true
					out = append(out, Finding{
						Rule:     "css/no-import",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  "uses render-blocking @import",
						Hint:     "load stylesheets in parallel via <link rel=\"stylesheet\"> in HTML or concatenate them at build time",
					})
				}
			} else if equalFoldASCII(atName, "font-face") {
				pendingFontFace = true
				fontFaceLine = lineAt(start)
			} else if equalFoldASCII(atName, "keyframes") {
				pendingKeyframes = true
				if !hasKeyframes {
					hasKeyframes = true
					keyframesFirstLine = lineAt(start)
				}
			}
			atStmtStart = false
			continue
		}

		// !important inside @keyframes
		if b == '!' && inKeyframes && !reportedImportantInKF && ruleEnabled("css/no-important-in-keyframes", rulePrefix) {
			j := i + 1
			for j < n && isSpaceByte[s[j]] {
				j++
			}
			if hasPrefixFoldASCII(s[j:], "important") {
				after := j + len("important")
				if after == n || !isCSSIdentByte[s[after]] {
					reportedImportantInKF = true
					out = append(out, Finding{
						Rule:     "css/no-important-in-keyframes",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(i),
						Message:  "uses !important inside @keyframes (ignored by browsers)",
						Hint:     "remove !important from @keyframes declarations",
					})
				}
			}
			i++
			continue
		}

		// Invalid 5-digit or 7-digit hex colors inside declaration values
		if b == '#' && inDeclValue && !reportedInvalidHex && ruleEnabled("css/no-invalid-hex", rulePrefix) {
			j := i + 1
			for j < n && isHexByte[s[j]] {
				j++
			}
			hexLen := j - (i + 1)
			if (hexLen == 5 || hexLen == 7) && (j == n || !isCSSIdentByte[s[j]]) && !isCSSSelectorTail(s[j:]) {
				reportedInvalidHex = true
				out = append(out, Finding{
					Rule:     "css/no-invalid-hex",
					Severity: SeverityError,
					Repo:     repo.Name,
					File:     f.RelPath,
					Line:     lineAt(i),
					Message:  fmt.Sprintf("contains invalid hex color %q", s[i:j]),
					Hint:     "valid CSS hex colors have 3, 4, 6, or 8 hex digits (#rgb, #rgba, #rrggbb, #rrggbbaa)",
				})
			}
			i = j
			continue
		}

		// Numbers / viewport units (100vh) and extreme z-index (> 9999)
		if b >= '0' && b <= '9' && inDeclValue {
			if !reportedMagicZIndex && equalFoldASCII(curProp, "z-index") && ruleEnabled("css/no-magic-z-index", rulePrefix) {
				j := i
				val := 0
				for j < n && s[j] >= '0' && s[j] <= '9' {
					val = val*10 + int(s[j]-'0')
					if val > 10_000_000 {
						break
					}
					j++
				}
				for j < n && s[j] >= '0' && s[j] <= '9' {
					j++
				}
				if val > 9999 && (j == n || !isCSSIdentByte[s[j]]) {
					reportedMagicZIndex = true
					out = append(out, Finding{
						Rule:     "css/no-magic-z-index",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(i),
						Message:  fmt.Sprintf("uses extreme z-index: %d (exceeds 9999)", val),
						Hint:     "define a small semantic z-index scale in :root (e.g. 10, 20, 30, 40) or use top-layer <dialog>/popover",
					})
				}
				i = j
				continue
			}
			if b == '1' && !reported100vh && ruleEnabled("css/no-100vh", rulePrefix) {
				prevOK := i == 0 || !isCSSIdentByte[s[i-1]] && s[i-1] != '.'
				if prevOK && hasPrefixFoldASCII(s[i:], "100vh") {
					after := i + 5
					if after == n || !isCSSIdentByte[s[after]] {
						reported100vh = true
						out = append(out, Finding{
							Rule:     "css/no-100vh",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(i),
							Message:  "uses 100vh",
							Hint:     "replace 100vh with 100dvh (dynamic viewport) or 100svh (small viewport) so mobile address bars do not clip content",
						})
					}
				}
			}
			i++
			continue
		}

		// Identifiers (property names, function names like url()/expression(), values like all/left/right/prefers-reduced-motion)
		if isCSSIdentByte[b] {
			start := i
			for i < n && isCSSIdentByte[s[i]] {
				i++
			}
			ident := s[start:i]

			// Detect prefers-reduced-motion anywhere outside comments.
			if !hasReducedMotion && equalFoldASCII(ident, "prefers-reduced-motion") {
				hasReducedMotion = true
			}

			// Detect url(...) function.
			if equalFoldASCII(ident, "url") && i < n && s[i] == '(' {
				i++ // consume '('
				argStart := i
				var quote byte
				for i < n {
					ch := s[i]
					if quote != 0 {
						if ch == '\\' && i+1 < n {
							i += 2
							continue
						}
						if ch == quote {
							quote = 0
						}
						i++
						continue
					}
					if ch == '"' || ch == '\'' {
						quote = ch
						i++
						continue
					}
					if ch == ')' {
						break
					}
					i++
				}
				trimmed := trimSpaceASCII(s[argStart:i])
				if len(trimmed) >= 2 && (trimmed[0] == '"' || trimmed[0] == '\'') && trimmed[len(trimmed)-1] == trimmed[0] {
					trimmed = trimmed[1 : len(trimmed)-1]
				}
				if !reportedExternalCDN && ruleEnabled("css/no-external-cdn", rulePrefix) {
					cdnURL := trimmed
					if strings.HasPrefix(cdnURL, "//") {
						cdnURL = "https:" + cdnURL
					}
					if matched, off := findBannedCDNURL(cdnURL); matched != "" {
						reportedExternalCDN = true
						out = append(out, Finding{
							Rule:     "css/no-external-cdn",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(argStart + off),
							Message:  fmt.Sprintf("references third-party CDN %q", matched),
							Hint:     "self-host .woff2 fonts and assets under public/ so CSP stays strict and visitor IPs are not leaked",
						})
					}
				}
				if len(trimmed) > 1 && trimmed[0] == '/' && trimmed[1] != '/' && len(pubFiles) > 0 && ruleEnabled("css/local-asset-exists", rulePrefix) {
					clean := trimmed
					if q := strings.IndexAny(clean, "?#"); q >= 0 {
						clean = clean[:q]
					}
					if isCheckedCSSAssetExt(clean) && !pubFiles[clean] {
						if seenMissing == nil {
							seenMissing = map[string]bool{}
						}
						if !seenMissing[clean] {
							seenMissing[clean] = true
							out = append(out, Finding{
								Rule:     "css/local-asset-exists",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(argStart),
								Message:  fmt.Sprintf("url(%q) points to a missing file under %s/", clean, pubRoot),
								Hint:     fmt.Sprintf("add the missing file at %s%s or remove the stale url() reference", pubRoot, clean),
							})
						}
					}
				}
				if i < n && s[i] == ')' {
					i++
				}
				atStmtStart = false
				continue
			}

			// Detect var(--name) without fallback referencing an undefined custom property.
			if inDeclValue && equalFoldASCII(ident, "var") && i < n && s[i] == '(' && ruleEnabled("css/no-undefined-var", rulePrefix) {
				vStart := i + 1
				j := vStart
				for j < n && isSpaceByte[s[j]] {
					j++
				}
				if j+2 < n && s[j] == '-' && s[j+1] == '-' && isCSSIdentByte[s[j+2]] {
					nameStart := j
					for j < n && isCSSIdentByte[s[j]] {
						j++
					}
					varName := s[nameStart:j]
					for j < n && isSpaceByte[s[j]] {
						j++
					}
					// Only flag when there is no fallback value (next non-space byte is ')').
					if j < n && s[j] == ')' && !isExternalCSSVarPrefix(varName) && !isCSSVarDefinedInRepo(repo, varName) {
						if seenUndefinedVar == nil {
							seenUndefinedVar = map[string]bool{}
						}
						if !seenUndefinedVar[varName] {
							seenUndefinedVar[varName] = true
							out = append(out, Finding{
								Rule:     "css/no-undefined-var",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(nameStart),
								Message:  fmt.Sprintf("var(%s) references an undefined CSS custom property", varName),
								Hint:     fmt.Sprintf("define %s in :root (or supply an explicit fallback: var(%s, <value>))", varName, varName),
							})
						}
					}
				}
			}

			// Detect expression(...) in value
			if inDeclValue && !reportedCSSExpression && equalFoldASCII(ident, "expression") && ruleEnabled("css/no-css-expression", rulePrefix) {
				j := i
				for j < n && isSpaceByte[s[j]] {
					j++
				}
				if j < n && s[j] == '(' {
					reportedCSSExpression = true
					out = append(out, Finding{
						Rule:     "css/no-css-expression",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  "uses obsolete/unsafe CSS directive \"expression(\"",
						Hint:     "remove legacy expression()/behavior:/-moz-binding: directives and use standard CSS",
					})
				}
			}

			// Detect property declaration: <ident> <spaces> :
			if atStmtStart && braceDepth > 0 {
				j := i
				for j < n && isSpaceByte[s[j]] {
					j++
				}
				if j < n && s[j] == ':' && (j+1 >= n || s[j+1] != ':') {
					curProp = ident
					inDeclValue = true
					atStmtStart = false
					i = j + 1

					if inFontFace && equalFoldASCII(ident, "font-display") {
						fontFaceHasDisplay = true
					}
					if !reportedVendorPrefix && isLegacyVendorPrefixProp(ident) && ruleEnabled("css/no-legacy-vendor-prefixes", rulePrefix) {
						reportedVendorPrefix = true
						out = append(out, Finding{
							Rule:     "css/no-legacy-vendor-prefixes",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  fmt.Sprintf("uses obsolete vendor prefix %q", ident+":"),
							Hint:     "replace with the standard unprefixed CSS property (all modern browsers support it natively)",
						})
					}
					if !reportedDeprecatedProp && ruleEnabled("css/no-deprecated-properties", rulePrefix) {
						if repl, ok := deprecatedCSSPropertyReplacement(ident); ok {
							reportedDeprecatedProp = true
							out = append(out, Finding{
								Rule:     "css/no-deprecated-properties",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  fmt.Sprintf("uses deprecated CSS property %q", strings.ToLower(ident)),
								Hint:     fmt.Sprintf("replace %q with standard %q", strings.ToLower(ident), repl),
							})
						}
					}
					if !reportedCSSExpression && (equalFoldASCII(ident, "behavior") || equalFoldASCII(ident, "-moz-binding")) && ruleEnabled("css/no-css-expression", rulePrefix) {
						reportedCSSExpression = true
						out = append(out, Finding{
							Rule:     "css/no-css-expression",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  fmt.Sprintf("uses obsolete/unsafe CSS directive %q", ident+":"),
							Hint:     "remove legacy expression()/behavior:/-moz-binding: directives and use standard CSS",
						})
					}
					continue
				}
			}

			// Declaration value keyword checks (transition: all, float: left|right)
			if inDeclValue {
				if !reportedTransitionAll && equalFoldASCII(ident, "all") &&
					(equalFoldASCII(curProp, "transition") || equalFoldASCII(curProp, "transition-property")) &&
					ruleEnabled("css/no-transition-all", rulePrefix) {
					reportedTransitionAll = true
					out = append(out, Finding{
						Rule:     "css/no-transition-all",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  "uses transition: all",
						Hint:     "animate explicit properties (e.g. transition: transform 150ms ease, opacity 150ms ease) to avoid layout thrashing",
					})
				}
				if !reportedFloatLayout && equalFoldASCII(curProp, "float") &&
					(equalFoldASCII(ident, "left") || equalFoldASCII(ident, "right")) &&
					ruleEnabled("css/no-float-layout", rulePrefix) {
					reportedFloatLayout = true
					out = append(out, Finding{
						Rule:     "css/no-float-layout",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  "uses float: left/right",
						Hint:     "replace float-based layout with display: flex or display: grid",
					})
				}
			}

			// Check for unquoted http(s)://... outside url()
			if i+2 < n && s[i] == ':' && s[i+1] == '/' && s[i+2] == '/' {
				endURL := i + 3
				for endURL < n && !isSpaceByte[s[endURL]] && s[endURL] != ')' && s[endURL] != ';' && s[endURL] != '"' && s[endURL] != '\'' {
					endURL++
				}
				if !reportedExternalCDN && ruleEnabled("css/no-external-cdn", rulePrefix) {
					if matched, off := findBannedCDNURL(s[start:endURL]); matched != "" {
						reportedExternalCDN = true
						out = append(out, Finding{
							Rule:     "css/no-external-cdn",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start + off),
							Message:  fmt.Sprintf("references third-party CDN %q", matched),
							Hint:     "self-host .woff2 fonts and assets under public/ so CSP stays strict and visitor IPs are not leaked",
						})
					}
				}
				i = endURL
			}
			atStmtStart = false
			continue
		}

		atStmtStart = false
		i++
	}

	if braceDepth > 0 && !reportedUnbalancedBrace && ruleEnabled("css/no-unbalanced-braces", rulePrefix) {
		out = append(out, Finding{
			Rule:     "css/no-unbalanced-braces",
			Severity: SeverityError,
			Repo:     repo.Name,
			File:     f.RelPath,
			Line:     lineAt(n - 1),
			Message:  fmt.Sprintf("unclosed CSS block (%d unclosed '{' at end of file)", braceDepth),
			Hint:     "add the missing closing '}' brace(s) in this stylesheet",
		})
	}

	if hasKeyframes && !hasReducedMotion && ruleEnabled("css/prefers-reduced-motion", rulePrefix) {
		out = append(out, Finding{
			Rule:     "css/prefers-reduced-motion",
			Severity: SeverityError,
			Repo:     repo.Name,
			File:     f.RelPath,
			Line:     keyframesFirstLine,
			Message:  "defines @keyframes without a prefers-reduced-motion media query",
			Hint:     "add @media (prefers-reduced-motion: reduce) { ... } to disable or tone down animations for motion-sensitive users",
		})
	}

	return out
}
