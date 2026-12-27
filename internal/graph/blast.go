package graph

import (
	"fmt"
	"sort"
	"strings"

	"github.com/graphdock/graphdock/internal/model"
)

const (
	// DefaultMaxDepth caps blast-radius traversal depth unless overridden.
	DefaultMaxDepth = 3
	// HardMaxDepth prevents runaway fan-out in dense graphs.
	HardMaxDepth = 6
	// PRCommentMarker lets the GitHub bot update a single sticky comment instead of spamming.
	PRCommentMarker = "<!-- graphdock-blast-radius -->"
)

// BlastOptions configures blast-radius traversal filtering.
type BlastOptions struct {
	Direction     string // downstream | upstream | both
	MinConfidence float64
	VerifiedOnly  bool
	MaxDepth      int
}

// ComputeBlastRadius performs cycle-safe BFS traversal from targetID.
func ComputeBlastRadius(g model.Graph, targetID string, opts BlastOptions) (model.BlastRadiusReport, error) {
	entByID := make(map[string]model.Entity, len(g.Entities))
	for _, e := range g.Entities {
		entByID[e.ID] = e
	}

	// Allow lookup by bare service name if full "kind:name" ID is not passed.
	target, ok := entByID[targetID]
	if !ok {
		for _, e := range g.Entities {
			if e.Name == targetID {
				target = e
				targetID = e.ID
				ok = true
				break
			}
		}
	}
	if !ok {
		return model.BlastRadiusReport{}, fmt.Errorf("entity %q not found in graph", targetID)
	}

	dir := strings.ToLower(strings.TrimSpace(opts.Direction))
	if dir == "" {
		dir = "downstream"
	}
	if dir != "downstream" && dir != "upstream" && dir != "both" {
		return model.BlastRadiusReport{}, fmt.Errorf("invalid direction %q (must be downstream, upstream, or both)", dir)
	}

	maxDepth := opts.MaxDepth
	if maxDepth <= 0 {
		maxDepth = DefaultMaxDepth
	}
	if maxDepth > HardMaxDepth {
		maxDepth = HardMaxDepth
	}

	// Build adjacency lists honoring confidence, verified_only, and suppressed overrides.
	forward := make(map[string][]model.Edge) // from -> to (upstream deps)
	reverse := make(map[string][]model.Edge) // to -> from (downstream dependents)
	for _, e := range g.Edges {
		if e.OverrideAction == model.OverrideSuppressed {
			continue
		}
		if opts.VerifiedOnly && !e.IsVerified {
			continue
		}
		if e.Confidence < opts.MinConfidence {
			continue
		}
		forward[e.FromEntityID] = append(forward[e.FromEntityID], e)
		reverse[e.ToEntityID] = append(reverse[e.ToEntityID], e)
	}

	type queueItem struct {
		id    string
		depth int
		conf  float64
	}

	visited := map[string]int{targetID: 0}
	impacted := make([]model.BlastNode, 0)
	queue := []queueItem{{id: targetID, depth: 0, conf: 1.0}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.depth >= maxDepth {
			continue
		}

		var neighbors []struct {
			edge   model.Edge
			nextID string
		}
		if dir == "downstream" || dir == "both" {
			for _, e := range reverse[cur.id] {
				neighbors = append(neighbors, struct {
					edge   model.Edge
					nextID string
				}{edge: e, nextID: e.FromEntityID})
			}
		}
		if dir == "upstream" || dir == "both" {
			for _, e := range forward[cur.id] {
				neighbors = append(neighbors, struct {
					edge   model.Edge
					nextID string
				}{edge: e, nextID: e.ToEntityID})
			}
		}

		for _, n := range neighbors {
			if _, seen := visited[n.nextID]; seen {
				continue
			}
			nextDepth := cur.depth + 1
			// Path confidence is bounded by the weakest edge along the traversal path.
			pathConf := n.edge.Confidence
			if cur.conf < pathConf {
				pathConf = cur.conf
			}
			visited[n.nextID] = nextDepth

			ent := entByID[n.nextID]
			impacted = append(impacted, model.BlastNode{
				EntityID:     n.nextID,
				Name:         ent.Name,
				Kind:         ent.Kind,
				OwnerTeam:    ent.OwnerTeam,
				Depth:        nextDepth,
				RelationType: n.edge.RelationType,
				Confidence:   pathConf,
				IsVerified:   n.edge.IsVerified,
				ViaEntityID:  cur.id,
			})
			queue = append(queue, queueItem{id: n.nextID, depth: nextDepth, conf: pathConf})
		}
	}

	sort.Slice(impacted, func(i, j int) bool {
		if impacted[i].Depth != impacted[j].Depth {
			return impacted[i].Depth < impacted[j].Depth
		}
		if impacted[i].Confidence != impacted[j].Confidence {
			return impacted[i].Confidence > impacted[j].Confidence
		}
		return impacted[i].EntityID < impacted[j].EntityID
	})

	teamSet := make(map[string]bool)
	unowned := make([]string, 0)
	for _, node := range impacted {
		if node.OwnerTeam != "" {
			teamSet[node.OwnerTeam] = true
		} else if node.Kind == model.KindService {
			unowned = append(unowned, node.Name)
		}
	}
	teams := make([]string, 0, len(teamSet))
	for t := range teamSet {
		teams = append(teams, t)
	}
	sort.Strings(teams)
	sort.Strings(unowned)

	return model.BlastRadiusReport{
		TargetEntity:   target,
		Direction:      dir,
		MinConfidence:  opts.MinConfidence,
		VerifiedOnly:   opts.VerifiedOnly,
		MaxDepth:       maxDepth,
		Impacted:       impacted,
		ImpactedTeams:  teams,
		UnownedImpacts: unowned,
	}, nil
}

