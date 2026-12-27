package test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/graphdock/graphdock/internal/analyzer"
	"github.com/graphdock/graphdock/internal/graph"
	"github.com/graphdock/graphdock/internal/model"
	"github.com/graphdock/graphdock/internal/scanner"
)

func fixturePath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "examples", "acme-shop"))
	if err != nil {
		t.Fatalf("resolve fixture path: %v", err)
	}
	return p
}

func TestScanAcmeShopPrecisionAndPrivacy(t *testing.T) {
	g, err := scanner.Scan(scanner.Options{
		RootDir:       fixturePath(t),
		OverridesPath: filepath.Join(fixturePath(t), "overrides.json"),
	})
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if g.Stats.ServiceCount < 6 {
		t.Fatalf("expected >= 6 discovered services, got %d", g.Stats.ServiceCount)
	}
	if g.Stats.OrphanServices != 1 {
		t.Fatalf("expected exactly 1 orphan service (legacy-billing-job), got %d", g.Stats.OrphanServices)
	}

	entByID := make(map[string]model.Entity, len(g.Entities))
	for _, e := range g.Entities {
		entByID[e.ID] = e
	}

	// Verify CODEOWNERS mapping & orphan detection.
	if got := entByID["service:orders-service"].OwnerTeam; got != "@team-commerce" {
		t.Errorf("orders-service owner = %q, want @team-commerce", got)
	}
	if got := entByID["service:legacy-billing-job"].OwnerTeam; got != "" {
		t.Errorf("legacy-billing-job owner = %q, want empty (orphan)", got)
	}
	// Verify non-destructive entity override applied.
	if entByID["service:orders-service"].SourceState != model.SourceOverridden {
		t.Errorf("expected orders-service source_state=overridden, got %q", entByID["service:orders-service"].SourceState)
	}

	// Check every edge invariants: confidence range, no self-edges, mandatory evidence, no absolute paths, no leaked secrets.
	pinnedFound := false
	externalStripeFound := false
	for _, ed := range g.Edges {
		if ed.FromEntityID == ed.ToEntityID {
			t.Errorf("self-edge found: %s", ed.ID)
		}
		if ed.Confidence < 0 || ed.Confidence > 1 {
			t.Errorf("edge %s confidence out of range: %f", ed.ID, ed.Confidence)
		}
		if len(ed.Evidence) == 0 {
			t.Errorf("edge %s missing evidence", ed.ID)
		}
		for _, ev := range ed.Evidence {
			if strings.HasPrefix(ev.FilePath, "/") {
				t.Errorf("edge %s leaked absolute path: %s", ed.ID, ev.FilePath)
			}
			if strings.Contains(ev.Snippet, "verysecret") || strings.Contains(ev.Snippet, "supersecretpassword") {
				t.Errorf("edge %s leaked secret in snippet: %s", ed.ID, ev.Snippet)
			}
		}
		if ed.FromEntityID == "service:gateway-api" && ed.ToEntityID == "service:payments-service" && ed.RelationType == model.RelCallsHTTP {
			pinnedFound = ed.OverrideAction == model.OverridePinned && ed.IsVerified && ed.Confidence == 1.0
		}
		if ed.FromEntityID == "service:payments-service" && ed.ToEntityID == "external_api:stripe-api" {
			externalStripeFound = true
		}
	}
	if !pinnedFound {
		t.Errorf("expected gateway-api -> payments-service calls_http edge to be pinned and verified")
	}
	if !externalStripeFound {
		t.Errorf("expected payments-service -> external_api:stripe-api edge to be discovered")
	}
}

