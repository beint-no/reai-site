package lint

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// resolveSubmoduleHEAD reads the checked-out commit SHA of an initialized git submodule
// directly from its gitdir without spawning a `git submodule status` subprocess.
func resolveSubmoduleHEAD(hubRoot, subPath string) string {
	dotGitPath := filepath.Join(hubRoot, filepath.FromSlash(subPath), ".git")
	info, err := os.Stat(dotGitPath)
	if err != nil {
		return ""
	}
	gitDir := dotGitPath
	if !info.IsDir() {
		raw, err := os.ReadFile(dotGitPath)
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
			gitDir = rel
		} else {
			gitDir = filepath.Clean(filepath.Join(filepath.Dir(dotGitPath), rel))
		}
	}

	headRaw, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return ""
	}
	head := strings.TrimSpace(string(headRaw))
	if ref, isSym := strings.CutPrefix(head, "ref:"); isSym {
		ref = strings.TrimSpace(ref)
		if refRaw, err := os.ReadFile(filepath.Join(gitDir, filepath.FromSlash(ref))); err == nil {
			return strings.TrimSpace(string(refRaw))
		}
		if packed, err := os.Open(filepath.Join(gitDir, "packed-refs")); err == nil {
			defer packed.Close()
			scanner := bufio.NewScanner(packed)
			for scanner.Scan() {
				l := strings.TrimSpace(scanner.Text())
				if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "^") {
					continue
				}
				fields := strings.Fields(l)
				if len(fields) >= 2 && fields[1] == ref {
					return fields[0]
				}
			}
			if err := scanner.Err(); err != nil {
				return ""
			}
		}
		return ""
	}
	return head
}

func hubRules() []Rule {
	return []Rule{
		{
			ID:          "hub/submodule-registration",
			Severity:    SeverityError,
			Description: "Resource directories under resources/ must be registered in .gitmodules and git HEAD; customer sites under sites/ are on-demand clones",
			RunHub: func(hub *HubContext) []Finding {
				var out []Finding
				for _, s := range hub.Submodules {
					if s.Kind == "site" {
						if s.InGitmodules || s.InGitIndex {
							out = append(out, Finding{
								Rule:     "hub/submodule-registration",
								Severity: SeverityError,
								Repo:     "customer-sites",
								File:     s.Path,
								Message:  fmt.Sprintf("customer site should be an on-demand clone, not a git submodule (in .gitmodules=%v, in git index=%v)", s.InGitmodules, s.InGitIndex),
								Hint:     "remove the submodule from .gitmodules and the git index (`git rm --cached customer-sites/<path>`); clone on demand with `./customer-sites/tools/clone.sh <repo>`",
							})
						}
						continue
					}
					if s.OnDisk && (!s.InGitmodules || !s.InGitIndex) {
						out = append(out, Finding{
							Rule:     "hub/submodule-registration",
							Severity: SeverityError,
							Repo:     "customer-sites",
							File:     s.Path,
							Message:  fmt.Sprintf("directory exists on disk but registration is incomplete (in .gitmodules=%v, in git index=%v)", s.InGitmodules, s.InGitIndex),
							Hint:     "register the repository with `git submodule add https://github.com/beint-no/<repo>.git customer-sites/<path>` or remove the untracked directory",
						})
					} else if s.InGitmodules != s.InGitIndex {
						out = append(out, Finding{
							Rule:     "hub/submodule-registration",
							Severity: SeverityError,
							Repo:     "customer-sites",
							File:     s.Path,
							Message:  fmt.Sprintf("submodule registration mismatch (in .gitmodules=%v, in git index=%v)", s.InGitmodules, s.InGitIndex),
							Hint:     "sync .gitmodules and the git index (`git submodule sync` or remove the stale entry)",
						})
					}
					if s.InGitmodules && !strings.HasPrefix(s.URL, "https://github.com/beint-no/") {
						out = append(out, Finding{
							Rule:     "hub/submodule-registration",
							Severity: SeverityError,
							Repo:     "customer-sites",
							File:     "../.gitmodules",
							Message:  fmt.Sprintf("submodule %s has non-standard URL %q", s.Path, s.URL),
							Hint:     "use an HTTPS URL under `https://github.com/beint-no/<repo>.git` in .gitmodules",
						})
					}
				}
				return out
			},
		},
		{
			ID:          "hub/submodule-clean",
			Severity:    SeverityWarn,
			Description: "Initialized submodules should match the hub's pinned commit without local drift",
			RunHub: func(hub *HubContext) []Finding {
				if len(hub.Submodules) == 0 {
					return nil
				}
				var out []Finding
				for _, s := range hub.Submodules {
					if !s.OnDisk || s.PinnedSHA == "" {
						continue
					}
					if actual := resolveSubmoduleHEAD(hub.Root, s.Path); actual != "" && actual != s.PinnedSHA {
						out = append(out, Finding{
							Rule:     "hub/submodule-clean",
							Severity: SeverityWarn,
							Repo:     "customer-sites",
							File:     s.Path,
							Message:  "checked-out submodule commit differs from hub pinned commit",
							Hint:     "run `git submodule update` or commit the reviewed submodule pointer update",
						})
					}
				}
				if hub.GitIndexLoaded {
					for _, path := range hub.UnmergedSubmodules {
						out = append(out, Finding{
							Rule:     "hub/submodule-clean",
							Severity: SeverityError,
							Repo:     "customer-sites",
							File:     path,
							Message:  "submodule has merge conflicts",
							Hint:     "resolve the submodule conflict in git before committing",
						})
					}
					return out
				}
				// Fallback when .git/index could not be parsed directly.
				unmergedCmd := exec.Command("git", "-C", hub.Root, "ls-files", "--unmerged", "--", "sites", "resources")
				if uOut, err := unmergedCmd.Output(); err == nil {
					seenConflict := map[string]bool{}
					for raw := range bytes.SplitSeq(bytes.TrimSpace(uOut), []byte("\n")) {
						if len(raw) == 0 {
							continue
						}
						_, path, ok := strings.Cut(string(raw), "\t")
						if !ok || seenConflict[path] {
							continue
						}
						seenConflict[path] = true
						out = append(out, Finding{
							Rule:     "hub/submodule-clean",
							Severity: SeverityError,
							Repo:     "customer-sites",
							File:     strings.TrimSpace(path),
							Message:  "submodule has merge conflicts",
							Hint:     "resolve the submodule conflict in git before committing",
						})
					}
				}
				return out
			},
		},
	}
}
