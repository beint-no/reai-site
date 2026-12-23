package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var esmRelativeImportRe = regexp.MustCompile(`(?m)^[ \t]*(?:import|export)\b[^;\n{]*(?:\{[^};]*\}[ \t]*)?\bfrom[ \t]*["'](\.\.?/[^"'?#\n]+)["']|^[ \t]*import[ \t]*["'](\.\.?/[^"'?#\n]+)["']`)

func checkJSLocalImports(repo *RepoContext, f SourceFile, dirCache map[string]map[string]bool, out []Finding) []Finding {
	if repo.AbsPath == "" {
		return out
	}
	if !strings.Contains(f.Content, "./") && !strings.Contains(f.Content, "../") {
		return out
	}
	fileDir := filepath.Dir(filepath.Join(repo.AbsPath, filepath.FromSlash(f.RelPath)))
	exactExists := func(absTarget string) bool {
		dir := filepath.Dir(absTarget)
		base := filepath.Base(absTarget)
		entries, ok := dirCache[dir]
		if !ok {
			entries = map[string]bool{}
			if list, err := os.ReadDir(dir); err == nil {
				for _, e := range list {
					entries[e.Name()] = true
				}
			}
			dirCache[dir] = entries
		}
		return entries[base]
	}
	seen := map[string]bool{}
	for _, m := range esmRelativeImportRe.FindAllStringSubmatchIndex(f.Content, -1) {
		var spec string
		var pos int
		if m[2] >= 0 {
			spec = f.Content[m[2]:m[3]]
			pos = m[2]
		} else if m[4] >= 0 {
			spec = f.Content[m[4]:m[5]]
			pos = m[4]
		}
		if spec == "" || seen[spec] {
			continue
		}
		seen[spec] = true
		// Skip gitignored build-output imports (e.g. ./dist/...) and unbuilt starter template assets inside reai-site.
		if strings.HasPrefix(spec, "./dist/") || strings.HasPrefix(spec, "../dist/") || strings.Contains(spec, "/dist/") {
			continue
		}
		if !repo.IsCustomer && strings.HasPrefix(f.RelPath, "templates/storefront/public/") && strings.HasPrefix(spec, "./assets/") {
			continue
		}
		target := filepath.Clean(filepath.Join(fileDir, filepath.FromSlash(spec)))
		if exactExists(target) {
			continue
		}
		// Allow extensionless imports (including dotted names like ./site.config) only if .js/.mjs/.ts exists.
		if exactExists(target+".js") || exactExists(target+".mjs") || exactExists(target+".ts") {
			continue
		}
		out = append(out, Finding{
			Rule:     "js/local-import-exists",
			Severity: SeverityError,
			Repo:     repo.Name,
			File:     f.RelPath,
			Line:     lineNumberAt(f.Content, pos),
			Message:  fmt.Sprintf("relative import %q does not match an existing file on disk", spec),
			Hint:     "fix the relative import path or filename casing so Wrangler and browser ESM resolution succeed",
		})
	}
	return out
}

// runJSBatch evaluates all enabled js/* rules in a single zero-allocation byte-level lexical pass
// over frontend JS and Worker source files, skipping comments and string literals properly.
func runJSBatch(repo *RepoContext, rulePrefix string) []Finding {
	if len(repo.FrontendJS) == 0 && len(repo.WorkerSources) == 0 {
		return nil
	}
	checkImports := repo.AbsPath != "" && ruleEnabled("js/local-import-exists", rulePrefix)
	var dirCache map[string]map[string]bool
	var out []Finding
	for _, f := range repo.FrontendJS {
		out = scanJSFile(repo, f, rulePrefix, out)
		if checkImports && (strings.Contains(f.Content, "./") || strings.Contains(f.Content, "../")) {
			if dirCache == nil {
				dirCache = map[string]map[string]bool{}
			}
			out = checkJSLocalImports(repo, f, dirCache, out)
		}
	}
	for _, f := range repo.WorkerSources {
		out = scanJSFile(repo, f, rulePrefix, out)
		if checkImports && (strings.Contains(f.Content, "./") || strings.Contains(f.Content, "../")) {
			if dirCache == nil {
				dirCache = map[string]map[string]bool{}
			}
			out = checkJSLocalImports(repo, f, dirCache, out)
		}
	}
	return out
}

func skipSpaceASCII(s string, i int) int {
	for i < len(s) && isSpaceByte[s[i]] {
		i++
	}
	return i
}

