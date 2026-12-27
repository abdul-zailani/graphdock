package discovery

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/graphdock/graphdock/internal/model"
)

var (
	skipDirs = map[string]bool{
		".git":         true,
		"node_modules": true,
		"vendor":       true,
		"dist":         true,
		"build":        true,
		".next":        true,
		"__pycache__":  true,
		".venv":        true,
		"venv":         true,
	}
	goModuleRe     = regexp.MustCompile(`(?m)^module\s+(\S+)`)
	pyProjectRe    = regexp.MustCompile(`(?m)^name\s*=\s*["']([^"']+)["']`)
	nonAlnumDashRe = regexp.MustCompile(`[^a-z0-9-]+`)
)

// Slugify converts any service/resource name into a stable lowercase identifier.
func Slugify(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, ".", "-")
	s = strings.ReplaceAll(s, "/", "-")
	s = strings.ReplaceAll(s, "@", "")
	s = nonAlnumDashRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// ServiceInfo stores discovered directory boundaries for downstream analyzers.
type ServiceInfo struct {
	Entity model.Entity
	AbsDir string
	RelDir string
}

// ShouldSkipDir reports whether a directory should be skipped during scanning.
func ShouldSkipDir(name string) bool {
	return skipDirs[name]
}

// DiscoverServices locates service/library boundaries in monorepos and single-service repos.
func DiscoverServices(root string, owners []CodeOwnerRule) ([]ServiceInfo, error) {
	byDir := make(map[string]*ServiceInfo)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if ShouldSkipDir(d.Name()) && path != root {
				return filepath.SkipDir
			}
			return nil
		}

		name := d.Name()
		dir := filepath.Dir(path)
		relDir, _ := filepath.Rel(root, dir)
		relDir = filepath.ToSlash(relDir)

		// Skip infra/contracts/docs folders that only contain manifests unless they also hold code markers.
		switch name {
		case "package.json", "go.mod", "pyproject.toml", "Dockerfile":
			svc := ensureService(byDir, root, dir, relDir, owners)
			enrichService(svc, path, name)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// If root itself is only a workspace container (has sub-services), drop root when it lacks a Dockerfile.
	if len(byDir) > 1 {
		if rootSvc, ok := byDir[root]; ok {
			if _, hasDocker := rootSvc.Entity.Metadata["has_dockerfile"]; !hasDocker {
				delete(byDir, root)
			}
		}
	}

	result := make([]ServiceInfo, 0, len(byDir))
	for _, s := range byDir {
		if s.Entity.ID == "" {
			s.Entity.ID = "service:" + Slugify(s.Entity.Name)
		}
		result = append(result, *s)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].RelDir < result[j].RelDir
	})
	return result, nil
}

func ensureService(byDir map[string]*ServiceInfo, root, absDir, relDir string, owners []CodeOwnerRule) *ServiceInfo {
	if existing, ok := byDir[absDir]; ok {
		return existing
	}
	baseName := filepath.Base(absDir)
	if absDir == root {
		baseName = filepath.Base(root)
	}
	slug := Slugify(baseName)
	owner := MatchOwner(owners, relDir)
	info := &ServiceInfo{
		AbsDir: absDir,
		RelDir: relDir,
		Entity: model.Entity{
			ID:          "service:" + slug,
			Kind:        model.KindService,
			Name:        slug,
			RepoPath:    relDir,
			OwnerTeam:   owner,
			Metadata:    map[string]any{},
			SourceState: model.SourceDiscovered,
		},
	}
	byDir[absDir] = info
	return info
}

func enrichService(svc *ServiceInfo, filePath, fileName string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(data)

	switch fileName {
	case "package.json":
		var pkg struct {
			Name            string            `json:"name"`
			Dependencies    map[string]string `json:"dependencies"`
			DevDependencies map[string]string `json:"devDependencies"`
		}
		if json.Unmarshal(data, &pkg) == nil {
			if pkg.Name != "" && !strings.HasPrefix(pkg.Name, "@") {
				// Prefer directory name if package.json matches a generic name like "app".
				if pkg.Name != "app" && pkg.Name != "web" {
					svc.Entity.Name = Slugify(pkg.Name)
					svc.Entity.ID = "service:" + svc.Entity.Name
				}
			}
			svc.Entity.RuntimeLang = "typescript"
			if _, hasTS := pkg.DevDependencies["typescript"]; !hasTS {
				if _, hasTS2 := pkg.Dependencies["typescript"]; !hasTS2 {
					svc.Entity.RuntimeLang = "javascript"
				}
			}
			svc.Entity.Metadata["manifest"] = "package.json"
		}
	case "go.mod":
		svc.Entity.RuntimeLang = "go"
		svc.Entity.Metadata["manifest"] = "go.mod"
		if m := goModuleRe.FindStringSubmatch(text); len(m) == 2 {
			svc.Entity.Metadata["go_module"] = m[1]
		}
	case "pyproject.toml":
		svc.Entity.RuntimeLang = "python"
		svc.Entity.Metadata["manifest"] = "pyproject.toml"
		if m := pyProjectRe.FindStringSubmatch(text); len(m) == 2 && m[1] != "" {
			svc.Entity.Name = Slugify(m[1])
			svc.Entity.ID = "service:" + svc.Entity.Name
		}
	case "Dockerfile":
		svc.Entity.Metadata["has_dockerfile"] = true
	}
}

// FindOwningService returns the deepest service whose directory contains absFile.
func FindOwningService(services []ServiceInfo, absFile string) *ServiceInfo {
	var best *ServiceInfo
	for i := range services {
		svc := &services[i]
		if absFile == svc.AbsDir || strings.HasPrefix(absFile, svc.AbsDir+string(filepath.Separator)) {
			if best == nil || len(svc.AbsDir) > len(best.AbsDir) {
				best = svc
			}
		}
	}
	return best
}
