package lint

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

// resolveGitDir locates the actual .git directory for a repository or git worktree.
func resolveGitDir(repoRoot string) string {
	dotGit := filepath.Join(repoRoot, ".git")
	info, err := os.Stat(dotGit)
	if err != nil {
		return ""
	}
	if info.IsDir() {
		return dotGit
	}
	raw, err := os.ReadFile(dotGit)
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(raw))
	rel, ok := strings.CutPrefix(line, "gitdir:")
	if !ok {
		return ""
	}
	rel = strings.TrimSpace(rel)
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Clean(filepath.Join(repoRoot, rel))
}

// readHubGitIndex reads tracked submodule gitlinks and unmerged conflict paths directly
// from the enclosing repository's binary .git/index (v2, v3, or v4) with zero subprocess forks.
// Returns ok=false if the index is unavailable or uses an unsupported format so callers can fall back to git CLI.
func readHubGitIndex(hubRoot string) (gitlinks map[string]string, unmerged []string, ok bool) {
	repoRoot := filepath.Dir(hubRoot)
	gitDir := resolveGitDir(repoRoot)
	if gitDir == "" {
		return nil, nil, false
	}
	data, err := os.ReadFile(filepath.Join(gitDir, "index"))
	if err != nil {
		return nil, nil, false
	}
	return parseGitIndex(data, hubDirectory+"/")
}

// parseGitIndex parses a Git binary index file (versions 2, 3, and 4) and extracts:
//   - gitlinks: map of hub-relative submodule path ("sites/foo") -> 40-char lowercase SHA-1 hex (stage 0, mode 0160000)
//   - unmerged: deduplicated hub-relative paths under sites/ or resources/ with merge conflict stage != 0
func parseGitIndex(data []byte, hubPrefix string) (gitlinks map[string]string, unmerged []string, ok bool) {
	if len(data) < 12 || data[0] != 'D' || data[1] != 'I' || data[2] != 'R' || data[3] != 'C' {
		return nil, nil, false
	}
	version := binary.BigEndian.Uint32(data[4:8])
	if version < 2 || version > 4 {
		return nil, nil, false
	}
	entryCount := binary.BigEndian.Uint32(data[8:12])
	gitlinks = make(map[string]string, 48)
	var seenUnmerged map[string]bool

	pos := 12
	var prevPath []byte
	sitesPrefix := hubPrefix + "sites/"
	resourcesPrefix := hubPrefix + "resources/"

	for range entryCount {
		entryStart := pos
		if pos+62 > len(data) {
			return nil, nil, false
		}
		mode := binary.BigEndian.Uint32(data[pos+24 : pos+28])
		oidBytes := data[pos+40 : pos+60]
		flags := binary.BigEndian.Uint16(data[pos+60 : pos+62])
		stage := (flags >> 12) & 0x3
		extended := (flags & 0x4000) != 0
		pos += 62

		if extended {
			if version < 3 || pos+2 > len(data) {
				return nil, nil, false
			}
			pos += 2
		}

		var pathBytes []byte
		if version == 4 {
			// v4 prefix-compressed path: varint strip count followed by NUL-terminated suffix.
			var stripLen uint64
			for {
				if pos >= len(data) {
					return nil, nil, false
				}
				b := data[pos]
				pos++
				stripLen = (stripLen << 7) | uint64(b&0x7f)
				if b&0x80 == 0 {
					break
				}
				stripLen++ // Git offset-encoding varint adds 1 for each continuation byte
			}
			nulIdx := bytes.IndexByte(data[pos:], 0)
			if nulIdx < 0 {
				return nil, nil, false
			}
			suffix := data[pos : pos+nulIdx]
			pos += nulIdx + 1
			if int(stripLen) > len(prevPath) {
				return nil, nil, false
			}
			keep := len(prevPath) - int(stripLen)
			nextPath := make([]byte, keep+len(suffix))
			copy(nextPath, prevPath[:keep])
			copy(nextPath[keep:], suffix)
			prevPath = nextPath
			pathBytes = nextPath
		} else {
			nameLen := int(flags & 0x0fff)
			var nulIdx int
			if nameLen < 0x0fff && pos+nameLen < len(data) && data[pos+nameLen] == 0 {
				nulIdx = nameLen
			} else {
				nulIdx = bytes.IndexByte(data[pos:], 0)
				if nulIdx < 0 {
					return nil, nil, false
				}
			}
			pathBytes = data[pos : pos+nulIdx]
			// v2/v3 pads entry length to a multiple of 8 bytes (at least 1 NUL byte).
			entryLen := (pos + nulIdx - entryStart) + 1
			pad := (8 - (entryLen & 7)) & 7
			pos = entryStart + entryLen + pad
			if pos > len(data) {
				return nil, nil, false
			}
		}

		// Fast prefix check before allocating string.
		if !hasPrefixBytes(pathBytes, sitesPrefix) && !hasPrefixBytes(pathBytes, resourcesPrefix) {
			continue
		}
		rel := string(pathBytes[len(hubPrefix):])
		if stage != 0 {
			if seenUnmerged == nil {
				seenUnmerged = map[string]bool{}
			}
			if !seenUnmerged[rel] {
				seenUnmerged[rel] = true
				unmerged = append(unmerged, rel)
			}
			continue
		}
		// 0160000 (octal) == 0xe000 == gitlink (submodule commit)
		if mode == 0o160000 {
			var hexBuf [40]byte
			hex.Encode(hexBuf[:], oidBytes)
			gitlinks[rel] = string(hexBuf[:])
		}
	}

	return gitlinks, unmerged, true
}

func hasPrefixBytes(b []byte, prefix string) bool {
	if len(b) < len(prefix) {
		return false
	}
	for i := range len(prefix) {
		if b[i] != prefix[i] {
			return false
		}
	}
	return true
}
