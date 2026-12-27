package analyzer

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/graphdock/graphdock/internal/discovery"
	"github.com/graphdock/graphdock/internal/model"
)

const k8sAnalyzerName = "kubernetes_manifest"

var (
	k8sURLHostRe = regexp.MustCompile(`https?://([a-z0-9-]+)(?:\.[a-z0-9-]+)*(?::\d+)?`)
	k8sGRPCHostRe = regexp.MustCompile(`^([a-z0-9-]+)(?:\.[a-z0-9-]+)*:(?:50051|9090|8443)`)
)

// AnalyzeKubernetes extracts service-to-service and infra dependencies from K8s YAML manifests.
func AnalyzeKubernetes(ctx *Context, relPath string, content string, out *DiscoveryOutput) {
	docs := strings.Split(content, "\n---")
	lineOffset := 0

	for _, doc := range docs {
		lines := strings.Split(doc, "\n")
		isK8s := strings.Contains(doc, "apiVersion:") && strings.Contains(doc, "kind:")
		if !isK8s {
			lineOffset += len(lines)
			continue
		}

		kind := ""
		metaName := ""
		inMeta := false
		metaIndent := -1
		for _, raw := range lines {
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			indent := countLeadingSpaces(raw)
			if indent == 0 && strings.HasPrefix(trimmed, "kind:") {
				kind = stripYAMLQuotes(strings.TrimPrefix(trimmed, "kind:"))
			}
			if indent == 0 && trimmed == "metadata:" {
				inMeta = true
				metaIndent = indent
				continue
			}
			if inMeta && indent <= metaIndent {
				inMeta = false
			}
			if inMeta && strings.HasPrefix(trimmed, "name:") && metaName == "" {
				metaName = stripYAMLQuotes(strings.TrimPrefix(trimmed, "name:"))
			}
		}

		if kind != "Deployment" && kind != "StatefulSet" && kind != "ConfigMap" {
			lineOffset += len(lines)
			continue
		}

		cleanName := strings.TrimSuffix(discovery.Slugify(metaName), "-config")
		fromID, ok := ctx.ResolveServiceEntity(cleanName)
		if !ok {
			fromID = "service:" + cleanName
		}

		for idx, raw := range lines {
			lineNo := lineOffset + idx + 1
			trimmed := strings.TrimSpace(raw)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}

			// Parse env var values or ConfigMap entries.
			k, v, hasKV := "", "", false
			if strings.HasPrefix(trimmed, "value:") {
				v = stripYAMLQuotes(strings.TrimPrefix(trimmed, "value:"))
				hasKV = true
				if idx > 0 {
					prev := strings.TrimSpace(lines[idx-1])
					if strings.HasPrefix(prev, "- name:") {
						k = stripYAMLQuotes(strings.TrimPrefix(prev, "- name:"))
					} else if strings.HasPrefix(prev, "name:") {
						k = stripYAMLQuotes(strings.TrimPrefix(prev, "name:"))
					}
				}
			} else if kind == "ConfigMap" && strings.Contains(trimmed, ":") && countLeadingSpaces(raw) >= 2 {
				left, right, ok := strings.Cut(trimmed, ":")
				if ok && strings.TrimSpace(right) != "" {
					k = strings.TrimSpace(left)
					v = stripYAMLQuotes(right)
					hasKV = true
				}
			}

			if !hasKV {
				continue
			}

			// Explicit HTTP URL in manifest
			for _, m := range k8sURLHostRe.FindAllStringSubmatch(strings.ToLower(v), -1) {
				host := m[1]
				if targetID, rok := ctx.ResolveServiceEntity(host); rok && targetID != fromID {
					out.AddEdge(fromID, targetID, model.RelCallsHTTP, 0.92, model.Evidence{
						FilePath:     filepath.ToSlash(relPath),
						LineStart:    lineNo,
						LineEnd:      lineNo,
						Snippet:      k + "=" + v,
						AnalyzerName: k8sAnalyzerName,
					})
				}
			}

			// gRPC target host:port in manifest
			if m := k8sGRPCHostRe.FindStringSubmatch(strings.ToLower(v)); len(m) == 2 {
				if targetID, rok := ctx.ResolveServiceEntity(m[1]); rok && targetID != fromID {
					out.AddEdge(fromID, targetID, model.RelCallsGRPC, 0.92, model.Evidence{
						FilePath:     filepath.ToSlash(relPath),
						LineStart:    lineNo,
						LineEnd:      lineNo,
						Snippet:      k + "=" + v,
						AnalyzerName: k8sAnalyzerName,
					})
				}
			}

			// Infra references
			if infraID, infraKind, infraName, rel, iok := InferInfraEntity(k, v); iok {
				out.AddEntity(model.Entity{
					ID:       infraID,
					Kind:     infraKind,
					Name:     infraName,
					RepoPath: filepath.ToSlash(relPath),
					Metadata: map[string]any{"source": "kubernetes"},
				})
				out.AddEdge(fromID, infraID, rel, 0.90, model.Evidence{
					FilePath:     filepath.ToSlash(relPath),
					LineStart:    lineNo,
					LineEnd:      lineNo,
					Snippet:      k + "=" + v,
					AnalyzerName: k8sAnalyzerName,
				})
			}
		}
		lineOffset += len(lines)
	}
}
