package graph

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/graphdock/graphdock/internal/analyzer"
	"github.com/graphdock/graphdock/internal/model"
)

// SchemaVersion identifies the GraphDock metadata snapshot format.
const SchemaVersion = "1.0.0"

// LoadOverrides parses an optional JSON overrides file.
func LoadOverrides(path string) (*model.OverridesFile, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read overrides file: %w", err)
	}
	var ov model.OverridesFile
	if err := json.Unmarshal(data, &ov); err != nil {
		return nil, fmt.Errorf("parse overrides file: %w", err)
	}
	return &ov, nil
}

// Build deduplicates raw entities/edges, merges non-destructive overrides, and sorts deterministically.
func Build(rootName string, services []model.Entity, raw analyzer.DiscoveryOutput, overrides *model.OverridesFile, scannedFiles int, duration time.Duration) model.Graph {
	entityMap := make(map[string]model.Entity, len(services)+len(raw.Entities))
	for _, s := range services {
		entityMap[s.ID] = cloneEntity(s)
	}
	for _, e := range raw.Entities {
		if existing, ok := entityMap[e.ID]; ok {
			if existing.OwnerTeam == "" && e.OwnerTeam != "" {
				existing.OwnerTeam = e.OwnerTeam
			}
			if existing.RuntimeLang == "" && e.RuntimeLang != "" {
				existing.RuntimeLang = e.RuntimeLang
			}
			if existing.RepoPath == "" && e.RepoPath != "" {
				existing.RepoPath = e.RepoPath
			}
			for k, v := range e.Metadata {
				if _, exists := existing.Metadata[k]; !exists {
					existing.Metadata[k] = v
				}
			}
			entityMap[e.ID] = existing
			continue
		}
		entityMap[e.ID] = cloneEntity(e)
	}

	// Deduplicate edges by (from, relation, to), retaining highest confidence and union of evidence.
	edgeMap := make(map[string]*model.Edge, len(raw.Edges))
	evSeen := make(map[string]map[string]bool)
	analyzerHits := make(map[string]int)

	for _, e := range raw.Edges {
		if e.FromEntityID == e.ToEntityID {
			continue
		}
		// Ensure placeholder entities exist for referenced IDs not emitted explicitly.
		ensurePlaceholder(entityMap, e.FromEntityID)
		ensurePlaceholder(entityMap, e.ToEntityID)

		key := fmt.Sprintf("%s|%s|%s", e.FromEntityID, e.RelationType, e.ToEntityID)
		existing, ok := edgeMap[key]
		if !ok {
			cp := e
			cp.ID = key
			cp.Evidence = nil
			existing = &cp
			edgeMap[key] = existing
			evSeen[key] = make(map[string]bool)
		} else if e.Confidence > existing.Confidence {
			existing.Confidence = e.Confidence
		}
		if existing.Confidence >= 0.90 {
			existing.IsVerified = true
		}

		for _, ev := range e.Evidence {
			evKey := fmt.Sprintf("%s:%d:%s", ev.FilePath, ev.LineStart, ev.AnalyzerName)
			if !evSeen[key][evKey] {
				evSeen[key][evKey] = true
				existing.Evidence = append(existing.Evidence, ev)
				analyzerHits[ev.AnalyzerName]++
			}
		}
	}

	// Merge non-destructive human overrides without altering scan provenance.
	if overrides != nil {
		for _, eo := range overrides.Entities {
			ent, ok := entityMap[eo.EntityID]
			if !ok {
				continue
			}
			if eo.OwnerTeam != "" {
				ent.OwnerTeam = eo.OwnerTeam
			}
			if eo.Kind != "" {
				ent.Kind = eo.Kind
			}
			if len(eo.Metadata) > 0 {
				if ent.Metadata == nil {
					ent.Metadata = map[string]any{}
				}
				for k, v := range eo.Metadata {
					ent.Metadata[k] = v
				}
			}
			ent.SourceState = model.SourceOverridden
			entityMap[eo.EntityID] = ent
		}

		for _, edO := range overrides.Edges {
			key := fmt.Sprintf("%s|%s|%s", edO.FromEntityID, edO.RelationType, edO.ToEntityID)
			existing, ok := edgeMap[key]
			if !ok {
				if edO.OverrideAction == model.OverridePinned {
					ensurePlaceholder(entityMap, edO.FromEntityID)
					ensurePlaceholder(entityMap, edO.ToEntityID)
					edgeMap[key] = &model.Edge{
						ID:             key,
						FromEntityID:   edO.FromEntityID,
						ToEntityID:     edO.ToEntityID,
						RelationType:   edO.RelationType,
						Confidence:     1.0,
						IsVerified:     true,
						OverrideAction: model.OverridePinned,
						Evidence: []model.Evidence{{
							FilePath:     "overrides.json",
							LineStart:    1,
							LineEnd:      1,
							Snippet:      firstNonEmpty(edO.Note, "pinned by human override"),
							AnalyzerName: "human_override",
						}},
					}
				}
				continue
			}
			existing.OverrideAction = edO.OverrideAction
			if edO.OverrideAction == model.OverridePinned {
				existing.IsVerified = true
				if existing.Confidence < 1.0 {
					existing.Confidence = 1.0
				}
			}
		}
	}

	entities := make([]model.Entity, 0, len(entityMap))
	serviceCount, orphanCount := 0, 0
	for _, e := range entityMap {
		entities = append(entities, e)
		if e.Kind == model.KindService {
			serviceCount++
			if e.OwnerTeam == "" {
				orphanCount++
			}
		}
	}
	sort.Slice(entities, func(i, j int) bool {
		return entities[i].ID < entities[j].ID
	})

	edges := make([]model.Edge, 0, len(edgeMap))
	verifiedCount := 0
	for _, e := range edgeMap {
		sort.Slice(e.Evidence, func(i, j int) bool {
			if e.Evidence[i].FilePath != e.Evidence[j].FilePath {
				return e.Evidence[i].FilePath < e.Evidence[j].FilePath
			}
			return e.Evidence[i].LineStart < e.Evidence[j].LineStart
		})
		if e.IsVerified && e.OverrideAction != model.OverrideSuppressed {
			verifiedCount++
		}
		edges = append(edges, *e)
	}
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].ID < edges[j].ID
	})

	return model.Graph{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   time.Now().UTC(),
		RootName:      rootName,
		Entities:      entities,
		Edges:         edges,
		Stats: model.ScanStats{
			ScannedFiles:     scannedFiles,
			ServiceCount:     serviceCount,
			EntityCount:      len(entities),
			EdgeCount:        len(edges),
			VerifiedEdges:    verifiedCount,
			OrphanServices:   orphanCount,
			AnalyzerEdgeHits: analyzerHits,
			DurationMs:       duration.Milliseconds(),
		},
	}
}

func cloneEntity(e model.Entity) model.Entity {
	cp := e
	cp.Metadata = make(map[string]any, len(e.Metadata))
	for k, v := range e.Metadata {
		cp.Metadata[k] = v
	}
	if cp.SourceState == "" {
		cp.SourceState = model.SourceDiscovered
	}
	return cp
}

func ensurePlaceholder(m map[string]model.Entity, id string) {
	if _, ok := m[id]; ok {
		return
	}
	kind := model.KindService
	name := id
	if k, n, found := cutColon(id); found {
		kind = model.EntityKind(k)
		name = n
	}
	m[id] = model.Entity{
		ID:          id,
		Kind:        kind,
		Name:        name,
		Metadata:    map[string]any{"placeholder": true},
		SourceState: model.SourceDiscovered,
	}
}

func cutColon(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return s[:i], s[i+1:], true
		}
	}
	return "", s, false
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
