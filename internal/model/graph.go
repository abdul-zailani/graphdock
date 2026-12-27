package model

import "time"

// EntityKind represents the type of node in the service catalog graph.
type EntityKind string

const (
	KindService       EntityKind = "service"
	KindLibrary       EntityKind = "library"
	KindAPI           EntityKind = "api"
	KindDatabase      EntityKind = "database"
	KindQueue         EntityKind = "queue"
	KindCloudResource EntityKind = "cloud_resource"
	KindTeam          EntityKind = "team"
	KindExternalAPI   EntityKind = "external_api"
)

// RelationType represents a typed directional edge between entities.
type RelationType string

const (
	RelCallsHTTP       RelationType = "calls_http"
	RelCallsGRPC       RelationType = "calls_grpc"
	RelReadsDB         RelationType = "reads_db"
	RelWritesDB        RelationType = "writes_db"
	RelPublishesTopic  RelationType = "publishes_topic"
	RelConsumesTopic   RelationType = "consumes_topic"
	RelProvisionsInfra RelationType = "provisions_infra"
	RelDependsPackage  RelationType = "depends_package"
	RelExposesAPI      RelationType = "exposes_api"
	RelDependsOn       RelationType = "depends_on"
)

// SourceState describes how an entity entered or is maintained in the catalog.
type SourceState string

const (
	SourceDiscovered SourceState = "discovered"
	SourceOverridden SourceState = "overridden"
	SourceArchived   SourceState = "archived"
)

// OverrideAction defines human override state on an edge.
type OverrideAction string

const (
	OverrideNone       OverrideAction = "none"
	OverridePinned     OverrideAction = "pinned"
	OverrideSuppressed OverrideAction = "suppressed"
)

// Entity represents a discovered node (service, db, queue, infra, etc.).
type Entity struct {
	ID          string         `json:"id"`
	Kind        EntityKind     `json:"kind"`
	Name        string         `json:"name"`
	RepoPath    string         `json:"repo_path,omitempty"`
	RuntimeLang string         `json:"runtime_lang,omitempty"`
	OwnerTeam   string         `json:"owner_team,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	SourceState SourceState    `json:"source_state"`
}

// Evidence pinpoints why an edge was inferred so developers trust the graph.
type Evidence struct {
	FilePath     string `json:"file_path"`
	LineStart    int    `json:"line_start"`
	LineEnd      int    `json:"line_end"`
	Snippet      string `json:"snippet"`
	AnalyzerName string `json:"analyzer_name"`
}

// Edge represents a directed relationship with confidence and proof.
type Edge struct {
	ID             string         `json:"id"`
	FromEntityID   string         `json:"from_entity_id"`
	ToEntityID     string         `json:"to_entity_id"`
	RelationType   RelationType   `json:"relation_type"`
	Confidence     float64        `json:"confidence"`
	IsVerified     bool           `json:"is_verified"`
	OverrideAction OverrideAction `json:"override_action"`
	Evidence       []Evidence     `json:"evidence"`
}

// EntityOverride stores non-destructive human edits layered on top of scans.
type EntityOverride struct {
	EntityID  string         `json:"entity_id"`
	OwnerTeam string         `json:"owner_team,omitempty"`
	Kind      EntityKind     `json:"kind,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// EdgeOverride stores confirm/suppress/pin instructions without mutating scan output.
type EdgeOverride struct {
	FromEntityID   string         `json:"from_entity_id"`
	ToEntityID     string         `json:"to_entity_id"`
	RelationType   RelationType   `json:"relation_type"`
	OverrideAction OverrideAction `json:"override_action"`
	Note           string         `json:"note,omitempty"`
}

// OverridesFile represents optional human overrides stored separately from auto-discovery.
type OverridesFile struct {
	Entities []EntityOverride `json:"entities,omitempty"`
	Edges    []EdgeOverride   `json:"edges,omitempty"`
}

// ScanStats summarizes a scan run for quick inspection and benchmarking.
type ScanStats struct {
	ScannedFiles     int            `json:"scanned_files"`
	ServiceCount     int            `json:"service_count"`
	EntityCount      int            `json:"entity_count"`
	EdgeCount        int            `json:"edge_count"`
	VerifiedEdges    int            `json:"verified_edges"`
	OrphanServices   int            `json:"orphan_services"`
	AnalyzerEdgeHits map[string]int `json:"analyzer_edge_hits"`
	DurationMs       int64          `json:"duration_ms"`
}

// Graph is the complete auto-discovered catalog snapshot (metadata only, no source code).
type Graph struct {
	SchemaVersion string    `json:"schema_version"`
	GeneratedAt   time.Time `json:"generated_at"`
	RootName      string    `json:"root_name"`
	Entities      []Entity  `json:"entities"`
	Edges         []Edge    `json:"edges"`
	Stats         ScanStats `json:"stats"`
}

// BlastNode represents one impacted entity at a given graph hop distance.
type BlastNode struct {
	EntityID     string       `json:"entity_id"`
	Name         string       `json:"name"`
	Kind         EntityKind   `json:"kind"`
	OwnerTeam    string       `json:"owner_team,omitempty"`
	Depth        int          `json:"depth"`
	RelationType RelationType `json:"relation_type"`
	Confidence   float64      `json:"confidence"`
	IsVerified   bool         `json:"is_verified"`
	ViaEntityID  string       `json:"via_entity_id"`
}

// BlastRadiusReport holds upstream/downstream impact for a target entity.
type BlastRadiusReport struct {
	TargetEntity   Entity      `json:"target_entity"`
	Direction      string      `json:"direction"`
	MinConfidence  float64     `json:"min_confidence"`
	VerifiedOnly   bool        `json:"verified_only"`
	MaxDepth       int         `json:"max_depth"`
	Impacted       []BlastNode `json:"impacted"`
	ImpactedTeams  []string    `json:"impacted_teams"`
	UnownedImpacts []string    `json:"unowned_impacts"`
}