// RenderPRComment formats a sticky Markdown PR blast-radius comment.
func RenderPRComment(report model.BlastRadiusReport, graphURL string) string {
	var b strings.Builder
	b.WriteString(PRCommentMarker + "\n")
	fmt.Fprintf(&b, "### GraphDock Blast-Radius Check: `%s`\n\n", report.TargetEntity.Name)
	fmt.Fprintf(&b, "- **Direction:** `%s` | **Max depth:** `%d` | **Min confidence:** `%.2f` | **Verified only:** `%t`\n",
		report.Direction, report.MaxDepth, report.MinConfidence, report.VerifiedOnly)

	if len(report.Impacted) == 0 {
		b.WriteString("\nNo impacted entities detected above the confidence threshold.\n")
		if graphURL != "" {
			fmt.Fprintf(&b, "\n[Open interactive graph](%s)\n", graphURL)
		}
		return b.String()
	}

	if len(report.ImpactedTeams) > 0 {
		fmt.Fprintf(&b, "- **Impacted teams:** %s\n", strings.Join(report.ImpactedTeams, ", "))
	}
	b.WriteString("\n| Entity | Kind | Relation | Hop | Confidence | Owner |\n")
	b.WriteString("| :--- | :--- | :--- | :---: | :---: | :--- |\n")
	for _, n := range report.Impacted {
		badge := fmt.Sprintf("%.0f%%", n.Confidence*100)
		if n.IsVerified {
			badge += " (verified)"
		}
		owner := n.OwnerTeam
		if owner == "" {
			owner = "_unowned_"
		}
		fmt.Fprintf(&b, "| `%s` | %s | `%s` | %d | %s | %s |\n",
			n.Name, n.Kind, n.RelationType, n.Depth, badge, owner)
	}

	if len(report.UnownedImpacts) > 0 {
		fmt.Fprintf(&b, "\n> **Warning:** Unowned services impacted: `%s`. Assign an owner in `CODEOWNERS` or GraphDock overrides.\n",
			strings.Join(report.UnownedImpacts, "`, `"))
	}

	if graphURL != "" {
		fmt.Fprintf(&b, "\n[Inspect full graph & evidence](%s)\n", graphURL)
	}
	return b.String()
}
