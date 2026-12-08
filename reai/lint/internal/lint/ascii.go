package lint

import "strings"

var (
	asciiLower       [256]byte
	isHexByte        [256]bool
	isSpaceByte      [256]bool
	isIdentByte      [256]bool
	isIdentStartByte [256]bool
	isHTMLTagByte    [256]bool
	isHTMLAttrByte   [256]bool
	isCSSIdentByte   [256]bool
)

func init() {
	for i := range 256 {
		b := byte(i)
		if b >= 'A' && b <= 'Z' {
			asciiLower[i] = b + ('a' - 'A')
		} else {
			asciiLower[i] = b
		}
		if (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F') {
			isHexByte[i] = true
		}
		if b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' {
			isSpaceByte[i] = true
		}
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' || b == '$' {
			isIdentStartByte[i] = true
			isIdentByte[i] = true
		}
		if b >= '0' && b <= '9' {
			isIdentByte[i] = true
		}
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '-' || b == ':' {
			isHTMLTagByte[i] = true
		}
		if b > 0x20 && b != '/' && b != '>' && b != '=' && b != '"' && b != '\'' {
			isHTMLAttrByte[i] = true
		}
		if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '-' || b == '_' {
			isCSSIdentByte[i] = true
		}
	}
}

// equalFoldASCII compares s against an already-lowercase ASCII literal with zero allocations.
func equalFoldASCII(s, lower string) bool {
	if len(s) != len(lower) {
		return false
	}
	for i := range len(lower) {
		if asciiLower[s[i]] != lower[i] {
			return false
		}
	}
	return true
}

// hasPrefixFoldASCII reports whether s starts with the already-lowercase ASCII prefix.
func hasPrefixFoldASCII(s, lowerPrefix string) bool {
	if len(s) < len(lowerPrefix) {
		return false
	}
	for i := range len(lowerPrefix) {
		if asciiLower[s[i]] != lowerPrefix[i] {
			return false
		}
	}
	return true
}

// hasSuffixFoldASCII reports whether s ends with the already-lowercase ASCII suffix.
func hasSuffixFoldASCII(s, lowerSuffix string) bool {
	if len(s) < len(lowerSuffix) {
		return false
	}
	off := len(s) - len(lowerSuffix)
	for i := range len(lowerSuffix) {
		if asciiLower[s[off+i]] != lowerSuffix[i] {
			return false
		}
	}
	return true
}

// indexFoldASCII finds the first occurrence of an already-lowercase ASCII needle in s
// with zero allocations, using SIMD IndexByte on lowercase/uppercase first byte when possible.
func indexFoldASCII(s, lowerNeedle string) int {
	n := len(lowerNeedle)
	if n == 0 {
		return 0
	}
	if n > len(s) {
		return -1
	}
	c0 := lowerNeedle[0]
	var c0Upper byte
	if c0 >= 'a' && c0 <= 'z' {
		c0Upper = c0 - ('a' - 'A')
	} else {
		c0Upper = c0
	}
	limit := len(s) - n
	if c0 == c0Upper {
		// Non-alphabetic first byte: jump directly with SIMD strings.IndexByte.
		for i := 0; i <= limit; {
			rel := strings.IndexByte(s[i:limit+1], c0)
			if rel < 0 {
				return -1
			}
			pos := i + rel
			match := true
			for j := 1; j < n; j++ {
				if asciiLower[s[pos+j]] != lowerNeedle[j] {
					match = false
					break
				}
			}
			if match {
				return pos
			}
			i = pos + 1
		}
		return -1
	}
	for i := 0; i <= limit; i++ {
		b := s[i]
		if b != c0 && b != c0Upper {
			continue
		}
		match := true
		for j := 1; j < n; j++ {
			if asciiLower[s[i+j]] != lowerNeedle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// containsFoldASCII reports whether s contains the already-lowercase ASCII needle.
func containsFoldASCII(s, lowerNeedle string) bool {
	return indexFoldASCII(s, lowerNeedle) >= 0
}

// containsWordFoldASCII reports whether s contains the lowercase ASCII word bounded by non-identifier bytes.
func containsWordFoldASCII(s, lowerWord string) bool {
	n := len(lowerWord)
	if n == 0 || n > len(s) {
		return false
	}
	for i := 0; i <= len(s)-n; {
		rel := indexFoldASCII(s[i:], lowerWord)
		if rel < 0 {
			return false
		}
		pos := i + rel
		prevOK := pos == 0 || !isCSSIdentByte[s[pos-1]]
		nextOK := pos+n == len(s) || !isCSSIdentByte[s[pos+n]]
		if prevOK && nextOK {
			return true
		}
		i = pos + 1
	}
	return false
}

var bannedCDNHosts = [...]string{
	"unpkg.com",
	"cdn.jsdelivr.net",
	"cdnjs.cloudflare.com",
	"fonts.googleapis.com",
	"fonts.gstatic.com",
	"ajax.googleapis.com",
}

// findBannedCDNURL scans s for an http(s):// URL pointing at a prohibited third-party CDN
// with zero allocations and returns the matched URL prefix and byte offset, or ("", -1).
func findBannedCDNURL(s string) (string, int) {
	if !strings.Contains(s, "://") {
		return "", -1
	}
	for i := 0; i < len(s); {
		rel := strings.Index(s[i:], "://")
		if rel < 0 {
			return "", -1
		}
		sep := i + rel
		start := -1
		if sep >= 5 && hasPrefixFoldASCII(s[sep-5:sep], "https") {
			start = sep - 5
		} else if sep >= 4 && hasPrefixFoldASCII(s[sep-4:sep], "http") {
			start = sep - 4
		}
		if start >= 0 {
			after := s[sep+3:]
			for _, host := range bannedCDNHosts {
				if hasPrefixFoldASCII(after, host) {
					end := sep + 3 + len(host)
					if end == len(s) || !isCSSIdentByte[s[end]] && s[end] != '.' {
						return s[start:end], start
					}
				}
			}
		}
		i = sep + 3
	}
	return "", -1
}

// trimSpaceASCII trims ASCII whitespace without allocating.
func trimSpaceASCII(s string) string {
	start := 0
	for start < len(s) && isSpaceByte[s[start]] {
		start++
	}
	end := len(s)
	for end > start && isSpaceByte[s[end-1]] {
		end--
	}
	return s[start:end]
}
