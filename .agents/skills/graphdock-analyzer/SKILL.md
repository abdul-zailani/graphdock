---
name: graphdock-analyzer
description: >-
  Guides design, implementation, and review of GraphDock static discovery
  analyzers, service boundary detection, CODEOWNERS mapping, confidence scoring,
  evidence generation, and non-destructive override merging. Use this skill when
  adding or modifying scanners/analyzers for GitHub repos, TS/JS, Go, Python,
  Docker Compose, Kubernetes manifests, Terraform, OpenAPI, or Protobuf/gRPC.
---

# GraphDock Static Discovery & Analyzer Skill

Use this workflow whenever building or auditing discovery and dependency-inference logic in GraphDock.

## 1. Boundary & Ownership Rules

1. **Monorepo & Polyrepo Detection**:
   - Treat directories with `package.json`, `go.mod`, `pyproject.toml`, or `Dockerfile` as candidate service/library roots.
   - Skip generated/vendor directories (`.git`, `node_modules`, `vendor`, `dist`, `build`, `.next`, `__pycache__`, `.venv`, `venv`).
   - If the repository root contains sub-services and has no `Dockerfile`, drop the root container entity to avoid phantom umbrella nodes.
   - Assign stable slugified IDs (`<kind>:<slug>`), e.g., `service:orders-api`, `database:orders-postgres`, `queue:events-kafka`.
2. **Ownership Resolution**:
   - Parse `.github/CODEOWNERS`, `CODEOWNERS`, and `docs/CODEOWNERS` using **last-match-wins** semantics.
   - Leave `owner_team` empty when unmatched so orphan-service queries remain accurate.

## 2. Typed Edges, Confidence Bands & Evidence

Never emit an untyped `depends_on` edge when a more specific relation applies.

| Relation Type | Typical Source | Confidence Band | `is_verified` |
| :--- | :--- | :---: | :---: |
| `exposes_api` | OpenAPI `info.title`, `.proto` `service` | `0.95 – 0.98` | `true` |
| `depends_on` / `writes_db` / `publishes_topic` | Docker Compose `depends_on`, K8s manifest URLs/env, Terraform resources, `.proto` imports | `0.90 – 0.96` | `true` |
| `calls_http` / `calls_grpc` | External SaaS API URLs, explicit gRPC dial calls, direct internal HTTP URLs | `0.78 – 0.88` | `false` |
| `reads_db` / `writes_db` / `publishes_topic` | Structured DB/queue DSN env var references | `0.70 – 0.75` | `false` |
| `calls_http` / `calls_grpc` | Heuristic env vars (`*_SERVICE_URL`, `*_API_BASE`, `*_GRPC_ADDR`) | `0.55 – 0.65` | `false` |

### Mandatory Evidence Fields

Every emitted edge MUST include:
- `file_path`: slash-normalized repo-relative path (never an absolute local path).
- `line_start` / `line_end`: 1-indexed source lines.
- `snippet`: trimmed and clipped to `<= 140` characters. **Redact secret values** (passwords, tokens, query credentials in DSNs) before emitting.
  - Minimum redaction patterns: DSN credentials (`://user:pass@`), `Bearer <token>`, and key/value assignments (`password|passwd|secret|token|api_key`).
  - Scanner traversal must skip symlinks (`os.ModeSymlink`) and cap max file size (default `2 MiB`) to avoid escaping repo root or reading large artifacts.
- `analyzer_name`: stable identifier (e.g., `docker_compose`, `kubernetes_manifest`, `terraform`, `openapi`, `protobuf_grpc`, `source_ts_js`, `source_go`, `source_python`).

## 3. Deduplication & Non-Destructive Overrides

1. **Deduplicate Edges** by `(from_entity_id, to_entity_id, relation_type)`:
   - Keep the **highest `confidence`** discovered across all analyzers.
   - Union `Evidence` entries (deduplicated by `file_path + line_start + analyzer_name`).
   - Set `is_verified = true` if any evidence meets `confidence >= 0.90` or if human-pinned.
2. **Merge Overrides Separately**:
   - Store human overrides in a dedicated `OverridesFile` / DB table (`entity_overrides`, `edge_overrides`).
   - Apply `suppressed` edges as soft-hidden (preserve provenance); apply `pinned` edges as `is_verified = true` with `override_action = "pinned"`.
   - Re-scanning must never delete or rewrite user overrides.

## 4. Verification Checklist

Before finishing any analyzer change:
1. Run `go test ./...` against fixture repositories covering both positive matches and negative cases (comments, `localhost`, `google/*.proto`, self-edges).
2. Assert every edge has non-empty `evidence`, valid `confidence` in `[0.0, 1.0]`, and zero leaked absolute paths or secrets (run `go test -race -v ./...` and grep fixture scan JSON for test secret markers).
3. Verify precision target: `>= 85%` on edges with `confidence >= 0.70` across benchmark fixtures.
4. Check `self-edge` guard (`from_entity_id != to_entity_id`) and idempotent output ordering (sorted entities and edges for clean diffs).
