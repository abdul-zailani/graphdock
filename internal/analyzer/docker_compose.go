package analyzer

import (
	"path/filepath"
	"strings"

	"github.com/graphdock/graphdock/internal/discovery"
	"github.com/graphdock/graphdock/internal/model"
)

const dockerComposeAnalyzerName = "docker_compose"

// AnalyzeDockerCompose parses docker-compose.yml / compose.yaml for explicit depends_on, images, and env refs.
func AnalyzeDockerCompose(ctx *Context, relPath string, content string, out *DiscoveryOutput) {
	lines := strings.Split(content, "\n")
	inServices := false
	servicesIndent := -1
	currentSvc := ""
	svcIndent := -1
	section := ""
	sectionIndent := -1
	composeEntities := map[string]string{} // compose service name -> entity ID

	// First pass: discover service entries and their image kinds (postgres/redis/kafka/etc.).
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := countLeadingSpaces(raw)
		if trimmed == "services:" {
			inServices = true
			servicesIndent = indent
			currentSvc = ""
			continue
		}
		if inServices && indent <= servicesIndent && !strings.HasPrefix(trimmed, "-") {
			inServices = false
			currentSvc = ""
			continue
		}
		if !inServices {
			continue
		}
		if svcIndent == -1 && indent > servicesIndent && strings.HasSuffix(trimmed, ":") {
			svcIndent = indent
		}
		if indent == svcIndent && strings.HasSuffix(trimmed, ":") {
			currentSvc = strings.TrimSuffix(trimmed, ":")
			slug := discovery.Slugify(currentSvc)
			id := "service:" + slug
			if resolved, ok := ctx.ResolveServiceEntity(currentSvc); ok {
				id = resolved
			}
			composeEntities[currentSvc] = id
			continue
		}
		if currentSvc != "" && indent > svcIndent && strings.HasPrefix(trimmed, "image:") {
			img := strings.ToLower(stripYAMLQuotes(strings.TrimPrefix(trimmed, "image:")))
			slug := discovery.Slugify(currentSvc)
			switch {
			case strings.Contains(img, "postgres") || strings.Contains(img, "mysql") || strings.Contains(img, "mongo"):
				id := "database:" + slug
				composeEntities[currentSvc] = id
				out.AddEntity(model.Entity{ID: id, Kind: model.KindDatabase, Name: slug, RepoPath: filepath.ToSlash(relPath), Metadata: map[string]any{"image": img}})
			case strings.Contains(img, "redis"):
				id := "database:" + slug
				composeEntities[currentSvc] = id
				out.AddEntity(model.Entity{ID: id, Kind: model.KindDatabase, Name: slug, RepoPath: filepath.ToSlash(relPath), Metadata: map[string]any{"image": img}})
			case strings.Contains(img, "kafka") || strings.Contains(img, "rabbitmq") || strings.Contains(img, "nats") || strings.Contains(img, "redpanda"):
				id := "queue:" + slug
				composeEntities[currentSvc] = id
				out.AddEntity(model.Entity{ID: id, Kind: model.KindQueue, Name: slug, RepoPath: filepath.ToSlash(relPath), Metadata: map[string]any{"image": img}})
			}
		}
	}

	// Second pass: emit depends_on (confidence 0.96) and environment URL/service refs (confidence 0.65).
	inServices = false
	servicesIndent = -1
	currentSvc = ""
	svcIndent = -1
	section = ""
	sectionIndent = -1

	for i, raw := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := countLeadingSpaces(raw)
		if trimmed == "services:" {
			inServices = true
			servicesIndent = indent
			currentSvc = ""
			section = ""
			continue
		}
		if inServices && indent <= servicesIndent && !strings.HasPrefix(trimmed, "-") {
			inServices = false
			currentSvc = ""
			section = ""
			continue
		}
		if !inServices {
			continue
		}
		if svcIndent == -1 && indent > servicesIndent && strings.HasSuffix(trimmed, ":") {
			svcIndent = indent
		}
		if indent == svcIndent && strings.HasSuffix(trimmed, ":") {
			currentSvc = strings.TrimSuffix(trimmed, ":")
			section = ""
			continue
		}
		if currentSvc == "" {
			continue
		}
		fromID := composeEntities[currentSvc]
		if fromID == "" {
			continue
		}

		if indent == svcIndent+2 || (section != "" && indent <= sectionIndent) {
			if strings.HasPrefix(trimmed, "depends_on:") {
				section = "depends_on"
				sectionIndent = indent
				continue
			} else if strings.HasPrefix(trimmed, "environment:") {
				section = "environment"
				sectionIndent = indent
				continue
			} else if strings.HasSuffix(trimmed, ":") {
				section = ""
			}
		}

		if section == "depends_on" && indent > sectionIndent {
			var target string
			if strings.HasPrefix(trimmed, "-") {
				target = stripYAMLQuotes(strings.TrimPrefix(trimmed, "-"))
			} else if indent == sectionIndent+2 && strings.HasSuffix(trimmed, ":") {
				target = strings.TrimSuffix(trimmed, ":")
			}
			if target == "" {
				continue
			}
			toID, ok := composeEntities[target]
			if !ok {
				if resolved, rok := ctx.ResolveServiceEntity(target); rok {
					toID = resolved
				} else {
					toID = "service:" + discovery.Slugify(target)
				}
			}
			rel := model.RelDependsOn
			if strings.HasPrefix(toID, "database:") {
				rel = model.RelWritesDB
			} else if strings.HasPrefix(toID, "queue:") {
				rel = model.RelPublishesTopic
			}
			out.AddEdge(fromID, toID, rel, 0.96, model.Evidence{
				FilePath:     filepath.ToSlash(relPath),
				LineStart:    lineNo,
				LineEnd:      lineNo,
				Snippet:      trimmed,
				AnalyzerName: dockerComposeAnalyzerName,
			})
		}

		if section == "environment" && indent > sectionIndent {
			entry := strings.TrimPrefix(trimmed, "- ")
			var key, val string
			if k, v, ok := strings.Cut(entry, "="); ok {
				key, val = strings.TrimSpace(k), stripYAMLQuotes(v)
			} else if k, v, ok := strings.Cut(entry, ":"); ok {
				key, val = strings.TrimSpace(k), stripYAMLQuotes(v)
			}
			if key == "" {
				continue
			}
			// Check for internal URL targeting another compose service
			for targetName, targetID := range composeEntities {
				if targetName == currentSvc {
					continue
				}
				if strings.Contains(strings.ToLower(val), "://"+strings.ToLower(targetName)) {
					rel := model.RelCallsHTTP
					if strings.HasPrefix(targetID, "database:") {
						rel = model.RelWritesDB
					} else if strings.HasPrefix(targetID, "queue:") {
						rel = model.RelPublishesTopic
					}
					out.AddEdge(fromID, targetID, rel, 0.80, model.Evidence{
						FilePath:     filepath.ToSlash(relPath),
						LineStart:    lineNo,
						LineEnd:      lineNo,
						Snippet:      trimmed,
						AnalyzerName: dockerComposeAnalyzerName,
					})
				}
			}
		}
	}
}
