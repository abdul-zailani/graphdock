---
name: session-handoff
description: >-
  Guides starting and closing Antigravity coding sessions on GraphDock so work
  continues across any machine or conversation without drifting from the PRD,
  ADRs, or workspace skills. Use at the start of a new session to resume context,
  or at the end of a session/milestone to update STATUS.md, verify CI checks,
  and prepare a clean branch/PR handoff.
---

# GraphDock Session Continuity & Handoff

Use this workflow at both the **beginning** and **end** of every GraphDock session.

## Session Start (Resume Protocol)

1. Read `AGENTS.md`, `docs/STATUS.md`, and `docs/DECISIONS.md` before proposing changes or writing code.
2. Read the relevant section of `docs/PRD.md` only when working on product scope, pricing, or milestone boundaries.
3. Check git state:
   - `git status`
   - `git branch --show-current`
   - `git log -n 5 --oneline`
4. Activate the matching technical/domain skill(s) under `.agents/skills/` for the task (e.g., `pg-graph` + `postgresql-best-practices` for DB work, `go-mcp-server-generator` + `mcp-implementation-security-review` for MCP).
5. Create a feature branch from updated `main` before editing code (`git checkout -b feat/<milestone-or-task>`), unless continuing an existing open PR branch.
6. Confirm scope matches the **Next Milestone** in `docs/STATUS.md`; flag scope drift explicitly before coding.

## Session End (Handoff Protocol)

1. Run local checks matching `.github/workflows/ci.yml`:
   - `go vet ./...`
   - `go test -race -v ./...`
   - `go build -o bin/graphdock ./cmd/graphdock`
   - Smoke scan `examples/acme-shop` and verify zero leaked secrets in the JSON output.
2. Update `docs/STATUS.md`:
   - Check off completed items.
   - Record any new limitations, benchmark numbers, and the exact next actionable step.
3. If an architectural or dependency decision changed, append a new row (`ADR-0XX`) to `docs/DECISIONS.md` — never silently override an existing ADR.
4. Commit with a clear conventional message (`feat:`, `fix:`, `docs:`, `chore:`), push the feature branch, and open or update a PR targeting `main` (leave `main` clean and CI-green).
5. Summarize concisely for the user: branch/PR URL, checks run, and exact starting point for the next session.
