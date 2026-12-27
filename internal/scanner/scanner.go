package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/graphdock/graphdock/internal/analyzer"
	"github.com/graphdock/graphdock/internal/discovery"
	"github.com/graphdock/graphdock/internal/graph"
	"github.com/graphdock/graphdock/internal/model"
)

// Options configures a local metadata-only scan.
type Options struct {
	RootDir       string
	OverridesPath string
	MaxFileBytes  int64
}

// Scan inspects a repository directory and returns a deterministic GraphDock metadata graph.
func Scan(opts Options) (model.Graph, error) {
	start := time.Now()
	if opts.RootDir == "" {
		return model.Graph{}, fmt.Errorf("root directory is required")
	}
	absRoot, err := filepath.Abs(opts.RootDir)
	if err != nil {
		return model.Graph{}, fmt.Errorf("resolve root dir: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return model.Graph{}, fmt.Errorf("stat root dir: %w", err)
	}
	if !info.IsDir() {
		return model.Graph{}, fmt.Errorf("root path %q is not a directory", absRoot)
	}
	maxBytes := opts.MaxFileBytes
	if maxBytes <= 0 {
		maxBytes = 2 * 1024 * 1024 // 2 MiB guard against accidentally reading huge artifacts
	}

	overrides, err := graph.LoadOverrides(opts.OverridesPath)
	if err != nil {
		return model.Graph{}, err
	}

	owners := discovery.LoadCodeOwners(absRoot)
	services, err := discovery.DiscoverServices(absRoot, owners)
	if err != nil {
		return model.Graph{}, fmt.Errorf("discover services: %w", err)
	}

	serviceEntities := make([]model.Entity, 0, len(services))
	for _, s := range services {
		serviceEntities = append(serviceEntities, s.Entity)
	}

	ctx := analyzer.NewContext(absRoot, services, owners)
	var out analyzer.DiscoveryOutput
	scannedFiles := 0

	err = filepath.WalkDir(absRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if discovery.ShouldSkipDir(d.Name()) && path != absRoot {
				return filepath.SkipDir
			}
			return nil
		}
		// Skip symlinks to prevent escaping repository root.
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}

		fi, err := d.Info()
		if err != nil || fi.Size() > maxBytes {
			return nil
		}

		base := strings.ToLower(d.Name())
		ext := strings.ToLower(filepath.Ext(base))
		relPath, err := filepath.Rel(absRoot, path)
		if err != nil {
			return nil
		}
		relSlash := filepath.ToSlash(relPath)

		needsRead := false
		switch {
		case base == "docker-compose.yml" || base == "docker-compose.yaml" || base == "compose.yml" || base == "compose.yaml":
			needsRead = true
		case ext == ".tf" || ext == ".proto" || ext == ".yaml" || ext == ".yml":
			needsRead = true
		case ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" || ext == ".mjs" || ext == ".go" || ext == ".py":
			needsRead = true
		}
		if !needsRead {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		content := string(data)
		scannedFiles++

		switch {
		case base == "docker-compose.yml" || base == "docker-compose.yaml" || base == "compose.yml" || base == "compose.yaml":
			analyzer.AnalyzeDockerCompose(ctx, relSlash, content, &out)
		case ext == ".tf":
			analyzer.AnalyzeTerraform(ctx, relSlash, content, &out)
		case ext == ".proto":
			analyzer.AnalyzeProto(ctx, relSlash, path, content, &out)
		case ext == ".yaml" || ext == ".yml":
			if strings.Contains(content, "openapi:") || strings.Contains(content, "swagger:") {
				analyzer.AnalyzeOpenAPI(ctx, relSlash, path, content, &out)
			}
			if strings.Contains(content, "apiVersion:") && strings.Contains(content, "kind:") {
				analyzer.AnalyzeKubernetes(ctx, relSlash, content, &out)
			}
		case ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" || ext == ".mjs" || ext == ".go" || ext == ".py":
			analyzer.AnalyzeSourceCode(ctx, relSlash, path, content, &out)
		}
		return nil
	})
	if err != nil {
		return model.Graph{}, fmt.Errorf("walk repository: %w", err)
	}

	return graph.Build(filepath.Base(absRoot), serviceEntities, out, overrides, scannedFiles, time.Since(start)), nil
}