func scanJSFile(repo *RepoContext, f SourceFile, rulePrefix string, out []Finding) []Finding {
	s := f.Content
	n := len(s)
	isToolScript := strings.Contains(f.RelPath, "/github/") || strings.Contains(f.RelPath, "/tools/")

	var (
		reportedUnsafeSink     bool
		reportedImpliedEval    bool
		reportedVar            bool
		reportedConsoleLog     bool
		reportedBlockingDialog bool
		reportedDebugger       bool
		reportedProtoOrWith    bool
		reportedLegacyXHR      bool
		reportedDocumentDomain bool
		reportedTsIgnore       bool
		reportedInnerHTML      bool
		reportedLegacyDOMAPI   bool
		reportedUnloadEvent    bool
		reportedJSONDeepClone  bool
		reportedHasOwnPropCall bool

		atLineStart = true
		prevNonWS   byte
		prevWasKw   bool
		// Stack of brace depths for nested `${ ... }` expressions inside template literals.
		tplBraceStack [16]int
		tplDepth      int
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

	checkCommentTsIgnore := func(comment string, baseOffset int) {
		if reportedTsIgnore || !ruleEnabled("js/no-ts-ignore", rulePrefix) {
			return
		}
		idx := strings.Index(comment, "@ts-")
		if idx < 0 {
			return
		}
		rest := comment[idx:]
		var matched string
		if strings.HasPrefix(rest, "@ts-ignore") && (len(rest) == 10 || !isIdentByte[rest[10]]) {
			matched = "@ts-ignore"
		} else if strings.HasPrefix(rest, "@ts-nocheck") && (len(rest) == 11 || !isIdentByte[rest[11]]) {
			matched = "@ts-nocheck"
		}
		if matched != "" {
			reportedTsIgnore = true
			out = append(out, Finding{
				Rule:     "js/no-ts-ignore",
				Severity: SeverityError,
				Repo:     repo.Name,
				File:     f.RelPath,
				Line:     lineAt(baseOffset + idx),
				Message:  fmt.Sprintf("uses %s suppression", matched),
				Hint:     "add accurate JSDoc @param / @returns / @type annotations instead of suppressing type checks",
			})
		}
	}

	checkStringJavascriptURI := func(str string, baseOffset int) {
		if reportedUnsafeSink || !ruleEnabled("js/no-unsafe-sinks", rulePrefix) {
			return
		}
		idx := indexFoldASCII(str, "javascript")
		if idx < 0 {
			return
		}
		j := skipSpaceASCII(str, idx+len("javascript"))
		if j < len(str) && str[j] == ':' {
			// Prose such as "Learn JavaScript: basics" is not a URL.
			before := trimSpaceASCII(str[:idx])
			if before != "" && !strings.ContainsRune("\"'`=(", rune(before[len(before)-1])) {
				return
			}
			// A bare "javascript:" literal is a scheme check, unless code is appended to it.
			if after := baseOffset + len(str); before == "" && j+1 == len(str) && after < n && s[after] != '$' {
				if k := skipSpaceASCII(s, after+1); k == n || s[k] != '+' {
					return
				}
			}
			reportedUnsafeSink = true
			out = append(out, Finding{
				Rule:     "js/no-unsafe-sinks",
				Severity: SeverityError,
				Repo:     repo.Name,
				File:     f.RelPath,
				Line:     lineAt(baseOffset + idx),
				Message:  fmt.Sprintf("uses unsafe sink %q", str[idx:j+1]),
				Hint:     "replace dynamic code execution with safe DOM APIs (textContent, createElement, JSON.parse)",
			})
		}
	}

	// scanTemplateTail advances through template literal characters starting at index i
	// until either closing '`' or an interpolation `${`.
	scanTemplate := func(start int) int {
		segStart := start
		i := start
		for i < n {
			ch := s[i]
			if ch == '\\' && i+1 < n {
				i += 2
				continue
			}
			if ch == '`' {
				checkStringJavascriptURI(s[segStart:i], segStart)
				return i + 1
			}
			if ch == '$' && i+1 < n && s[i+1] == '{' {
				checkStringJavascriptURI(s[segStart:i], segStart)
				if tplDepth < len(tplBraceStack) {
					tplBraceStack[tplDepth] = 1
					tplDepth++
				}
				return i + 2
			}
			i++
		}
		checkStringJavascriptURI(s[segStart:n], segStart)
		return n
	}

	for i := 0; i < n; {
		b := s[i]

		if b == '\n' {
			atLineStart = true
			i++
			continue
		}
		if b == ' ' || b == '\t' || b == '\r' || b == '\f' {
			i++
			continue
		}

		// Line comment // ...
		if b == '/' && i+1 < n && s[i+1] == '/' {
			start := i + 2
			nl := strings.IndexByte(s[start:], '\n')
			var end int
			if nl < 0 {
				end = n
			} else {
				end = start + nl
			}
			checkCommentTsIgnore(s[start:end], start)
			i = end
			continue
		}

		// Block comment /* ... */
		if b == '/' && i+1 < n && s[i+1] == '*' {
			start := i + 2
			closeRel := strings.Index(s[start:], "*/")
			var end int
			if closeRel < 0 {
				end = n
				i = n
			} else {
				end = start + closeRel
				i = end + 2
			}
			checkCommentTsIgnore(s[start:end], start)
			continue
		}

		// Regex literal /pattern/flags when `/` cannot be a division operator.
		if b == '/' && (prevWasKw || canPrecedeRegex(prevNonWS)) {
			i++
			inClass := false
			for i < n {
				ch := s[i]
				if ch == '\\' && i+1 < n {
					i += 2
					continue
				}
				if ch == '\n' {
					break
				}
				if ch == '[' {
					inClass = true
				} else if ch == ']' {
					inClass = false
				} else if ch == '/' && !inClass {
					i++
					for i < n && isIdentByte[s[i]] {
						i++
					}
					break
				}
				i++
			}
			atLineStart = false
			prevNonWS = '/'
			prevWasKw = false
			continue
		}

		// String literals "..." or '...'
		if b == '"' || b == '\'' {
			q := b
			start := i + 1
			i++
			for i < n {
				ch := s[i]
				if ch == '\\' && i+1 < n {
					i += 2
					continue
				}
				if ch == q || ch == '\n' {
					break
				}
				i++
			}
			checkStringJavascriptURI(s[start:i], start)
			if i < n && s[i] == q {
				i++
			}
			atLineStart = false
			prevNonWS = q
			prevWasKw = false
			continue
		}

		// Template literal `...`
		if b == '`' {
			i = scanTemplate(i + 1)
			atLineStart = false
			prevNonWS = s[i-1] // '`' when closed, '{' at the start of an interpolation
			prevWasKw = false
			continue
		}

		// Track brace depth inside template literal `${ ... }` interpolations
		if b == '{' {
			if tplDepth > 0 {
				tplBraceStack[tplDepth-1]++
			}
			atLineStart = false
			prevNonWS = '{'
			i++
			continue
		}
		if b == '}' {
			if tplDepth > 0 {
				tplBraceStack[tplDepth-1]--
				if tplBraceStack[tplDepth-1] == 0 {
					tplDepth--
					i = scanTemplate(i + 1)
					atLineStart = false
					prevNonWS = s[i-1]
					prevWasKw = false
					continue
				}
			}
			atLineStart = false
			prevNonWS = '}'
			i++
			continue
		}

		// Identifier / keyword dispatch (single switch on first byte)
		if isIdentStartByte[b] {
			start := i
			for i < n && isIdentByte[s[i]] {
				i++
			}
			ident := s[start:i]
			dotBefore := prevNonWS == '.'

			switch b {
			case 'v':
				if atLineStart && !dotBefore && ident == "var" && !reportedVar && ruleEnabled("js/no-var", rulePrefix) {
					if i < n && (s[i] == ' ' || s[i] == '\t') {
						j := skipSpaceASCII(s, i)
						if j < n && isIdentStartByte[s[j]] {
							reportedVar = true
							out = append(out, Finding{
								Rule:     "js/no-var",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  "uses legacy var declaration",
								Hint:     "replace var with const (or let when reassigned) for block-scoped bindings",
							})
						}
					}
				}
			case 'e':
				if !dotBefore && ident == "eval" && !reportedUnsafeSink && ruleEnabled("js/no-unsafe-sinks", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == '(' && !isMethodDefAfterParen(s, j) {
						reportedUnsafeSink = true
						out = append(out, Finding{
							Rule:     "js/no-unsafe-sinks",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "uses unsafe sink \"eval(\"",
							Hint:     "replace dynamic code execution with safe DOM APIs (textContent, createElement, JSON.parse)",
						})
					}
				}
			case 'd':
				if !dotBefore && ident == "debugger" && !reportedDebugger && ruleEnabled("js/no-debugger", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == ';' {
						reportedDebugger = true
						out = append(out, Finding{
							Rule:     "js/no-debugger",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "contains leftover debugger; statement",
							Hint:     "remove debugger; before committing or deploying",
						})
					}
				} else if !dotBefore && ident == "document" {
					if !reportedUnsafeSink && ruleEnabled("js/no-unsafe-sinks", rulePrefix) &&
						i+6 < n && s[i] == '.' && strings.HasPrefix(s[i+1:], "write") && (i+6 == n || !isIdentByte[s[i+6]]) {
						j := skipSpaceASCII(s, i+6)
						if j < n && s[j] == '(' {
							reportedUnsafeSink = true
							out = append(out, Finding{
								Rule:     "js/no-unsafe-sinks",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  "uses unsafe sink \"document.write(\"",
								Hint:     "replace dynamic code execution with safe DOM APIs (textContent, createElement, JSON.parse)",
							})
						}
					} else if !reportedDocumentDomain && ruleEnabled("js/no-document-domain", rulePrefix) &&
						i+7 <= n && s[i] == '.' && strings.HasPrefix(s[i+1:], "domain") && (i+7 == n || !isIdentByte[s[i+7]]) {
						reportedDocumentDomain = true
						out = append(out, Finding{
							Rule:     "js/no-document-domain",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "references deprecated document.domain",
							Hint:     "use postMessage() or same-origin endpoints instead of document.domain",
						})
					} else if !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) &&
						i+12 <= n && s[i] == '.' && strings.HasPrefix(s[i+1:], "execCommand") && (i+12 == n || !isIdentByte[s[i+12]]) {
						j := skipSpaceASCII(s, i+12)
						if j < n && s[j] == '(' {
							reportedLegacyDOMAPI = true
							out = append(out, Finding{
								Rule:     "js/no-legacy-dom-apis",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  "calls deprecated document.execCommand()",
								Hint:     "use navigator.clipboard.writeText() or modern Selection/Input APIs instead of document.execCommand()",
							})
						}
					} else if !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) &&
						i+4 <= n && s[i] == '.' && strings.HasPrefix(s[i+1:], "all") && (i+4 == n || !isIdentByte[s[i+4]]) {
						reportedLegacyDOMAPI = true
						out = append(out, Finding{
							Rule:     "js/no-legacy-dom-apis",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "references obsolete document.all",
							Hint:     "use document.querySelector() / document.querySelectorAll() instead of document.all",
						})
					}
				}
			case 'n':
				if !dotBefore && ident == "new" {
					j := skipSpaceASCII(s, i)
					if j > i && !reportedUnsafeSink && ruleEnabled("js/no-unsafe-sinks", rulePrefix) &&
						strings.HasPrefix(s[j:], "Function") && (j+8 == n || !isIdentByte[s[j+8]]) {
						k := skipSpaceASCII(s, j+8)
						if k < n && s[k] == '(' {
							reportedUnsafeSink = true
							out = append(out, Finding{
								Rule:     "js/no-unsafe-sinks",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  "uses unsafe sink \"new Function(\"",
								Hint:     "replace dynamic code execution with safe DOM APIs (textContent, createElement, JSON.parse)",
							})
						}
					} else if j > i && !reportedLegacyXHR && ruleEnabled("js/no-legacy-xhr", rulePrefix) &&
						strings.HasPrefix(s[j:], "XMLHttpRequest") && (j+14 == n || !isIdentByte[s[j+14]]) {
						k := skipSpaceASCII(s, j+14)
						if k < n && s[k] == '(' {
							reportedLegacyXHR = true
							out = append(out, Finding{
								Rule:     "js/no-legacy-xhr",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  "uses legacy XMLHttpRequest",
								Hint:     "replace XMLHttpRequest with fetch() + AbortSignal.timeout()",
							})
						}
					}
				}
			case 's':
				if dotBefore && ident == "substr" && !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == '(' && !isMethodDefAfterParen(s, j) {
						reportedLegacyDOMAPI = true
						out = append(out, Finding{
							Rule:     "js/no-legacy-dom-apis",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "calls deprecated String.prototype.substr()",
							Hint:     "replace .substr(start, len) with .slice(start, start + len)",
						})
					}
				} else if !dotBefore && (ident == "setTimeout" || ident == "setInterval") && !reportedImpliedEval && ruleEnabled("js/no-implied-eval", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == '(' {
						k := skipSpaceASCII(s, j+1)
						if k < n && (s[k] == '"' || s[k] == '\'' || s[k] == '`') {
							reportedImpliedEval = true
							out = append(out, Finding{
								Rule:     "js/no-implied-eval",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  fmt.Sprintf("passes string code to %q (implied eval)", s[start:k+1]),
								Hint:     "pass a function reference () => { ... } instead of a code string",
							})
						}
					}
				}
			case 'c':
				if !isToolScript && !dotBefore && ident == "console" && !reportedConsoleLog && ruleEnabled("js/no-console-log", rulePrefix) {
					if i+4 <= n && s[i] == '.' && strings.HasPrefix(s[i+1:], "log") && (i+4 == n || !isIdentByte[s[i+4]]) {
						j := skipSpaceASCII(s, i+4)
						if j < n && s[j] == '(' {
							reportedConsoleLog = true
							out = append(out, Finding{
								Rule:     "js/no-console-log",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  "contains debug console.log()",
								Hint:     "remove debug logging or use console.error() / console.warn() for actionable runtime failures",
							})
						}
					}
				} else if dotBefore && ident == "charCode" && !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) {
					reportedLegacyDOMAPI = true
					out = append(out, Finding{
						Rule:     "js/no-legacy-dom-apis",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  "uses deprecated KeyboardEvent.charCode",
						Hint:     "use event.key instead of deprecated .charCode",
					})
				} else if !isToolScript && !dotBefore && ident == "confirm" && !reportedBlockingDialog && ruleEnabled("js/no-alert-confirm-prompt", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == '(' && !isMethodDefAfterParen(s, j) && !bindsOwnDialogName(s, ident) {
						reportedBlockingDialog = true
						out = append(out, Finding{
							Rule:     "js/no-alert-confirm-prompt",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "calls blocking browser dialog \"confirm(\"",
							Hint:     "use an accessible <dialog> element or inline status feedback instead of alert()/confirm()/prompt()",
						})
					}
				}
			case 'a', 'p':
				if !dotBefore && ident == "arguments" && !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) &&
					i+7 <= n && s[i] == '.' && (strings.HasPrefix(s[i+1:], "callee") || strings.HasPrefix(s[i+1:], "caller")) && (i+7 == n || !isIdentByte[s[i+7]]) {
					reportedLegacyDOMAPI = true
					out = append(out, Finding{
						Rule:     "js/no-legacy-dom-apis",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  fmt.Sprintf("uses deprecated arguments.%s", s[i+1:i+7]),
						Hint:     "use a named function expression or rest parameters (...args) instead of arguments.callee/caller",
					})
				} else if ident == "addEventListener" && !reportedUnloadEvent && ruleEnabled("js/no-unload-events", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == '(' {
						k := skipSpaceASCII(s, j+1)
						if k < n && (s[k] == '"' || s[k] == '\'' || s[k] == '`') {
							q := s[k]
							rest := s[k+1:]
							if (strings.HasPrefix(rest, "unload") && len(rest) > 6 && rest[6] == q) ||
								(strings.HasPrefix(rest, "beforeunload") && len(rest) > 12 && rest[12] == q) {
								reportedUnloadEvent = true
								out = append(out, Finding{
									Rule:     "js/no-unload-events",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineAt(start),
									Message:  "registers unload/beforeunload event listener (breaks bfcache)",
									Hint:     "use 'pagehide' or 'visibilitychange' with navigator.sendBeacon() instead of unload/beforeunload",
								})
							}
						}
					}
				} else if !isToolScript && !dotBefore && (ident == "alert" || ident == "prompt") && !reportedBlockingDialog && ruleEnabled("js/no-alert-confirm-prompt", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == '(' && !isMethodDefAfterParen(s, j) && !bindsOwnDialogName(s, ident) {
						reportedBlockingDialog = true
						out = append(out, Finding{
							Rule:     "js/no-alert-confirm-prompt",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  fmt.Sprintf("calls blocking browser dialog %q", ident+"("),
							Hint:     "use an accessible <dialog> element or inline status feedback instead of alert()/confirm()/prompt()",
						})
					}
				}
			case 'w':
				if !dotBefore && ident == "with" && !reportedProtoOrWith && ruleEnabled("js/no-proto-or-with", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == '(' {
						reportedProtoOrWith = true
						out = append(out, Finding{
							Rule:     "js/no-proto-or-with",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "uses deprecated/unsafe \"with(\"",
							Hint:     "use Object.getPrototypeOf() / Object.create(null) instead of __proto__, and explicit bindings instead of with()",
						})
					}
				} else if dotBefore && ident == "which" && !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) {
					reportedLegacyDOMAPI = true
					out = append(out, Finding{
						Rule:     "js/no-legacy-dom-apis",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  "uses deprecated KeyboardEvent/MouseEvent .which property",
						Hint:     "use event.key (e.g. event.key === 'Enter') or event.button instead of .which",
					})
				} else if !isToolScript && !dotBefore && ident == "window" {
					if i < n && s[i] == '.' {
						mStart := i + 1
						mEnd := mStart
						for mEnd < n && isIdentByte[s[mEnd]] {
							mEnd++
						}
						method := s[mStart:mEnd]
						if !reportedBlockingDialog && ruleEnabled("js/no-alert-confirm-prompt", rulePrefix) && (method == "alert" || method == "confirm" || method == "prompt") {
							j := skipSpaceASCII(s, mEnd)
							if j < n && s[j] == '(' {
								reportedBlockingDialog = true
								out = append(out, Finding{
									Rule:     "js/no-alert-confirm-prompt",
									Severity: SeverityError,
									Repo:     repo.Name,
									File:     f.RelPath,
									Line:     lineAt(start),
									Message:  fmt.Sprintf("calls blocking browser dialog %q", "window."+method+"("),
									Hint:     "use an accessible <dialog> element or inline status feedback instead of alert()/confirm()/prompt()",
								})
							}
						} else if !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) && method == "event" {
							reportedLegacyDOMAPI = true
							out = append(out, Finding{
								Rule:     "js/no-legacy-dom-apis",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  "references deprecated global window.event",
								Hint:     "accept the event object as an explicit callback parameter: (event) => { ... }",
							})
						}
					}
				}
			case 'k':
				if dotBefore && ident == "keyCode" && !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) {
					reportedLegacyDOMAPI = true
					out = append(out, Finding{
						Rule:     "js/no-legacy-dom-apis",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  "uses deprecated KeyboardEvent.keyCode",
						Hint:     "use event.key (e.g. event.key === 'Escape' or event.key === 'Enter') instead of .keyCode",
					})
				}
			case 'u':
				if !dotBefore && ident == "unescape" && !reportedLegacyDOMAPI && ruleEnabled("js/no-legacy-dom-apis", rulePrefix) {
					j := skipSpaceASCII(s, i)
					if j < n && s[j] == '(' && !isMethodDefAfterParen(s, j) {
						reportedLegacyDOMAPI = true
						out = append(out, Finding{
							Rule:     "js/no-legacy-dom-apis",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "calls deprecated global unescape()",
							Hint:     "use decodeURIComponent() instead of deprecated unescape()",
						})
					}
				}
			case 'i', 'o':
				if !isToolScript && dotBefore && !reportedInnerHTML &&
					(ident == "innerHTML" || ident == "outerHTML" || ident == "insertAdjacentHTML") &&
					ruleEnabled("js/no-innerhtml", rulePrefix) {
					reportedInnerHTML = true
					out = append(out, Finding{
						Rule:     "js/no-innerhtml",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  fmt.Sprintf("uses legacy DOM HTML sink .%s", ident),
						Hint:     "build DOM nodes safely with <template>.content.cloneNode(true), document.createElement() / el() + mount() from @reai/site-sdk, textContent, and replaceChildren() (or DOMParser for trusted same-origin HTML fragments)",
					})
				} else if !isToolScript && !reportedUnloadEvent &&
					(ident == "onunload" || ident == "onbeforeunload") &&
					ruleEnabled("js/no-unload-events", rulePrefix) {
					reportedUnloadEvent = true
					out = append(out, Finding{
						Rule:     "js/no-unload-events",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  fmt.Sprintf("uses legacy %s handler (breaks bfcache)", ident),
						Hint:     "use window.addEventListener('pagehide', ...) or 'visibilitychange' with navigator.sendBeacon() instead",
					})
				}
			case 'J':
				if !dotBefore && ident == "JSON" && !reportedJSONDeepClone && ruleEnabled("js/no-json-deep-clone", rulePrefix) {
					rest := s[i:]
					if strings.HasPrefix(rest, ".parse(") {
						j := skipSpaceASCII(s, i+len(".parse("))
						if strings.HasPrefix(s[j:], "JSON.stringify(") {
							reportedJSONDeepClone = true
							out = append(out, Finding{
								Rule:     "js/no-json-deep-clone",
								Severity: SeverityError,
								Repo:     repo.Name,
								File:     f.RelPath,
								Line:     lineAt(start),
								Message:  "uses legacy JSON.parse(JSON.stringify(...)) deep clone",
								Hint:     "replace JSON.parse(JSON.stringify(x)) with native structuredClone(x) (Baseline Widely Available, faster, preserves Dates/Maps/Sets)",
							})
						}
					}
				}
			case 'O':
				if !dotBefore && ident == "Object" && !reportedHasOwnPropCall && ruleEnabled("js/no-hasownproperty-call", rulePrefix) {
					if strings.HasPrefix(s[i:], ".prototype.hasOwnProperty.call(") {
						reportedHasOwnPropCall = true
						out = append(out, Finding{
							Rule:     "js/no-hasownproperty-call",
							Severity: SeverityError,
							Repo:     repo.Name,
							File:     f.RelPath,
							Line:     lineAt(start),
							Message:  "uses verbose Object.prototype.hasOwnProperty.call(...)",
							Hint:     "replace Object.prototype.hasOwnProperty.call(obj, key) with native Object.hasOwn(obj, key) (Baseline Widely Available)",
						})
					}
				}
			case '_':
				if dotBefore && ident == "__proto__" && !reportedProtoOrWith && ruleEnabled("js/no-proto-or-with", rulePrefix) {
					reportedProtoOrWith = true
					out = append(out, Finding{
						Rule:     "js/no-proto-or-with",
						Severity: SeverityError,
						Repo:     repo.Name,
						File:     f.RelPath,
						Line:     lineAt(start),
						Message:  "uses deprecated/unsafe \".__proto__\"",
						Hint:     "use Object.getPrototypeOf() / Object.create(null) instead of __proto__, and explicit bindings instead of with()",
					})
				}
			}

			atLineStart = false
			prevNonWS = 'a'
			prevWasKw = !dotBefore && isRegexPrefixKeyword(ident)
			continue
		}

		atLineStart = false
		prevNonWS = b
		prevWasKw = false
		i++
		switch b {
		case '+', '-':
			if i > 1 && s[i-2] == b {
				prevNonWS = ')' // after i++ or i--, '/' divides
			}
		case '#':
			// Private class member (#confirm): never a global or a DOM API
			for i < n && isIdentByte[s[i]] {
				i++
				prevNonWS = 'a'
			}
		}
	}

	return out
}

