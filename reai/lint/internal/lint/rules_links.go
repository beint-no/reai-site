package lint

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

func linkRules() []Rule {
	return []Rule{
		{
			ID:          "links/external",
			Severity:    SeverityError,
			Description: "Verify external https:// <a href> links in HTML do not answer 404, 410, or NXDOMAIN (opt-in via -links)",
			LinksOnly:   true,
			RunRepo: func(hub *HubContext, repo *RepoContext) []Finding {
				return checkRepoExternalLinks(repo, nil)
			},
		},
	}
}

// resolveInternalPageLink normalizes an internal <a href> to a root-relative path without query/fragment.
// Returns ok=false for external URLs, schemes (mailto:, tel:, javascript:), fragments, templates, or static assets.
func resolveInternalPageLink(fileRelPath, pubRoot, rawHref string) (resolved string, isExplicitHTML bool, ok bool) {
	if rawHref == "" || strings.HasPrefix(rawHref, "#") || strings.HasPrefix(rawHref, "//") || strings.ContainsAny(rawHref, "{}$") {
		return "", false, false
	}
	// Ignore URLs with a scheme (https:, http:, mailto:, tel:, sms:, data:, javascript:, blob:, etc.).
	if colon := strings.IndexByte(rawHref, ':'); colon > 0 {
		before := rawHref[:colon]
		if !strings.ContainsAny(before, "/?#") {
			return "", false, false
		}
	}
	clean := rawHref
	if q := strings.IndexAny(clean, "?#"); q >= 0 {
		clean = clean[:q]
	}
	if clean == "" {
		return "", false, false
	}
	if strings.HasPrefix(clean, "/") {
		resolved = path.Clean(clean)
		if strings.HasSuffix(clean, "/") && resolved != "/" {
			resolved += "/"
		}
	} else {
		relInPub := strings.TrimPrefix(strings.ReplaceAll(fileRelPath, "\\", "/"), pubRoot+"/")
		baseDir := path.Dir("/" + relInPub)
		joined := path.Join(baseDir, clean)
		if !strings.HasPrefix(joined, "/") {
			joined = "/" + joined
		}
		resolved = joined
		if strings.HasSuffix(clean, "/") && resolved != "/" {
			resolved += "/"
		}
	}
	if isCheckedStaticAssetExt(resolved) {
		return "", false, false
	}
	low := strings.ToLower(resolved)
	isExplicitHTML = strings.HasSuffix(low, ".html") || strings.HasSuffix(low, ".htm")
	return resolved, isExplicitHTML, true
}

// redirectPlaceholderRe matches :placeholder segments in _redirects sources.
var redirectPlaceholderRe = regexp.MustCompile(`:[A-Za-z]\w*`)

func isDynamicRedirectSource(src string) bool {
	return strings.Contains(src, "*") || redirectPlaceholderRe.MatchString(src)
}

// redirectFields splits a _redirects rule into fields without a trailing "# comment", like Wrangler does.
func redirectFields(line string) []string {
	fields := strings.Fields(line)
	for i, field := range fields {
		if i > 0 && strings.HasPrefix(field, "#") {
			return fields[:i]
		}
	}
	return fields
}

func loadPublicRedirects(repo *RepoContext, pubRoot string) []string {
	if repo.AbsPath == "" || pubRoot == "" {
		return nil
	}
	f, err := os.Open(filepath.Join(repo.AbsPath, filepath.FromSlash(pubRoot), "_redirects"))
	if err != nil {
		return nil
	}
	defer f.Close()
	var sources []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := redirectFields(line)
		if len(fields) >= 2 && strings.HasPrefix(fields[0], "/") {
			sources = append(sources, fields[0])
		}
	}
	if err := sc.Err(); err != nil {
		return nil
	}
	return sources
}

