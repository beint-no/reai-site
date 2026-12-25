package lint

import "strings"

// lineNumberAt converts a byte offset in content to a 1-based line number.
func lineNumberAt(content string, offset int) int {
	if offset < 0 {
		return 0
	}
	if offset > len(content) {
		offset = len(content)
	}
	return strings.Count(content[:offset], "\n") + 1
}

// frontendRules returns metadata for all CSS, HTML, and JS rules.
// Actual evaluation runs in single-pass zero-allocation batch scanners (css_scanner.go,
// html_scanner.go, js_scanner.go) orchestrated by Run() in registry.go.
func frontendRules() []Rule {
	return []Rule{
		// CSS rules (evaluated by runCSSBatch)
		{
			ID:          "css/no-legacy-vendor-prefixes",
			Severity:    SeverityError,
			Description: "Prohibit obsolete CSS vendor prefixes (-webkit-transition, -moz-border-radius, etc.); use standard properties",
		},
		{
			ID:          "css/no-import",
			Severity:    SeverityError,
			Description: "Prohibit CSS @import rules (render-blocking waterfall); use <link rel=\"stylesheet\"> or bundled CSS",
		},
		{
			ID:          "css/no-deprecated-properties",
			Severity:    SeverityError,
			Description: "Prohibit deprecated CSS properties (word-wrap, grid-gap, page-break-*) with modern equivalents",
		},
		{
			ID:          "css/no-transition-all",
			Severity:    SeverityError,
			Description: "Prohibit transition: all (hurts paint/INP); animate explicit properties such as transform or opacity",
		},
		{
			ID:          "css/no-external-cdn",
			Severity:    SeverityError,
			Description: "Prohibit third-party CDN URLs in CSS (fonts.googleapis.com, unpkg, jsdelivr); self-host fonts and assets",
		},
		{
			ID:          "css/local-asset-exists",
			Severity:    SeverityError,
			Description: "Every root-relative url(\"/...\") static asset referenced in public CSS must exist on disk",
		},
		{
			ID:          "css/prefers-reduced-motion",
			Severity:    SeverityError,
			Description: "Stylesheets defining @keyframes animations must include a @media (prefers-reduced-motion: reduce) rule",
		},
		{
			ID:          "css/font-display-swap",
			Severity:    SeverityError,
			Description: "Every @font-face rule must declare font-display (e.g. swap or optional) to prevent invisible text (FOIT)",
		},
		{
			ID:          "css/no-invalid-hex",
			Severity:    SeverityError,
			Description: "Prohibit invalid 5-digit or 7-digit CSS hex color typos that browsers silently ignore",
		},
		{
			ID:          "css/no-important-in-keyframes",
			Severity:    SeverityError,
			Description: "Prohibit !important inside @keyframes rules (invalid per CSS spec and ignored by browsers)",
		},
		{
			ID:          "css/no-css-expression",
			Severity:    SeverityError,
			Description: "Prohibit obsolete IE/Firefox CSS code execution (expression(), behavior:, -moz-binding:)",
		},
		{
			ID:          "css/no-magic-z-index",
			Severity:    SeverityError,
			Description: "Prohibit extreme z-index values (> 9999) that signal stacking-context arms races",
		},
		{
			ID:          "css/no-100vh",
			Severity:    SeverityError,
			Description: "Prohibit 100vh; use dynamic viewport units (100dvh / 100svh) so mobile browser chrome does not clip content",
		},
		{
			ID:          "css/no-float-layout",
			Severity:    SeverityError,
			Description: "Prohibit legacy float: left/right for layout; use CSS Grid or Flexbox",
		},
		{
			ID:          "css/no-unbalanced-braces",
			Severity:    SeverityError,
			Description: "Every CSS opening '{' must have a matching '}' (catches unclosed blocks and stray closing braces at build time)",
		},
		{
			ID:          "css/no-undefined-var",
			Severity:    SeverityError,
			Description: "Every CSS var(--name) without a fallback must reference a custom property defined in CSS, HTML, or JS",
		},

		// HTML rules (evaluated by runHTMLBatch)
		{
			ID:          "html/local-asset-exists",
			Severity:    SeverityError,
			Description: "Every root-relative static asset (/...css|js|svg|webp|png|woff2) referenced in public HTML must exist on disk",
		},
		{
			ID:          "html/no-inline-event-handlers",
			Severity:    SeverityError,
			Description: "Prohibit inline HTML event handlers (onclick=, onerror=, etc.) that violate strict CSP script-src 'self'",
		},
		{
			ID:          "html/no-inline-script",
			Severity:    SeverityError,
			Description: "Prohibit executable inline <script> blocks in public HTML that strict CSP script-src 'self' blocks at runtime",
		},
		{
			ID:          "html/no-external-cdn",
			Severity:    SeverityError,
			Description: "Prohibit third-party CDN scripts, stylesheets, and fonts in HTML; self-host assets for privacy, CSP, and resilience",
		},
		{
			ID:          "html/no-protocol-relative-urls",
			Severity:    SeverityError,
			Description: "Prohibit legacy protocol-relative // URLs in src/href attributes; use explicit https:// URLs",
		},
		{
			ID:          "html/no-legacy-script-type",
			Severity:    SeverityError,
			Description: "Prohibit obsolete type=\"text/javascript\" / language=\"javascript\" on <script> and type=\"text/css\" on <link>/<style>",
		},
		{
			ID:          "html/no-mixed-content",
			Severity:    SeverityError,
			Description: "Prohibit insecure http:// asset/link URLs in HTML (excluding localhost and XML namespaces)",
		},
		{
			ID:          "html/link-noopener",
			Severity:    SeverityError,
			Description: "Every <a target=\"_blank\"> link must set rel=\"noopener\" to prevent tabnabbing",
		},
		{
			ID:          "html/img-alt",
			Severity:    SeverityError,
			Description: "Every <img> element must declare an alt attribute (use alt=\"\" for decorative images)",
		},
		{
			ID:          "html/img-dimensions",
			Severity:    SeverityError,
			Description: "Every <img> element must declare explicit width and height attributes to prevent Cumulative Layout Shift (CLS)",
		},
		{
			ID:          "html/no-lazy-lcp",
			Severity:    SeverityError,
			Description: "Prohibit loading=\"lazy\" on <img> elements marked fetchpriority=\"high\" (hurts Largest Contentful Paint)",
		},
		{
			ID:          "html/no-multiple-h1",
			Severity:    SeverityError,
			Description: "Every HTML document must have at most one primary <h1> element",
		},
		{
			ID:          "html/no-placeholder-text",
			Severity:    SeverityError,
			Description: "Prohibit leftover placeholder copy (Lorem ipsum, TODO:, FIXME:, via.placeholder.com) in public HTML",
		},
		{
			ID:          "html/no-deprecated-tags",
			Severity:    SeverityError,
			Description: "Prohibit obsolete HTML tags (<center>, <font>, <marquee>, <blink>, <strike>, <frame>, etc.)",
		},
		{
			ID:          "html/lang-attr",
			Severity:    SeverityError,
			Description: "Every full HTML document must declare a language attribute on <html lang=\"...\">",
		},
		{
			ID:          "html/page-title",
			Severity:    SeverityError,
			Description: "Every full HTML document must declare a non-empty <title> element",
		},
		{
			ID:          "html/charset-utf8",
			Severity:    SeverityError,
			Description: "Every full HTML document must declare <meta charset=\"utf-8\"> to prevent character encoding corruption",
		},
		{
			ID:          "html/meta-description",
			Severity:    SeverityError,
			Description: "Every full HTML page (excluding 404 pages) must declare a non-empty <meta name=\"description\"> for SEO",
		},
		{
			ID:          "html/no-duplicate-id",
			Severity:    SeverityError,
			Description: "Prohibit duplicate id attributes within the same HTML document",
		},
		{
			ID:          "html/label-for-exists",
			Severity:    SeverityError,
			Description: "Every <label for=\"...\"> must reference an id that exists in the same HTML document",
		},
		{
			ID:          "html/no-nested-interactive",
			Severity:    SeverityError,
			Description: "Prohibit nesting interactive elements (<a> or <button> inside <a> or <button>)",
		},
		{
			ID:          "html/no-empty-href",
			Severity:    SeverityError,
			Description: "Prohibit dead <a href=\"#\"> or <a href=\"\"> links; use <button type=\"button\"> for actions",
		},
		{
			ID:          "html/anchor-target-exists",
			Severity:    SeverityError,
			Description: "Every same-page <a href=\"#id\"> anchor link must reference an id that exists in the same HTML document",
		},
		{
			ID:          "html/internal-link-exists",
			Severity:    SeverityError,
			Description: "Internal <a href> links in static HTML sites (and explicit .html links) must resolve to an existing page or redirect on disk",
		},
		{
			ID:          "html/no-autoplay-unmuted-video",
			Severity:    SeverityError,
			Description: "Every <video autoplay> element must also include the muted attribute",
		},
		{
			ID:          "html/no-sync-script-in-head",
			Severity:    SeverityError,
			Description: "Prohibit render-blocking <script src=\"...\"> in <head> without defer, async, or type=\"module\"",
		},
		{
			ID:          "html/valid-jsonld",
			Severity:    SeverityError,
			Description: "Every <script type=\"application/ld+json\"> block must contain valid JSON",
		},
		{
			ID:          "html/no-meta-refresh",
			Severity:    SeverityError,
			Description: "Prohibit <meta http-equiv=\"refresh\"> redirects (breaks accessibility and SEO; use HTTP 301/308 redirects in the Worker)",
		},
		{
			ID:          "html/no-positive-tabindex",
			Severity:    SeverityError,
			Description: "Prohibit positive tabindex (>0) values that break keyboard navigation order (WCAG 2.4.3)",
		},
		{
			ID:          "html/no-unlabeled-iframe",
			Severity:    SeverityError,
			Description: "Every <iframe> element must declare a non-empty title attribute for screen readers (WCAG 4.1.2)",
		},
		{
			ID:          "html/button-type",
			Severity:    SeverityError,
			Description: "Every <button> must declare an explicit type attribute (button, submit, or reset) to prevent accidental form submission",
		},
		{
			ID:          "html/accessible-interactive-name",
			Severity:    SeverityError,
			Description: "Every <button> and <a href> must have an accessible name (visible text, aria-label, aria-labelledby, title, or non-empty alt)",
		},
		{
			ID:          "html/viewport-meta",
			Severity:    SeverityError,
			Description: "Every full HTML document must declare <meta name=\"viewport\"> without disabling user zoom",
		},
		{
			ID:          "html/og-image-absolute",
			Severity:    SeverityError,
			Description: "Every <meta property=\"og:image\"> must use an absolute https:// URL so social crawlers can fetch it",
		}, {
			ID:          "html/og-image-format",
			Severity:    SeverityError,
			Description: "Require JPEG or PNG for og:image; LinkedIn, Slack and others do not show AVIF or SVG in link previews",
		},
		{
			ID:          "html/canonical-https",
			Severity:    SeverityError,
			Description: "Every <link rel=\"canonical\"> must declare an absolute https:// URL",
		},
		{
			ID:          "html/no-duplicate-canonical",
			Severity:    SeverityError,
			Description: "Every HTML document must declare at most one <link rel=\"canonical\"> element",
		},
		{
			ID:          "html/idref-exists",
			Severity:    SeverityError,
			Description: "Every aria-labelledby, aria-describedby, aria-controls, popovertarget, and commandfor reference must match an id in the same HTML document",
		},
		{
			ID:          "html/no-link-to-redirect",
			Severity:    SeverityError,
			Description: "Internal <a href> links must point to the canonical destination URL rather than a redirected source path in public/_redirects",
		},
		{
			ID:          "html/no-js-leak",
			Severity:    SeverityError,
			Description: "Prohibit leaked JavaScript values ([object Object], undefined, NaN) in rendered or static HTML markup",
		},

		// JS rules (evaluated by runJSBatch)
		{
			ID:          "js/no-unsafe-sinks",
			Severity:    SeverityError,
			Description: "Prohibit unsafe dynamic code execution sinks (eval, new Function, document.write, javascript: URLs)",
		},
		{
			ID:          "js/no-implied-eval",
			Severity:    SeverityError,
			Description: "Prohibit passing string literals to setTimeout() or setInterval() (implied eval / CSP violation)",
		},
		{
			ID:          "js/no-var",
			Severity:    SeverityError,
			Description: "Prohibit legacy var declarations in modern JS/ESM; use const or let",
		},
		{
			ID:          "js/no-console-log",
			Severity:    SeverityError,
			Description: "Prohibit debug console.log() calls in production Worker and browser runtime JS (use console.error / console.warn)",
		},
		{
			ID:          "js/no-alert-confirm-prompt",
			Severity:    SeverityError,
			Description: "Prohibit blocking browser dialogs (alert, confirm, prompt) in production frontend and Worker JS",
		},
		{
			ID:          "js/no-debugger",
			Severity:    SeverityError,
			Description: "Prohibit leftover debugger; statements in production frontend and Worker JS",
		},
		{
			ID:          "js/no-proto-or-with",
			Severity:    SeverityError,
			Description: "Prohibit legacy __proto__ access and with() statements in modern JS",
		},
		{
			ID:          "js/no-legacy-xhr",
			Severity:    SeverityError,
			Description: "Prohibit legacy XMLHttpRequest; use modern fetch() with AbortSignal.timeout()",
		},
		{
			ID:          "js/no-document-domain",
			Severity:    SeverityError,
			Description: "Prohibit deprecated document.domain (disabled in modern browsers)",
		},
		{
			ID:          "js/no-ts-ignore",
			Severity:    SeverityError,
			Description: "Prohibit @ts-ignore / @ts-nocheck suppressions; fix JSDoc types explicitly",
		},
		{
			ID:          "js/no-innerhtml",
			Severity:    SeverityError,
			Description: "Prohibit innerHTML / outerHTML / insertAdjacentHTML in browser JS; use <template>, createElement() / el(), textContent, and replaceChildren()",
		},
		{
			ID:          "js/no-legacy-dom-apis",
			Severity:    SeverityError,
			Description: "Prohibit deprecated DOM/JS APIs (document.execCommand, document.all, window.event, unescape, .substr, arguments.callee, keyCode/which/charCode)",
		},
		{
			ID:          "js/no-unload-events",
			Severity:    SeverityError,
			Description: "Prohibit unload/beforeunload handlers that disable browser Back/Forward Cache (bfcache); use pagehide or visibilitychange",
		},
		{
			ID:          "js/no-json-deep-clone",
			Severity:    SeverityError,
			Description: "Prohibit legacy JSON.parse(JSON.stringify(...)) deep clones; use native structuredClone()",
		},
		{
			ID:          "js/no-hasownproperty-call",
			Severity:    SeverityError,
			Description: "Prohibit verbose Object.prototype.hasOwnProperty.call(...); use native Object.hasOwn()",
		},
		{
			ID:          "js/local-import-exists",
			Severity:    SeverityError,
			Description: "Relative ESM import/export specifiers (./ or ../) in Worker and public JS must resolve case-sensitively on disk",
		},
	}
}
