package analyzer

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/graphdock/graphdock/internal/discovery"
	"github.com/graphdock/graphdock/internal/model"
)

const terraformAnalyzerName = "terraform"

var tfResourceRe = regexp.MustCompile(`^resource\s+"([^"]+)"\s+"([^"]+)"`)

// AnalyzeTerraform discovers cloud resources (RDS, ElastiCache, SQS, Kafka, S3) and links them to services.
func AnalyzeTerraform(ctx *Context, relPath string, content string, out *DiscoveryOutput) {
	lines := strings.Split(content, "\n")
	for i, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		m := tfResourceRe.FindStringSubmatch(trimmed)
		if len(m) != 3 {
			continue
		}
		resType, resName := m[1], discovery.Slugify(m[2])
		kind := model.KindCloudResource
		rel := model.RelProvisionsInfra

		switch {
		case strings.Contains(resType, "rds") || strings.Contains(resType, "db_instance") || strings.Contains(resType, "sql_database") || strings.Contains(resType, "elasticache") || strings.Contains(resType, "dynamodb"):
			kind = model.KindDatabase
			rel = model.RelWritesDB
		case strings.Contains(resType, "sqs_queue") || strings.Contains(resType, "sns_topic") || strings.Contains(resType, "kafka") || strings.Contains(resType, "pubsub_topic"):
			kind = model.KindQueue
			rel = model.RelPublishesTopic
		case strings.Contains(resType, "s3_bucket") || strings.Contains(resType, "storage_bucket"):
			kind = model.KindCloudResource
			rel = model.RelProvisionsInfra
		default:
			continue
		}

		infraID := string(kind) + ":" + resName
		out.AddEntity(model.Entity{
			ID:       infraID,
			Kind:     kind,
			Name:     resName,
			RepoPath: filepath.ToSlash(relPath),
			Metadata: map[string]any{"terraform_type": resType},
		})

		// Match owning service by resource name prefix (e.g., orders_db -> orders-service).
		for _, svc := range ctx.Services {
			base := strings.TrimSuffix(strings.TrimSuffix(svc.Entity.Name, "-service"), "-api")
			if base != "" && (strings.HasPrefix(resName, base+"-") || resName == base || strings.HasPrefix(resName, svc.Entity.Name)) {
				out.AddEdge(svc.Entity.ID, infraID, rel, 0.94, model.Evidence{
					FilePath:     filepath.ToSlash(relPath),
					LineStart:    i + 1,
					LineEnd:      i + 1,
					Snippet:      trimmed,
					AnalyzerName: terraformAnalyzerName,
				})
			}
		}
	}
}