func canPrecedeRegex(b byte) bool {
	switch b {
	case 0, '=', '(', ',', '[', '!', '&', '|', '?', ':', ';', '{', '}', '~', '^', '+', '-', '*', '%', '<', '>':
		return true
	}
	return false
}

func isRegexPrefixKeyword(ident string) bool {
	switch ident {
	case "return", "case", "in", "of", "throw", "typeof", "void", "delete", "yield", "await", "else", "do":
		return true
	}
	return false
}

// isMethodDefAfterParen reports whether a '(' begins a method/function parameter list
// followed immediately by '{' (e.g. `{ alert() {} }` or `class X { eval() {} }`).
func isMethodDefAfterParen(s string, openParen int) bool {
	depth := 0
	for i := openParen; i < len(s); i++ {
		switch s[i] {
		case '"', '\'', '`':
			q := s[i]
			for i++; i < len(s) && s[i] != q; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				j := skipSpaceASCII(s, i+1)
				return j < len(s) && s[j] == '{'
			}
		}
	}
	return false
}

var ownDialogBindingRe = map[string]*regexp.Regexp{
	"alert":   ownBindingRe("alert"),
	"confirm": ownBindingRe("confirm"),
	"prompt":  ownBindingRe("prompt"),
}

func ownBindingRe(name string) *regexp.Regexp {
	return regexp.MustCompile(`\b(?:function|const|let)\s+` + name + `\b|\b(?:import|const|let)\s*\{[^{}]*\b` + name + `\s*[,}]`)
}

// bindsOwnDialogName reports whether the file declares or imports its own alert/confirm/prompt,
// so calling it does not open the blocking browser dialog.
func bindsOwnDialogName(s, name string) bool {
	return ownDialogBindingRe[name].MatchString(s)
}