// loadStaticRedirectMap returns exact non-wildcard HTTP redirect rules (source -> destination)
// from public/_redirects (excluding 200 proxy/rewrites and * / :param patterns).
func loadStaticRedirectMap(repo *RepoContext, pubRoot string) map[string]string {
	if repo.AbsPath == "" || pubRoot == "" {
		return nil
	}
	f, err := os.Open(filepath.Join(repo.AbsPath, filepath.FromSlash(pubRoot), "_redirects"))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out map[string]string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := redirectFields(line)
		if len(fields) < 2 || len(fields) > 3 {
			continue
		}
		src, dst := fields[0], fields[1]
		if !strings.HasPrefix(src, "/") || strings.ContainsAny(src, "*:") {
			continue
		}
		if len(fields) == 3 && fields[2] == "200" {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		if _, exists := out[src]; !exists {
			out[src] = dst
		}
		trimmed := strings.TrimSuffix(src, "/")
		if trimmed != "" {
			if _, exists := out[trimmed]; !exists {
				out[trimmed] = dst
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil
	}
	return out
}

func staticInternalTargetExists(target string, pubFiles map[string]bool, redirects []string) bool {
	if pubFiles[target] {
		return true
	}
	trimmed := strings.TrimSuffix(target, "/")
	if trimmed == "" {
		return pubFiles["/index.html"] || pubFiles["/index.htm"]
	}
	if pubFiles[trimmed] || pubFiles[trimmed+".html"] || pubFiles[trimmed+"/index.html"] || pubFiles[trimmed+"/index.htm"] {
		return true
	}
	for _, r := range redirects {
		if r == target || r == trimmed || r == trimmed+"/" {
			return true
		}
		if prefix, wild := strings.CutSuffix(r, "*"); wild && strings.HasPrefix(target, prefix) {
			return true
		}
		if isDynamicRedirectSource(r) {
			pattern := redirectPlaceholderRe.ReplaceAllString(regexp.QuoteMeta(r), `[^/]+`)
			pattern = strings.ReplaceAll(pattern, `\*`, `.*`)
			if ok, err := regexp.MatchString("^"+pattern+"$", target); err == nil && ok {
				return true
			}
		}
	}
	return false
}

type externalLinkUse struct {
	repo string
	file string
	line int
	href string
}

func collectExternalLinksFromHTML(repoName string, f SourceFile, uses map[string][]externalLinkUse) {
	s := f.Content
	n := len(s)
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
		rel := strings.IndexByte(s[i:], '<')
		if rel < 0 {
			break
		}
		lt := i + rel
		if lt+1 >= n {
			break
		}
		if strings.HasPrefix(s[lt:], "<!--") {
			if end := strings.Index(s[lt+4:], "-->"); end >= 0 {
				i = lt + 4 + end + 3
				continue
			}
			break
		}
		j := lt + 1
		if s[j] == '/' || s[j] == '!' || s[j] == '?' {
			gt := strings.IndexByte(s[j:], '>')
			if gt < 0 {
				break
			}
			i = j + gt + 1
			continue
		}
		tagStart := j
		for j < n && !isSpaceByte[s[j]] && s[j] != '>' && s[j] != '/' {
			j++
		}
		tagName := s[tagStart:j]
		isAnchor := len(tagName) == 1 && (tagName[0] == 'a' || tagName[0] == 'A')
		isRawText := equalFoldASCII(tagName, "script") || equalFoldASCII(tagName, "style") || equalFoldASCII(tagName, "textarea")

		var href string
		for j < n && s[j] != '>' {
			for j < n && (isSpaceByte[s[j]] || s[j] == '/') {
				j++
			}
			if j >= n || s[j] == '>' {
				break
			}
			aStart := j
			for j < n && !isSpaceByte[s[j]] && s[j] != '=' && s[j] != '>' && s[j] != '/' {
				j++
			}
			aName := s[aStart:j]
			for j < n && isSpaceByte[s[j]] {
				j++
			}
			var aVal string
			if j < n && s[j] == '=' {
				j++
				for j < n && isSpaceByte[s[j]] {
					j++
				}
				if j < n && (s[j] == '"' || s[j] == '\'') {
					q := s[j]
					j++
					vStart := j
					for j < n && s[j] != q {
						j++
					}
					aVal = s[vStart:j]
					if j < n {
						j++
					}
				} else {
					vStart := j
					for j < n && !isSpaceByte[s[j]] && s[j] != '>' {
						j++
					}
					aVal = s[vStart:j]
				}
			}
			if isAnchor && equalFoldASCII(aName, "href") {
				href = trimSpaceASCII(html.UnescapeString(aVal))
			}
		}
		if j < n && s[j] == '>' {
			j++
		}
		if isAnchor && hasPrefixFoldASCII(href, "https://") && !strings.ContainsAny(href, "{}$") {
			if parsed, err := url.Parse(href); err == nil && parsed.Host != "" && !isIgnoredExternalHost(parsed.Hostname()) {
				parsed.Fragment = ""
				cleanURL := parsed.String()
				uses[cleanURL] = append(uses[cleanURL], externalLinkUse{
					repo: repoName,
					file: f.RelPath,
					line: lineAt(lt),
					href: href,
				})
			}
		}
		if isRawText {
			closeTag := "</" + strings.ToLower(tagName)
			if end := indexFoldASCII(s[j:], closeTag); end >= 0 {
				if gt := strings.IndexByte(s[j+end:], '>'); gt >= 0 {
					i = j + end + gt + 1
					continue
				}
			}
			break
		}
		i = j
	}
}

func isIgnoredExternalHost(host string) bool {
	h := strings.ToLower(host)
	switch h {
	case "localhost", "127.0.0.1", "example.com", "example.no", "example.org", "example.net":
		return true
	}
	return strings.HasSuffix(h, ".example") || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".test")
}

