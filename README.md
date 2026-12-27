# GraphDock

Zero-YAML, open-core (Apache 2.0) auto-discovery service catalog and live dependency graph for mid-market engineering teams (50–300 developers).

## Quick Start

```bash
go build -o bin/graphdock ./cmd/graphdock

# 1. Scan a repository (emits metadata-only JSON; source code stays local)
./bin/graphdock scan --root ./examples/acme-shop --overrides ./examples/acme-shop/overrides.json --output /tmp/graph.json

# 2. Compute downstream blast-radius
./bin/graphdock blast-radius --graph /tmp/graph.json --target payments-service --direction downstream --min-confidence 0.70

# 3. Render a sticky Markdown PR impact comment
./bin/graphdock pr-comment --graph /tmp/graph.json --target payments-service --graph-url https://app.graphdock.dev/graph/payments-service

# 4. Optional one-way migration export to Backstage catalog-info.yaml
./bin/graphdock export-backstage --graph /tmp/graph.json --min-confidence 0.70 --output /tmp/catalog-info.yaml
```

## Documentation & Continuity

Every session starts from the repository itself — no chat history required:

- [docs/PRD.md](./docs/PRD.md) — Product blueprint & MVP scope
- [docs/STATUS.md](./docs/STATUS.md) — Live checklist, benchmark snapshot, & next milestone
- [docs/DECISIONS.md](./docs/DECISIONS.md) — Architecture Decision Records (ADRs)
- [AGENTS.md](./AGENTS.md) — Engineering guardrails & session startup/exit protocol
- `.agents/skills/` — 11 modular agent skills (incl. `session-handoff`), with MIT attributions in [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)
- `.github/workflows/ci.yml` — Automated `go vet`, `go test -race`, build, and secret-leak smoke scan

## Workflow

Work on feature branches (`feat/...`, `fix/...`, `docs/...`) per milestone and open a PR to `main` after CI passes.

## Current Spike Limitations

- Infra/contract YAML analyzers use zero-dependency stdlib parsing. For full production AST fidelity across complex multi-line YAML anchors and dynamic code calls, swap in `gopkg.in/yaml.v3` and Tree-sitter analyzers.
- Next milestones: PostgreSQL persistence (`WITH RECURSIVE` CTEs), read-only Go MCP server (`github.com/modelcontextprotocol/go-sdk`), Next.js/React interactive UI, and GitHub App PR Blast-Radius Bot.

## Trademarks

Backstage is a registered trademark of The Linux Foundation. GraphDock is an independent open-source project and is not affiliated with, sponsored by, or endorsed by The Linux Foundation or the Cloud Native Computing Foundation. All other product names and trademarks mentioned in documentation belong to their respective owners.
