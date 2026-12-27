# GraphDock — Agent & Engineering Guardrails

GraphDock is a lightweight, zero-YAML, open-core (Apache 2.0) auto-discovery service catalog and live dependency graph built for mid-market engineering teams (50–300 developers).

## Session Startup & Exit Protocol (Anti-Drift)

1. **Always start** by reading [docs/STATUS.md](./docs/STATUS.md) and [docs/DECISIONS.md](./docs/DECISIONS.md) (plus relevant sections of [docs/PRD.md](./docs/PRD.md)) and running `git status && git log -n 5 --oneline`.
2. **Work on feature branches** (`feat/...`, `fix/...`, `docs/...`) per milestone and open a PR to `main` — never bypass CI checks (`.github/workflows/ci.yml`).
3. **Always finish** by following `.agents/skills/session-handoff/SKILL.md`: run `go vet ./...`, `go test -race -v ./...`, `go build`, secret-leak smoke scan, and update `docs/STATUS.md` (and `docs/DECISIONS.md` if architecture changed).

## Core Product Invariants

1. **Zero-YAML First**: Never require users to hand-write `catalog-info.yaml` for discovery, ownership, or dependency mapping. The scanner must produce a useful graph within 5 minutes of running `graphdock scan`.
2. **Privacy by Default**: The Go CLI/runner executes locally or in CI and emits **metadata topology only** (entity IDs, kinds, owner handles, typed edges, confidence, file/line evidence, redacted clipped snippets). Never upload full source files or secrets.
3. **Trust Through Confidence & Evidence**:
   - Every inferred edge MUST carry a numeric `confidence` (`0.0`–`1.0`) and at least one `Evidence` record (`file_path`, `line_start`, `line_end`, `snippet`, `analyzer_name`).
   - Explicit contracts/IaC (`OpenAPI`, `.proto`, Terraform, Docker Compose `depends_on`, K8s manifests) score `0.90–1.00` (`is_verified: true`).
   - Structured code/SDK calls score `0.70–0.89`.
   - Heuristic env-var/URL string matches score `0.40–0.69`.
   - Default UI/PR views must support filtering by `verified_only` and `min_confidence`.
4. **Non-Destructive Human Overrides**: Human edits (`owner_team`, `pinned`, `suppressed`) live separately from scan output and merge at read/build time. Re-running auto-discovery must never wipe overrides or lock out newly discovered facts.
5. **Single-Binary Core**: Keep the core Go scanner and backend lightweight, self-hostable, and backed by PostgreSQL (`WITH RECURSIVE` CTEs before introducing a separate graph database). Justify any new external Go dependency in `docs/DECISIONS.md`.

## Skills in This Repository

Activate the matching workspace skill under `.agents/skills/` before implementing or reviewing changes:

- `session-handoff` — Session resume/handoff checklist and PR workflow.
- `golang-cli`, `golang-project-layout`, `golang-testing`, `golang-security` — Go CLI/backend architecture, tests, and security hygiene.
- `postgresql-best-practices`, `pg-graph` — PostgreSQL schema design, indexing, and graph traversal queries.
- `go-mcp-server-generator`, `mcp-implementation-security-review` — Read-only MCP server design and security audit.
- `graphdock-analyzer` — Adding/auditing static analyzers, boundary detection, confidence scores, redaction, and evidence.
- `graphdock-blast-radius` — Impact traversal, PR blast-radius comments, MCP tools, and Backstage YAML export.

## Language & Licensing

- Write code, comments, commit messages, `SKILL.md` files, and **all repository `.md` documentation files** in **English** (conversations with maintainers may use any language).
- Core scanner/engine code is **Apache 2.0** (`LICENSE`). Keep proprietary Cloud features (SSO/SAML, managed PR bot, drift alerts, hosted MCP) cleanly separated from the OSS core.
- Track adapted third-party skills and licenses in [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md).