func checkRepoExternalLinks(repo *RepoContext, client *http.Client) []Finding {
	if !repo.Initialized || len(repo.FrontendHTML) == 0 {
		return nil
	}
	uses := map[string][]externalLinkUse{}
	for _, f := range repo.FrontendHTML {
		collectExternalLinksFromHTML(repo.Name, f, uses)
	}
	if len(uses) == 0 {
		return nil
	}

	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}

	hosts := map[string][]string{}
	for u := range uses {
		parsed, err := url.Parse(u)
		if err != nil {
			continue
		}
		h := strings.ToLower(parsed.Hostname())
		hosts[h] = append(hosts[h], u)
	}
	for h := range hosts {
		sort.Strings(hosts[h])
	}

	slots := make(chan struct{}, 64)
	var (
		mu         sync.Mutex
		wg         sync.WaitGroup
		findings   []Finding
		unverified []string
		broken     int
	)

	for _, list := range hosts {
		jobs := make(chan string, len(list))
		for _, u := range list {
			jobs <- u
		}
		close(jobs)
		workers := min(4, len(list))
		wg.Add(workers)
		for range workers {
			go func() {
				defer wg.Done()
				for u := range jobs {
					slots <- struct{}{}
					status, err := fetchLinkStatus(client, u)
					<-slots

					switch {
					case err == nil && status < 300:
					case err == nil && (status == http.StatusNotFound || status == http.StatusGone):
						mu.Lock()
						broken++
						for _, use := range uses[u] {
							findings = append(findings, Finding{
								Rule:     "links/external",
								Severity: SeverityError,
								Repo:     use.repo,
								File:     use.file,
								Line:     use.line,
								Message:  fmt.Sprintf("external link %s returned HTTP %d", use.href, status),
								Hint:     "update the link to a working destination or remove it",
							})
						}
						mu.Unlock()
					case isNotFoundDNS(err):
						mu.Lock()
						broken++
						for _, use := range uses[u] {
							findings = append(findings, Finding{
								Rule:     "links/external",
								Severity: SeverityError,
								Repo:     use.repo,
								File:     use.file,
								Line:     use.line,
								Message:  fmt.Sprintf("external link %s points to a host that does not exist (NXDOMAIN)", use.href),
								Hint:     "fix the domain typo or remove the broken link",
							})
						}
						mu.Unlock()
					default:
						why := fmt.Sprintf("HTTP %d", status)
						if err != nil {
							why = shortLinkError(err)
						}
						first := uses[u][0]
						mu.Lock()
						unverified = append(unverified, fmt.Sprintf("  %s (%s) in %s:%s:%d", u, why, first.repo, first.file, first.line))
						mu.Unlock()
					}
				}
			}()
		}
	}
	wg.Wait()
	sort.Strings(unverified)
	fmt.Fprintf(os.Stderr, "Checked %d external links across %d host(s): %d broken, %d unverified\n", len(uses), len(hosts), broken, len(unverified))
	if len(unverified) > 0 {
		fmt.Fprintf(os.Stderr, "Unverified external links (bot-blocked, 403/5xx, or timed out — check manually if needed):\n%s\n", strings.Join(unverified, "\n"))
	}
	return findings
}

func fetchLinkStatus(client *http.Client, u string) (int, error) {
	var (
		status int
		err    error
	)
	for attempt := range 2 {
		if attempt > 0 {
			time.Sleep(3 * time.Second)
		}
		status, err = fetchLinkOnce(client, u)
		if err == nil && status != http.StatusTooManyRequests && status < 500 {
			break
		}
		if isNotFoundDNS(err) {
			break
		}
	}
	return status, err
}

func isNotFoundDNS(err error) bool {
	dnsErr, ok := errors.AsType[*net.DNSError](err)
	return ok && dnsErr.IsNotFound
}

func fetchLinkOnce(client *http.Client, u string) (int, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; reai-site-lint; +https://github.com/beint-no/reai-site)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	res.Body.Close()
	return res.StatusCode, nil
}

func shortLinkError(err error) string {
	if ne, ok := errors.AsType[net.Error](err); ok && ne.Timeout() {
		return "timed out"
	}
	msg := err.Error()
	if i := strings.LastIndex(msg, ": "); i >= 0 {
		msg = msg[i+2:]
	}
	return msg
}
