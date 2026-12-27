---
name: graphdock-blast-radius
description: >-
  Guides implementation and review of GraphDock upstream/downstream blast-radius
  traversal, GitHub PR impact comments, read-only MCP tool contracts, and
  Backstage catalog-info.yaml export. Use this skill when changing graph query
  logic, PR bot behavior, MCP tool schemas, or Backstage interoperability.
---

# GraphDock Blast-Radius, PR Bot & Interop Skill

Use this workflow whenever working on impact analysis, PR automation, MCP tools, or Backstage export.

## 1. Blast-Radius Traversal Rules

1. **Directions**:
   - `downstream` (default for PR change risk): traverse **reverse edges** (`to -> from`) to answer *"Who breaks if this service/API/DB changes?"*
   - `upstream`: traverse **forward edges** (`from -> to`) to answer *"What does this service depend on?"*
   - `both`: run both traversals and label each hit clearly.
2. **Noise Gating**:
   - Always accept `min_confidence` (default `0.70` for PR comments; `0.0` allowed for deep exploration), `verified_only` (`bool`), and `max_depth` (default `3`, hard cap `6` to prevent runaway fan-out).
   - Skip edges with `override_action == "suppressed"`.
   - Use BFS tracking minimum hop distance per node; never loop on cycles.
   - Aggregate `impacted_teams` (deduplicated sorted owners) and `unowned_impacts` (entities with empty `owner_team`).
3. **PostgreSQL Implementation**:
   - Use `WITH RECURSIVE` CTEs with a `path` array cycle guard and indexed `(org_id, to_entity_id, confidence)` / `(org_id, from_entity_id, confidence)` lookups (see `pg-graph` skill).

## 2. PR Blast-Radius Bot Contract (GitHub)

- **Default Mode (Informational)**: Post/update a single sticky comment per PR (identify by hidden HTML marker `<!-- graphdock-blast-radius -->`) so repeated pushes do not spam threads.
- **Required Comment Content**:
  - Summary header with changed services, `max_depth`, and `min_confidence` threshold.
  - Table of impacted entities: `Entity | Kind | Relation | Hop | Confidence / Verified | Owner`.
  - Explicit warning block when `unowned_impacts` is non-empty.
  - Deep link to the interactive graph view (when Cloud URL is configured).
- **Optional Per-Repo Escalations** (off by default):
  - Auto-request GitHub review from `impacted_teams`.
  - Report failing CI check when high-confidence breaking contract changes affect Tier-1 services.

## 3. Read-Only MCP Server Contract

Expose **strictly read-only** tools with JSON-schema-typed inputs, explicit context timeouts, and bounded outputs:
- `search_services(query, team?, runtime?, limit?)`
- `get_service_context(service_id)` — metadata, owner, exposed APIs, direct deps, evidence summary.
- `get_blast_radius(service_id, direction, min_confidence, verified_only, max_depth)`
- `list_orphans(limit?)` — entities with missing `owner_team`.

Never expose write/override/shell/exec tools via the default MCP server (review against `mcp-implementation-security-review`).

## 4. Backstage Export Contract (`catalog-info.yaml`)

- Map `service` / `library` -> `kind: Component`, `api` -> `kind: API`, `database` / `queue` / `cloud_resource` -> `kind: Resource`, `owner_team` -> `spec.owner`.
- Preserve GraphDock fidelity via annotations (`graphdock.io/confidence-summary`, `graphdock.io/source-state`).
- Export multi-document YAML separated by `---`, deterministically sorted by entity ID.
- Treat export as one-way migration interop — never make Backstage YAML an input requirement.

## 5. Verification Checklist

1. Test cyclic graphs (`A -> B -> C -> A`) to ensure BFS terminates cleanly with exact hop distances.
2. Verify `suppressed` edges are excluded from blast-radius hits and PR comments.
3. Verify PR comment updates deterministically and stays readable when zero downstream services are impacted.
4. Validate exported `catalog-info.yaml` has required Backstage fields (`apiVersion`, `kind`, `metadata.name`, `spec.type`, `spec.lifecycle`, `spec.owner`).
