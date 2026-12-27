package analyzer

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/graphdock/graphdock/internal/discovery"
	"github.com/graphdock/graphdock/internal/model"
)

var (
	envRefRe         = regexp.MustCompile(`\b([A-Z][A-Z0-9_]{2,}(?:_URL|_HOST|_ADDR|_ENDPOINT|_API_BASE|_DSN|_BROKERS|_TOPIC))\b`)
	httpCallURLRe    = regexp.MustCompile(`https?://([a-zA-Z0-9-]+)(?:\.[a-zA-Z0-9-]+)*(?::\d+)?`)
	grpcDialRe       = regexp.MustCompile(`(?:grpc\.NewClient|grpc\.Dial|insecure_channel)\s*\(\s*["']([a-zA-Z0-9.-]+):(\d+)`)
	externalDomainRe = regexp.MustCompile(`https://api\.(stripe|twilio|sendgrid|slack|github|openai)\.com`)
)

// AnalyzeSourceCode scans TS/JS, Go, and Python source files for HTTP/gRPC calls, env vars, and external APIs.
func AnalyzeSourceCode(ctx *Context, relPath, absPath, content string, out *DiscoveryOutput) {
	ownerSvc := discovery.FindOwningService(ctx.Services, absPath)
	if ownerSvc == nil {
		return
	}
	fromID := ownerSvc.Entity.ID
	ext := strings.ToLower(filepath.Ext(relPath))
	analyzerName := "source_" + strings.TrimPrefix(ext, ".")
	switch ext {
	case ".ts", ".tsx", ".js", ".jsx", ".mjs":
		analyzerName = "source_ts_js"
	case ".go":
		analyzerName = "source_go"
	case ".py":
		analyzerName = "source_python"
	default:
		return
	}

	lines := strings.Split(content, "\n")
	for i, raw := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "*") {
			continue
		}

		// 1. Explicit gRPC dial/channel calls (confidence 0.85)
		for _, m := range grpcDialRe.FindAllStringSubmatch(trimmed, -1) {
			host := strings.Split(m[1], ".")[0]
			if targetID, ok := ctx.ResolveServiceEntity(host); ok && targetID != fromID {
				out.AddEdge(fromID, targetID, model.RelCallsGRPC, 0.85, model.Evidence{
					FilePath:     filepath.ToSlash(relPath),
					LineStart:    lineNo,
					LineEnd:      lineNo,
					Snippet:      trimmed,
					AnalyzerName: analyzerName,
				})
			}
		}

		// 2. Direct internal HTTP URLs in code (confidence 0.78)
		for _, m := range httpCallURLRe.FindAllStringSubmatch(trimmed, -1) {
			host := strings.ToLower(m[1])
			if host == "localhost" || host == "127" || host == "example" {
				continue
			}
			if targetID, ok := ctx.ResolveServiceEntity(host); ok && targetID != fromID {
				out.AddEdge(fromID, targetID, model.RelCallsHTTP, 0.78, model.Evidence{
					FilePath:     filepath.ToSlash(relPath),
					LineStart:    lineNo,
					LineEnd:      lineNo,
					Snippet:      trimmed,
					AnalyzerName: analyzerName,
				})
			}
		}

		// 3. Well-known external SaaS APIs (confidence 0.88)
		for _, m := range externalDomainRe.FindAllStringSubmatch(strings.ToLower(trimmed), -1) {
			vendor := m[1]
			extID := "external_api:" + vendor + "-api"
			out.AddEntity(model.Entity{
				ID:       extID,
				Kind:     model.KindExternalAPI,
				Name:     vendor + "-api",
				Metadata: map[string]any{"vendor": vendor},
			})
			out.AddEdge(fromID, extID, model.RelCallsHTTP, 0.88, model.Evidence{
				FilePath:     filepath.ToSlash(relPath),
				LineStart:    lineNo,
				LineEnd:      lineNo,
				Snippet:      trimmed,
				AnalyzerName: analyzerName,
			})
		}

		// 4. Heuristic env var references (confidence 0.60 for service URLs, 0.72 for DB/queue DSNs)
		for _, m := range envRefRe.FindAllStringSubmatch(trimmed, -1) {
			envKey := m[1]
			if infraID, infraKind, infraName, rel, ok := InferInfraEntity(envKey, ""); ok {
				out.AddEntity(model.Entity{
					ID:       infraID,
					Kind:     infraKind,
					Name:     infraName,
					Metadata: map[string]any{"inferred_from_env": envKey},
				})
				out.AddEdge(fromID, infraID, rel, 0.72, model.Evidence{
					FilePath:     filepath.ToSlash(relPath),
					LineStart:    lineNo,
					LineEnd:      lineNo,
					Snippet:      trimmed,
					AnalyzerName: analyzerName,
				})
				continue
			}

			// Strip suffix and check if prefix matches a discovered service
			prefix := envKey
			for _, suf := range []string{"_SERVICE_URL", "_API_BASE", "_API_URL", "_GRPC_ADDR", "_BASE_URL", "_ENDPOINT", "_HOST", "_URL", "_ADDR"} {
				if strings.HasSuffix(prefix, suf) {
					prefix = strings.TrimSuffix(prefix, suf)
					break
				}
			}
			if targetID, ok := ctx.ResolveServiceEntity(prefix); ok && targetID != fromID {
				rel := model.RelCallsHTTP
				if strings.Contains(envKey, "GRPC") || strings.Contains(envKey, "ADDR") {
					rel = model.RelCallsGRPC
				}
				out.AddEdge(fromID, targetID, rel, 0.60, model.Evidence{
					FilePath:     filepath.ToSlash(relPath),
					LineStart:    lineNo,
					LineEnd:      lineNo,
					Snippet:      trimmed,
					AnalyzerName: analyzerName,
				})
			}
		}
	}
}
