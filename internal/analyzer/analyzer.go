package analyzer

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/graphdock/graphdock/internal/discovery"
	"github.com/graphdock/graphdock/internal/model"
)

var (
	dsnSecretRe    = regexp.MustCompile(`(?i)(://[^:/\s@]+:)[^@\s/]+(@)`)
	kvSecretRe     = regexp.MustCompile(`(?i)((?:password|passwd|secret|token|api[_-]?key)\s*[=:]\s*["']?)([^\s"',&}]+)`)
	bearerSecretRe = regexp.MustCompile(`(?i)(bearer\s+)[a-zA-Z0-9._\-]+`)
)

// RedactSecrets masks credentials in URLs, headers, and key-value assignments.
func RedactSecrets(s string) string {
	s = dsnSecretRe.ReplaceAllString(s, "${1}***${2}")
	s = kvSecretRe.ReplaceAllString(s, "${1}***")
	s = bearerSecretRe.ReplaceAllString(s, "${1}***")
	return s
}

// DiscoveryOutput collects raw entities and edges emitted by analyzers.
type DiscoveryOutput struct {
	Entities []model.Entity
	Edges    []model.Edge
}

// AddEntity records an entity if not empty.
func (o *DiscoveryOutput) AddEntity(e model.Entity) {
	if e.ID == "" {
		return
	}
	if e.SourceState == "" {
		e.SourceState = model.SourceDiscovered
	}
	if e.Metadata == nil {
		e.Metadata = map[string]any{}
	}
	o.Entities = append(o.Entities, e)
}

// AddEdge records a directional typed edge with confidence and evidence.
func (o *DiscoveryOutput) AddEdge(from, to string, rel model.RelationType, confidence float64, ev model.Evidence) {
	if from == "" || to == "" || from == to {
		return
	}
	ev.Snippet = clipSnippet(ev.Snippet, 140)
	o.Edges = append(o.Edges, model.Edge{
		ID:             fmt.Sprintf("%s|%s|%s", from, rel, to),
		FromEntityID:   from,
		ToEntityID:     to,
		RelationType:   rel,
		Confidence:     confidence,
		IsVerified:     confidence >= 0.90,
		OverrideAction: model.OverrideNone,
		Evidence:       []model.Evidence{ev},
	})
}

// Context provides shared lookup tables to every analyzer.
type Context struct {
	Root         string
	Services     []discovery.ServiceInfo
	ServiceNames map[string]string // slug -> entity ID
	Owners       []discovery.CodeOwnerRule
}

// NewContext indexes discovered services for fast resolution.
func NewContext(root string, services []discovery.ServiceInfo, owners []discovery.CodeOwnerRule) *Context {
	names := make(map[string]string, len(services)*2)
	for _, s := range services {
		names[s.Entity.Name] = s.Entity.ID
		// Also register simplified name without "-service" / "-api" suffixes for heuristic matching.
		base := strings.TrimSuffix(s.Entity.Name, "-service")
		base = strings.TrimSuffix(base, "-svc")
		if base != "" && base != s.Entity.Name {
			if _, exists := names[base]; !exists {
				names[base] = s.Entity.ID
			}
		}
	}
	return &Context{
		Root:         root,
		Services:     services,
		ServiceNames: names,
		Owners:       owners,
	}
}

// ResolveServiceEntity tries to match a raw identifier (hostname, env key, compose name) to a discovered service ID.
func (c *Context) ResolveServiceEntity(raw string) (string, bool) {
	slug := discovery.Slugify(raw)
	if slug == "" {
		return "", false
	}
	if id, ok := c.ServiceNames[slug]; ok {
		return id, true
	}
	trimmed := strings.TrimSuffix(strings.TrimSuffix(slug, "-service"), "-svc")
	if id, ok := c.ServiceNames[trimmed]; ok {
		return id, true
	}
	trimmedAPI := strings.TrimSuffix(trimmed, "-api")
	if len(trimmedAPI) >= 3 {
		if id, ok := c.ServiceNames[trimmedAPI]; ok {
			return id, true
		}
	}
	return "", false
}

// InferInfraFromEnv checks if an env var name/value points to a database, queue, or internal service.
func InferInfraEntity(key, val string) (id string, kind model.EntityKind, name string, rel model.RelationType, ok bool) {
	k := strings.ToUpper(key)
	v := strings.ToLower(val)

	switch {
	case strings.Contains(v, "postgres://") || strings.Contains(v, "postgresql://") || strings.Contains(k, "POSTGRES") || (strings.HasSuffix(k, "_DB_URL") || k == "DATABASE_URL"):
		name = extractInfraName(k, "postgres")
		return "database:" + name, model.KindDatabase, name, model.RelWritesDB, true
	case strings.Contains(v, "redis://") || strings.Contains(k, "REDIS_URL") || strings.Contains(k, "REDIS_HOST"):
		name = extractInfraName(k, "redis")
		return "database:" + name, model.KindDatabase, name, model.RelReadsDB, true
	case strings.Contains(k, "KAFKA_BROKER") || strings.Contains(k, "KAFKA_TOPIC") || strings.Contains(v, "kafka://"):
		name = extractInfraName(k, "kafka")
		return "queue:" + name, model.KindQueue, name, model.RelPublishesTopic, true
	case strings.Contains(k, "AMQP") || strings.Contains(k, "RABBITMQ") || strings.Contains(v, "amqp://"):
		name = extractInfraName(k, "rabbitmq")
		return "queue:" + name, model.KindQueue, name, model.RelPublishesTopic, true
	}
	return "", "", "", "", false
}

func extractInfraName(envKey, fallback string) string {
	// e.g. ORDERS_DATABASE_URL -> orders-db, PAYMENTS_REDIS_URL -> payments-redis
	k := strings.ToLower(envKey)
	for _, suf := range []string{"_database_url", "_db_url", "_postgres_url", "_redis_url", "_redis_host", "_kafka_brokers", "_kafka_topic", "_amqp_url"} {
		if strings.HasSuffix(k, suf) {
			prefix := strings.TrimSuffix(k, suf)
			prefix = discovery.Slugify(prefix)
			if prefix != "" {
				return prefix + "-" + fallback
			}
		}
	}
	return fallback
}

func clipSnippet(s string, maxLen int) string {
	s = RedactSecrets(strings.TrimSpace(s))
	if len(s) > maxLen {
		return s[:maxLen-3] + "..."
	}
	return s
}

func countLeadingSpaces(s string) int {
	n := 0
	for _, ch := range s {
		if ch == ' ' {
			n++
		} else if ch == '\t' {
			n += 2
		} else {
			break
		}
	}
	return n
}

func stripYAMLQuotes(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"'`)
	return strings.TrimSpace(s)
}
