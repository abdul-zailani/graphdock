package graph

import (
	"fmt"
	"sort"
	"strings"

	"github.com/graphdock/graphdock/internal/model"
)

// ExportBackstageYAML exports entities and high-confidence dependencies as multi-doc Backstage catalog-info.yaml.
// This is strictly one-way migration interoperability — GraphDock never requires YAML input.
func ExportBackstageYAML(g model.Graph, minConfidence float64) string {
	edgesByFrom := make(map[string][]model.Edge)
	for _, e := range g.Edges {
		if e.OverrideAction == model.OverrideSuppressed || e.Confidence < minConfidence {
			continue
		}
		edgesByFrom[e.FromEntityID] = append(edgesByFrom[e.FromEntityID], e)
	}

	entByID := make(map[string]model.Entity, len(g.Entities))
	for _, e := range g.Entities {
		entByID[e.ID] = e
	}

	entities := append([]model.Entity(nil), g.Entities...)
	sort.Slice(entities, func(i, j int) bool {
		return entities[i].ID < entities[j].ID
	})

	var docs []string
	for _, ent := range entities {
		bsKind, specType := mapBackstageKind(ent.Kind)
		if bsKind == "" {
			continue
		}
		owner := ent.OwnerTeam
		if owner == "" {
			owner = "group:default/unknown"
		}
		var b strings.Builder
		b.WriteString("apiVersion: backstage.io/v1alpha1\n")
		fmt.Fprintf(&b, "kind: %s\n", bsKind)
		b.WriteString("metadata:\n")
		fmt.Fprintf(&b, "  name: %s\n", ent.Name)
		b.WriteString("  annotations:\n")
		fmt.Fprintf(&b, "    graphdock.io/source-state: %s\n", ent.SourceState)
		if ent.RepoPath != "" {
			fmt.Fprintf(&b, "    graphdock.io/repo-path: %q\n", ent.RepoPath)
		}

		// Compute simple confidence summary for outgoing edges.
		outgoing := edgesByFrom[ent.ID]
		verified := 0
		for _, ed := range outgoing {
			if ed.IsVerified {
				verified++
			}
		}
		fmt.Fprintf(&b, "    graphdock.io/confidence-summary: \"%d/%d verified\"\n", verified, len(outgoing))

		b.WriteString("spec:\n")
		fmt.Fprintf(&b, "  type: %s\n", specType)
		b.WriteString("  lifecycle: production\n")
		fmt.Fprintf(&b, "  owner: %q\n", owner)

		var providesAPIs, dependsOn []string
		for _, ed := range outgoing {
			target, ok := entByID[ed.ToEntityID]
			if !ok {
				continue
			}
			if ed.RelationType == model.RelExposesAPI && target.Kind == model.KindAPI {
				providesAPIs = append(providesAPIs, "api:default/"+target.Name)
			} else if target.Kind == model.KindService || target.Kind == model.KindDatabase || target.Kind == model.KindQueue || target.Kind == model.KindCloudResource {
				refKind := "component"
				if target.Kind != model.KindService && target.Kind != model.KindLibrary {
					refKind = "resource"
				}
				dependsOn = append(dependsOn, fmt.Sprintf("%s:default/%s", refKind, target.Name))
			}
		}
		sort.Strings(providesAPIs)
		sort.Strings(dependsOn)
		if len(providesAPIs) > 0 && bsKind == "Component" {
			b.WriteString("  providesApis:\n")
			for _, ref := range dedupStrings(providesAPIs) {
				fmt.Fprintf(&b, "    - %s\n", ref)
			}
		}
		if len(dependsOn) > 0 && bsKind == "Component" {
			b.WriteString("  dependsOn:\n")
			for _, ref := range dedupStrings(dependsOn) {
				fmt.Fprintf(&b, "    - %s\n", ref)
			}
		}
		docs = append(docs, strings.TrimRight(b.String(), "\n"))
	}

	return strings.Join(docs, "\n---\n") + "\n"
}

func mapBackstageKind(k model.EntityKind) (bsKind, specType string) {
	switch k {
	case model.KindService:
		return "Component", "service"
	case model.KindLibrary:
		return "Component", "library"
	case model.KindAPI:
		return "API", "openapi"
	case model.KindDatabase:
		return "Resource", "database"
	case model.KindQueue:
		return "Resource", "queue"
	case model.KindCloudResource:
		return "Resource", "cloud-resource"
	default:
		return "", ""
	}
}

func dedupStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := []string{in[0]}
	for _, s := range in[1:] {
		if s != out[len(out)-1] {
			out = append(out, s)
		}
	}
	return out
}
