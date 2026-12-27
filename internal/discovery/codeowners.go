package discovery

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// CodeOwnerRule maps a glob-like path pattern to one or more owner teams/handles.
type CodeOwnerRule struct {
	Pattern string
	Owners  []string
}

// LoadCodeOwners searches standard GitHub/GitLab CODEOWNERS locations and parses rules.
func LoadCodeOwners(root string) []CodeOwnerRule {
	candidates := []string{
		filepath.Join(root, ".github", "CODEOWNERS"),
		filepath.Join(root, "CODEOWNERS"),
		filepath.Join(root, "docs", "CODEOWNERS"),
	}
	var path string
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			path = c
			break
		}
	}
	if path == "" {
		return nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var rules []CodeOwnerRule
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		rules = append(rules, CodeOwnerRule{
			Pattern: fields[0],
			Owners:  fields[1:],
		})
	}
	return rules
}

// MatchOwner applies CODEOWNERS last-match-wins semantics to a slash-separated relative path.
func MatchOwner(rules []CodeOwnerRule, relPath string) string {
	norm := filepath.ToSlash(relPath)
	if !strings.HasPrefix(norm, "/") {
		norm = "/" + norm
	}
	var matched string
	for _, r := range rules {
		pat := strings.TrimSpace(r.Pattern)
		if pat == "*" {
			matched = r.Owners[0]
			continue
		}
		cleanPat := pat
		if strings.HasPrefix(cleanPat, "/") {
			// Anchored from repo root
			if strings.HasSuffix(cleanPat, "/") {
				if strings.HasPrefix(norm, cleanPat) || norm+"/" == cleanPat {
					matched = r.Owners[0]
				}
			} else if strings.HasPrefix(norm, cleanPat+"/") || norm == cleanPat {
				matched = r.Owners[0]
			} else if ok, _ := filepath.Match(cleanPat, norm); ok {
				matched = r.Owners[0]
			}
		} else {
			// Unanchored segment match
			trimmed := strings.TrimSuffix(cleanPat, "/")
			if strings.Contains(norm, "/"+trimmed+"/") || strings.HasSuffix(norm, "/"+trimmed) {
				matched = r.Owners[0]
			}
		}
	}
	return matched
}