func TestRedactSecrets(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "postgres DSN password",
			in:   "DATABASE_URL=postgres://orders:verysecret@db:5432/orders",
			want: "DATABASE_URL=postgres://orders:***@db:5432/orders",
		},
		{
			name: "bearer token",
			in:   "Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.abc",
			want: "Authorization: Bearer ***",
		},
		{
			name: "api key assignment",
			in:   `API_KEY="sk_live_123456"`,
			want: `API_KEY="***"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := analyzer.RedactSecrets(tc.in)
			if got != tc.want {
				t.Fatalf("RedactSecrets(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestBlastRadiusCyclesAndSuppressedEdges(t *testing.T) {
	services := []model.Entity{
		{ID: "service:a", Kind: model.KindService, Name: "a", OwnerTeam: "@team-a"},
		{ID: "service:b", Kind: model.KindService, Name: "b", OwnerTeam: "@team-b"},
		{ID: "service:c", Kind: model.KindService, Name: "c", OwnerTeam: ""}, // orphan
		{ID: "service:d", Kind: model.KindService, Name: "d", OwnerTeam: "@team-d"},
	}
	var raw analyzer.DiscoveryOutput
	ev := model.Evidence{FilePath: "test.yml", LineStart: 1, LineEnd: 1, Snippet: "ref", AnalyzerName: "test"}
	raw.AddEdge("service:b", "service:a", model.RelCallsHTTP, 0.90, ev)
	raw.AddEdge("service:c", "service:b", model.RelCallsGRPC, 0.75, ev)
	// Cycle edge back from a -> c
	raw.AddEdge("service:a", "service:c", model.RelCallsHTTP, 0.92, ev)
	// Edge that will be suppressed
	raw.AddEdge("service:d", "service:a", model.RelCallsHTTP, 0.95, ev)

	ov := &model.OverridesFile{
		Edges: []model.EdgeOverride{
			{FromEntityID: "service:d", ToEntityID: "service:a", RelationType: model.RelCallsHTTP, OverrideAction: model.OverrideSuppressed},
		},
	}

	g := graph.Build("cycle-test", services, raw, ov, 1, time.Millisecond)
	report, err := graph.ComputeBlastRadius(g, "service:a", graph.BlastOptions{
		Direction:     "downstream",
		MinConfidence: 0.70,
		MaxDepth:      5,
	})
	if err != nil {
		t.Fatalf("ComputeBlastRadius failed: %v", err)
	}

	if len(report.Impacted) != 2 {
		t.Fatalf("expected 2 impacted nodes (b at hop 1, c at hop 2; d suppressed), got %+v", report.Impacted)
	}
	if report.Impacted[0].EntityID != "service:b" || report.Impacted[0].Depth != 1 {
		t.Errorf("unexpected hop 1 node: %+v", report.Impacted[0])
	}
	if report.Impacted[1].EntityID != "service:c" || report.Impacted[1].Depth != 2 || report.Impacted[1].Confidence != 0.75 {
		t.Errorf("unexpected hop 2 node (weakest-link confidence expected 0.75): %+v", report.Impacted[1])
	}
	if len(report.UnownedImpacts) != 1 || report.UnownedImpacts[0] != "c" {
		t.Errorf("expected unowned impact [c], got %v", report.UnownedImpacts)
	}

	comment := graph.RenderPRComment(report, "https://app.graphdock.dev/g/a")
	if !strings.Contains(comment, graph.PRCommentMarker) {
		t.Errorf("PR comment missing sticky marker")
	}
	if !strings.Contains(comment, "Unowned services impacted") {
		t.Errorf("PR comment missing unowned warning")
	}
}

func TestExportBackstageYAML(t *testing.T) {
	g, err := scanner.Scan(scanner.Options{RootDir: fixturePath(t)})
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	yamlOut := graph.ExportBackstageYAML(g, 0.70)
	for _, want := range []string{
		"apiVersion: backstage.io/v1alpha1",
		"kind: Component",
		"kind: API",
		"kind: Resource",
		"graphdock.io/confidence-summary:",
		"name: orders-service",
		"spec:",
		"lifecycle: production",
		"owner:",
	} {
		if !strings.Contains(yamlOut, want) {
			t.Errorf("Backstage export missing %q", want)
		}
	}
}
