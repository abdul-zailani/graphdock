# Architecture Decision Records (ADRs)

Short log of locked architectural and product decisions so future sessions do not revisit or drift from agreed choices.

| ID | Date | Decision | Rationale |
| :--- | :--- | :--- | :--- |
| **ADR-001** | 2026-12-27 | **Build standalone (do NOT fork `backstage/backstage`)** | Backstage is an 87-package / 162-plugin TS monorepo tied to manual YAML and fixed `dependsOn` relations. Forking locks a 1–2 person team into the exact maintenance burden GraphDock replaces. Keep one-way `catalog-info.yaml` export for interop only. |
| **ADR-002** | 2026-12-27 | **Zero-YAML auto-discovery + typed edges with confidence & evidence** | Static YAML rots immediately. Every inferred edge carries `relation_type`, `confidence` (`0.0–1.0`), `is_verified`, and `Evidence[]` (`file_path`, `line_start`, `line_end`, redacted `snippet`, `analyzer_name`). |
| **ADR-003** | 2026-12-27 | **Privacy-by-default metadata-only Go CLI scanner** | Mid-market teams resist granting full source access to SaaS. The single Go binary parses locally/in CI and emits topology metadata only (secrets redacted, symlinks skipped, 2 MiB file cap). |
| **ADR-004** | 2026-12-27 | **Non-destructive human overrides** | Store `entity_overrides` and `edge_overrides` (`pinned`, `suppressed`) separately from scan output and merge at build/read time so rescans never wipe human curation. |
| **ADR-005** | 2026-12-27 | **PostgreSQL first (no separate graph DB in MVP)** | Use standard Postgres tables + `WITH RECURSIVE` CTEs with cycle guards for blast-radius traversal to keep self-hosting simple for small teams. Revisit Apache AGE only if Cypher queries become necessary. |
| **ADR-006** | 2026-12-27 | **Open-core Apache 2.0 (public repo from day one)** | OSS core: CLI scanner, analyzers, export, self-host graph/UI, local read-only MCP. Paid Cloud: managed GitHub App PR bot, drift alerts, hosted MCP, SSO/RBAC. |
| **ADR-007** | 2026-12-27 | **Read-only MCP server in MVP scope** | Expose bounded read-only graph tools (`search_services`, `get_service_context`, `get_blast_radius`, `list_orphans`) so AI coding agents understand blast-radius safely. No write/exec tools on the default MCP server. |
| **ADR-008** | 2026-12-27 | **Stdlib-only core scanner spike** | Keep `cmd/graphdock` + `internal/scanner` dependency-free initially for instant offline builds and minimal supply-chain surface. Add `pgx`, `yaml.v3`, or `modelcontextprotocol/go-sdk` explicitly in dedicated milestones. |
| **ADR-009** | 2026-12-27 | **Feature branch + PR workflow with CI gates** | Every milestone ships on a feature branch with passing CI (`go vet`, `go test -race`, `go build`, secret-leak smoke test) before merging to `main`. |
