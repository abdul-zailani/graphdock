package analyzer

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/graphdock/graphdock/internal/discovery"
	"github.com/graphdock/graphdock/internal/model"
)

const (
	openAPIAnalyzerName = "openapi"
	protoAnalyzerName   = "protobuf_grpc"
)

var (
	protoServiceRe = regexp.MustCompile(`^\s*service\s+([A-Za-z0-9_]+)`)
	protoImportRe  = regexp.MustCompile(`^\s*import\s+"([^"]+)"`)
	openAPITitleRe = regexp.MustCompile(`^\s*title:\s*["']?([^"'\n]+)["']?`)
)

// AnalyzeOpenAPI detects exposed API specs and links them to their owning service.
func AnalyzeOpenAPI(ctx *Context, relPath, absPath, content string, out *DiscoveryOutput) {
	if !strings.Contains(content, "openapi:") && !strings.Contains(content, "swagger:") {
		return
	}
	lines := strings.Split(content, "\n")
	title := ""
	titleLine := 1
	for i, line := range lines {
		if m := openAPITitleRe.FindStringSubmatch(line); len(m) == 2 {
			title = strings.TrimSpace(m[1])
			titleLine = i + 1
			break
		}
	}
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(relPath), filepath.Ext(relPath))
	}
	apiSlug := discovery.Slugify(title)
	apiID := "api:" + apiSlug
	out.AddEntity(model.Entity{
		ID:       apiID,
		Kind:     model.KindAPI,
		Name:     apiSlug,
		RepoPath: filepath.ToSlash(relPath),
		Metadata: map[string]any{"spec_type": "openapi", "title": title},
	})

	if ownerSvc := discovery.FindOwningService(ctx.Services, absPath); ownerSvc != nil {
		out.AddEdge(ownerSvc.Entity.ID, apiID, model.RelExposesAPI, 0.98, model.Evidence{
			FilePath:     filepath.ToSlash(relPath),
			LineStart:    titleLine,
			LineEnd:      titleLine,
			Snippet:      strings.TrimSpace(lines[titleLine-1]),
			AnalyzerName: openAPIAnalyzerName,
		})
	} else {
		// Try resolving from filename/title if spec lives under /contracts or /api
		for _, svc := range ctx.Services {
			base := strings.TrimSuffix(strings.TrimSuffix(svc.Entity.Name, "-service"), "-api")
			if base != "" && strings.Contains(apiSlug, base) {
				out.AddEdge(svc.Entity.ID, apiID, model.RelExposesAPI, 0.95, model.Evidence{
					FilePath:     filepath.ToSlash(relPath),
					LineStart:    titleLine,
					LineEnd:      titleLine,
					Snippet:      strings.TrimSpace(lines[titleLine-1]),
					AnalyzerName: openAPIAnalyzerName,
				})
				break
			}
		}
	}
}

// AnalyzeProto detects gRPC service contracts and cross-service proto imports.
func AnalyzeProto(ctx *Context, relPath, absPath, content string, out *DiscoveryOutput) {
	lines := strings.Split(content, "\n")
	ownerSvc := discovery.FindOwningService(ctx.Services, absPath)
	ownerID := ""
	if ownerSvc != nil {
		ownerID = ownerSvc.Entity.ID
	}

	for i, line := range lines {
		if m := protoServiceRe.FindStringSubmatch(line); len(m) == 2 {
			slug := discovery.Slugify(m[1])
			apiID := "api:" + slug
			out.AddEntity(model.Entity{
				ID:       apiID,
				Kind:     model.KindAPI,
				Name:     slug,
				RepoPath: filepath.ToSlash(relPath),
				Metadata: map[string]any{"spec_type": "grpc"},
			})
			if ownerID != "" {
				out.AddEdge(ownerID, apiID, model.RelExposesAPI, 0.98, model.Evidence{
					FilePath:     filepath.ToSlash(relPath),
					LineStart:    i + 1,
					LineEnd:      i + 1,
					Snippet:      strings.TrimSpace(line),
					AnalyzerName: protoAnalyzerName,
				})
			} else {
				for _, svc := range ctx.Services {
					base := strings.TrimSuffix(strings.TrimSuffix(svc.Entity.Name, "-service"), "-api")
					if base != "" && strings.Contains(slug, base) {
						out.AddEdge(svc.Entity.ID, apiID, model.RelExposesAPI, 0.95, model.Evidence{
							FilePath:     filepath.ToSlash(relPath),
							LineStart:    i + 1,
							LineEnd:      i + 1,
							Snippet:      strings.TrimSpace(line),
							AnalyzerName: protoAnalyzerName,
						})
						break
					}
				}
			}
		}

		if ownerID != "" {
			if m := protoImportRe.FindStringSubmatch(line); len(m) == 2 {
				imp := m[1]
				if strings.HasPrefix(imp, "google/") {
					continue
				}
				baseName := strings.TrimSuffix(filepath.Base(imp), ".proto")
				if targetID, ok := ctx.ResolveServiceEntity(baseName); ok && targetID != ownerID {
					out.AddEdge(ownerID, targetID, model.RelCallsGRPC, 0.95, model.Evidence{
						FilePath:     filepath.ToSlash(relPath),
						LineStart:    i + 1,
						LineEnd:      i + 1,
						Snippet:      strings.TrimSpace(line),
						AnalyzerName: protoAnalyzerName,
					})
				}
			}
		}
	}
}
