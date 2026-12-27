# GraphDock — Live Project Status

> **Single source of truth for cross-session continuity.** Read this file at the start of every session and update it before ending a milestone or opening a PR.

## Current Phase
- **Milestone 0 (Foundation & Technical Spike): DONE**
- **Next Milestone:** Milestone 1 — PostgreSQL persistence layer (`WITH RECURSIVE` CTE blast-radius queries) + schema migrations.

## Completed
- [x] Product discovery & PRD locked in [docs/PRD.md](./PRD.md)
- [x] Architecture Decision Records initialized in [docs/DECISIONS.md](./DECISIONS.md)
- [x] Workspace skills bootstrapped under `.agents/skills/` (10 domain/tech skills + `session-handoff`) and `AGENTS.md`
- [x] Apache 2.0 `LICENSE` & `THIRD_PARTY_NOTICES.md` (MIT attributions for upstream skills)
- [x] Go CLI scanner (`scan`, `blast-radius`, `pr-comment`, `export-backstage`, `version`) with zero external deps
- [x] Static analyzers: Docker Compose, Kubernetes manifests, Terraform, OpenAPI, `.proto`/gRPC, TS/JS, Go, Python
- [x] `CODEOWNERS` ownership resolution (last-match-wins) & orphan service detection
- [x] `RedactSecrets` helper (DSN, Bearer, key/value) + symlink skip + 2 MiB file cap
- [x] Non-destructive human overrides (`entity_overrides`, `edge_overrides`: `pinned`, `suppressed`)
- [x] Cycle-safe BFS blast-radius engine with weakest-link path confidence & sticky Markdown PR comment renderer
- [x] One-way Backstage `catalog-info.yaml` exporter
- [x] Polyglot benchmark fixture (`examples/acme-shop`) & race-checked test suite (`go test -race -v ./...`)
- [x] GitHub Actions CI (`.github/workflows/ci.yml`): vet, race tests, build, smoke scan, secret-leak grep

## Roadmap / Upcoming Checklists

### Milestone 1: PostgreSQL Persistence & Graph Queries
- [ ] Design SQL migrations (`entities`, `edges`, `entity_overrides`, `edge_overrides`, `snapshots`) using `postgresql-best-practices` + `pg-graph` skills
- [ ] Implement `WITH RECURSIVE` CTE blast-radius queries with cycle guard (`path` array) and weakest-link confidence propagation
- [ ] Add `graphdock ingest` / `db-migrate` or minimal Go HTTP API (`net/http` + `log/slog`)
- [ ] Add integration tests against real PostgreSQL (or document testcontainer / local PG setup)

### Milestone 2: Read-Only Go MCP Server
- [ ] Scaffold MCP server using `go-mcp-server-generator` (`github.com/modelcontextprotocol/go-sdk`, stdio default)
- [ ] Implement read-only tools: `search_services`, `get_service_context`, `get_blast_radius`, `list_orphans`
- [ ] Run full security audit using `mcp-implementation-security-review` before merging

### Milestone 3: Web UI (Next.js / React)
- [ ] Service Catalog table (team/runtime/orphan/fan-in filters)
- [ ] Interactive Dependency Graph + Confidence slider + Verified-only toggle + Evidence drawer
- [ ] Confirm / Suppress / Override Owner actions writing to override tables

### Milestone 4: PR Blast-Radius Bot & Benchmark Validation
- [ ] Benchmark scanner precision against 3 real open-source microservices repos (target: `>= 85%` precision at `confidence >= 0.70`)
- [ ] Upgrade YAML/source parsing (`gopkg.in/yaml.v3` / Tree-sitter) where false positives appear
- [ ] GitHub App webhook handler posting/updating sticky `<!-- graphdock-blast-radius -->` PR comments

## Known Limitations & Open Items
- Static YAML analyzers currently use zero-dependency stdlib parsing (covers standard structures; complex anchors/multi-line maps need `yaml.v3` in Milestone 4).
- Go module currently has zero external dependencies; Milestone 1 (`pgx`) and Milestone 2 (`modelcontextprotocol/go-sdk`) should justify each dependency in `docs/DECISIONS.md`.
- Private/Cloud-only features (SSO/SAML, managed GitHub App PR bot, drift alerts, hosted MCP) must stay cleanly separated from the Apache 2.0 core.
- **CI Blocker (External):** GitHub Actions jobs currently fail to start on `abdul-zailani` with `"The job was not started because your account is locked due to a billing issue."` Local checks (`go vet`, `go test -race`, `go build`, secret-leak smoke scan) pass 100%; resolve GitHub billing settings to re-enable remote CI.

## Session Verification Snapshot
- Last verified: `2026-12-27`
- Benchmark fixture (`examples/acme-shop`): 12 files -> 6 services, 19 entities, 26 edges (18 verified, 1 orphan: `legacy-billing-job`), `1ms`, `0` secret leaks.
- Tests: `go vet ./...`, `go test -race -v ./...`, `go build ./cmd/graphdock` -> **PASS**.
