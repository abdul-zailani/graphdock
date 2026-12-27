# Product Blueprint & PRD: Zero-YAML Auto-Discovery Service Catalog & Live Dependency Graph

> [!NOTE]
> This blueprint captures the locked product design for **GraphDock** (`abdul-zailani/graphdock`, Apache 2.0). Milestone 0 (Go CLI spike, static analyzers, fixtures, CI) is complete — track live execution progress in [docs/STATUS.md](./STATUS.md) and architecture decisions in [docs/DECISIONS.md](./DECISIONS.md).

---

## 1. Background & Backstage.io Gaps

Backstage.io is a strong open-source *framework*, not a turnkey product. For mid-market engineering teams (50–300 developers), four gaps consistently drive complaints and search demand:

| Backstage.io Gap | Real Impact on Mid-Market Teams | GraphDock Approach |
| :--- | :--- | :--- |
| **DIY framework with high TCO** | Demands a dedicated TypeScript/React team (2–3+ engineers) for setup, plugins, and breaking upgrades. | **Standalone turnkey product** (single Go binary for self-hosting / 5-minute Cloud SaaS onboarding). |
| **Manual YAML (`catalog-info.yaml`) goes stale** | Dependency graphs and metadata rot because developers do not maintain manual YAML files. Fixed data model & `dependsOn` relation. | **Zero-YAML auto-discovery** with typed edges, confidence scores, and file/line *evidence*. |
| **Weak Day-2 / change-impact workflows** | Strong on Day-0 (scaffolding new repos), weak at answering *"if I change this API/DB, who breaks?"* before release. | **PR Blast-Radius Check** directly inside GitHub PRs with impacted owning teams and a graph deep link. |
| **Not AI-agent / MCP-native from day one** | AI coding agents (Claude Code, Cursor, etc.) lack automatic visibility into service topology, contracts, and ownership. | **Built-in read-only MCP server** from MVP so AI agents can query the graph safely. |

---

## 2. Market Positioning & Differentiation

| Player | Primary Focus | Limitation / Gap for Our Target |
| :--- | :--- | :--- |
| **Backstage.io** | Open-source IDP framework | High maintenance TCO, manual YAML, rigid relation model. |
| **Roadie / Spotify Portal** | Managed Backstage | Removes infra burden but inherits Backstage's YAML and plugin limitations. |
| **Port / Cortex / OpsLevel** | Commercial enterprise IDPs | Enterprise pricing, often requiring sales calls and large annual contracts. |
| **Riftmap / static mappers** | Parsed dependency graphs | Typically omit PR blast-radius workflows, Backstage export, and MCP in one PLG open-core package. |
| **GraphDock** | **Auto-discovery + Blast-Radius + MCP** | **Zero-YAML, 5-minute setup, flat transparent pricing, privacy-first runner, Apache 2.0 open-core.** |

**Primary Target Segment:** Global mid-market technology companies (**50–300 developers**) operating 20–200+ services/repos that find Backstage too expensive to maintain yet balk at enterprise Port/Cortex pricing.

---

## 3. Locked Design Decisions

| Dimension | Decision |
| :--- | :--- |
| **Core Wedge** | Auto-discovery catalog + live dependency graph without manual YAML |
| **Ecosystem Position** | Lightweight standalone IDP (replacing Backstage without DIY) |
| **Target Market** | Global mid-market (50–300 developers) |
| **Team & Business Model** | 1–2 person team, Open-core + Managed Cloud SaaS |
| **Ingestion Strategy** | Phased hybrid: MVP Git/IaC static scan (zero-agent) → v2 K8s/Cloud/OTel runtime layer |
| **Killer Use Case** | Blast-radius & PR impact check (*"if I change this API/DB, which services and teams break?"*) |
| **MVP Stack Coverage** | GitHub + TS/JS, Go, Python + Docker Compose / K8s manifests + Terraform + OpenAPI / gRPC |
| **Data Control & Interop** | Auto-discover by default + lightweight non-destructive overrides + optional `catalog-info.yaml` export |
| **Noise Control** | Confidence score + source *evidence* + *"verified only"* toggle |
| **PR Bot Behavior** | Default sticky informational comment (impact + owner + graph link); optional auto-review & blocking check |
| **Code Privacy** | Local/CI CLI runner emitting metadata only + optional GitHub App for Cloud SaaS |
| **Open-Source License** | Apache 2.0 for core/scanner; team/Cloud features (SSO, managed PR bot, drift alerts, hosted MCP) proprietary |
| **AI / MCP in MVP** | Yes — read-only MCP server included in MVP |
| **Tech Stack** | Go (scanner & API backend) + PostgreSQL + React/Next.js (Web UI) |
| **Pricing Model** | Transparent PLG: free OSS + Cloud Free tier (10–15 services) + flat team pricing ($99–$299/mo/org) |

---

## 4. System Architecture

```mermaid
flowchart LR
    subgraph Sources["Data Sources (MVP)"]
        GH["GitHub Repos\n(TS/JS, Go, Python)"]
        IAC["Infra & Contracts\n(Docker, K8s, TF, OpenAPI, gRPC)"]
    end

    subgraph Ingest["Ingestion Layer (Apache 2.0)"]
        CLI["Local / CI Runner\n(Go Single Binary)\nMetadata Only"]
        APP["GitHub App\n(Cloud SaaS Option)"]
    end

    subgraph Core["Backend Core (Go)"]
        PARSE["Static Analyzers &\nEdge Inference Engine"]
        CONF["Confidence Scorer &\nOverride Merger"]
        API["REST / GraphQL API\n+ Blast-Radius Engine"]
        MCP["Read-Only MCP Server"]
        BOT["PR Blast-Radius Bot\n(Cloud Paid)"]
    end

    DB[("PostgreSQL\nEntities, Typed Edges,\nOverrides, Snapshots")]

    subgraph Clients["Interfaces"]
        UI["Web UI\n(Next.js / React)"]
        AI["AI Coding Agents\n(Claude, Cursor, etc.)"]
        PR["GitHub PR Comments\n& Checks"]
    end

    GH --> CLI
    IAC --> CLI
    GH --> APP
    IAC --> APP
    CLI --> PARSE
    APP --> PARSE
    PARSE --> CONF --> DB
    DB --> API
    DB --> MCP
    DB --> BOT
    API --> UI
    MCP --> AI
    BOT --> PR
```

### Key Architectural Principles
- **Zero-YAML First:** Users never need to write `catalog-info.yaml` to get a graph. First value lands in <5 minutes via a single CLI command or GitHub App install.
- **Privacy by Default:** The Go runner parses manifests/code inside CI or the customer's network and emits topology metadata JSON only (service names, kinds, `CODEOWNERS` owners, endpoints, dependency references, file/line evidence, redacted snippets) — full source code never leaves the network.
- **Single-Binary Self-Hosting:** Go scanner/backend + standard PostgreSQL (`WITH RECURSIVE` CTEs for upstream/downstream traversal). No separate graph database (e.g., Neo4j) required in MVP, keeping ops cost low.
- **Backstage Compatibility:** One-way `catalog-info.yaml` export lets teams evaluating Backstage adopt GraphDock with zero lock-in.

---

## 5. Core Data Model (Typed Graph with Confidence)

Unlike Backstage's rigid `dependsOn` relation, GraphDock models **typed edges** with numeric confidence and verifiable evidence:

```text
Entity
├── id, org_id, kind (service | library | api | database | queue | cloud_resource | team | external_api)
├── name, repo_url, path, runtime_lang (ts | go | python | ...)
├── owner_team (from CODEOWNERS / override)
├── metadata (jsonb: runtime version, framework, tags, annotations)
└── source_state (discovered | overridden | archived)

Edge
├── id, org_id, from_entity_id, to_entity_id
├── relation_type (calls_http | calls_grpc | reads_db | writes_db | publishes_topic | consumes_topic | provisions_infra | depends_package | exposes_api | depends_on)
├── confidence (0.0 – 1.0)
│   ├── 0.90–1.00 : Explicit contracts / IaC (OpenAPI ref, proto/gRPC, Terraform resources, Docker Compose depends_on, K8s manifests)
│   ├── 0.70–0.89 : Structured AST/SDK client calls, direct internal HTTP URLs, DB/queue DSN env vars
│   └── 0.40–0.69 : Heuristic env-var / URL strings (*_SERVICE_URL, *_API_BASE)
├── evidence (file_path, line_start, line_end, redacted_snippet, analyzer_name)
├── is_verified (bool — true if confidence >= 0.90 or human-pinned)
└── override_action (none | pinned | suppressed)
```

> [!IMPORTANT]
> **Anti-Stale Golden Rule:** Human overrides live in dedicated tables (`entity_overrides` / `edge_overrides`) and are merged at build/read time. Subsequent automated scans **never wipe** manual corrections and **never block** newly discovered facts.

---

## 6. MVP Scope (In-Scope vs Out-of-Scope)

### In-Scope MVP
1. **Go CLI Scanner (`graphdock scan`)**:
   - Monorepo & polyrepo service boundary detection (`package.json`, `go.mod`, `pyproject.toml`, `Dockerfile`).
   - Automatic ownership from `CODEOWNERS` (plus optional git blame/top-contributor fallback later).
   - Static analyzers:
     - **Contracts & Infra:** OpenAPI/Swagger, `.proto` (gRPC), `docker-compose.yml`, Kubernetes YAML manifests (`Deployment`/`StatefulSet`/`ConfigMap`), Terraform (`.tf` resources).
     - **Languages:** TypeScript/JS, Go, Python (HTTP/gRPC calls, env var refs, DB/queue patterns).
   - Structured JSON output + server push + `--export-backstage` (`catalog-info.yaml`).
2. **Minimal, Fast Web UI (Next.js / React)**:
   - Service Catalog table with filters (team, runtime, orphan/no-owner, fan-in/fan-out).
   - Interactive Dependency Graph (upstream & downstream blast-radius explorer).
   - **"Verified Only"** toggle and *confidence* threshold slider.
   - Evidence drawer on edge click + *Confirm / Suppress / Override Owner* actions.
   - Cross-service search (e.g., *"unowned Python services calling `payments-service`"*).
3. **Read-Only MCP Server**:
   - Standard tools for Claude Code, Cursor, and compatible clients:
     - `search_services(query, team?, runtime?, limit?)`
     - `get_service_context(service_id)` (owner, repo, APIs, resources, direct deps)
     - `get_blast_radius(service_id, direction, min_confidence, verified_only, max_depth)`
     - `list_orphans(limit?)`
4. **Cloud Wedge — PR Blast-Radius Bot (GitHub App)**:
   - Compare PR diffs against impacted files, contracts, and downstream services.
   - Post/update a single sticky **informational comment** (`<!-- graphdock-blast-radius -->`) with impacted services, owning teams, confidence badges, unowned-service warnings, and graph deep link.
   - Optional per-repo settings: auto-request review from impacted `CODEOWNERS` or blocking CI check.

### Out-of-Scope MVP (Deferred to v2+)
- Runtime discovery (live Kubernetes cluster agent, AWS/GCP API polling, OpenTelemetry/eBPF tracing).
- GitLab / Bitbucket / Azure DevOps integrations (after GitHub matures).
- Day-0 self-service scaffolding / template generators.
- Full TechDocs portal, Slack incident automation, and FinOps cost-per-service.
- Complex custom RBAC matrices and multi-region enterprise deployment.
- Additional languages (Java/Kotlin, Rust, Ruby, PHP, .NET).

---

## 7. Open-Core Split & Pricing Strategy (PLG)

| Feature | OSS (Apache 2.0) | Cloud Free (PLG) | Cloud Team ($99–$299/mo/org) |
| :--- | :---: | :---: | :---: |
| Go CLI Scanner + Static Analyzers | Included | Included | Included |
| Export `catalog-info.yaml` | Included | Included | Included |
| Web UI Catalog & Interactive Graph | Included (self-host) | Included (up to 10–15 services) | Included (unlimited / tiered) |
| Confidence Score & Evidence Viewer | Included | Included | Included |
| Read-Only MCP Server | Included (local/stdio) | Included | Included (hosted + scoped API tokens) |
| Managed GitHub App (auto-sync) | — | Included | Included |
| PR Blast-Radius Bot & Impact Diff | — | Basic (1–2 repos) | Included + Auto-review & Gate |
| Drift Alerts & Historical Graph Snapshots | — | — | Included |
| Team Workspaces, Audit Log, SSO (SAML/OIDC) | — | — | Included (upper tier / add-on) |

**Pricing Note:** Flat per-organization pricing with no mandatory sales calls avoids the procurement friction mid-market teams hit when evaluating Port or Cortex.

---

## 8. Execution Roadmap (10 Weeks, 1–2 Engineers)

```mermaid
flowchart LR
    M1["Weeks 1–2\nCore Schema &\nGo CLI Scanner (Infra)"]
    M2["Weeks 3–4\nAST Analyzers\n(TS, Go, Python)"]
    M3["Weeks 5–6\nBackend API, Postgres\nGraph & Override Merge"]
    M4["Weeks 7–8\nWeb UI Catalog,\nGraph & Evidence Drawer"]
    M5["Week 9\nRead-Only MCP Server\n& Backstage Export"]
    M6["Week 10\nPR Blast-Radius Bot\n& Private Beta (5 Teams)"]

    M1 --> M2 --> M3 --> M4 --> M5 --> M6
```

*(Live execution status and milestone checklists are maintained in [docs/STATUS.md](./STATUS.md).)*

### Validation Targets Before Scaling
- **Graph Accuracy:** >=85% precision on edges with `confidence >= 0.70` across 3–5 real codebases (open-source microservices demos + beta user repos).
- **Time-to-Value:** Users run `graphdock scan` and view their first interactive dependency map in **<=5 minutes**.
- **Retention / WTP Signal:** At least 3 of 5 beta teams actively use PR blast-radius comments or the MCP server weekly.

---

## 9. Key Risks & Mitigations

| Risk | Impact | Mitigation |
| :--- | :--- | :--- |
| **False positives / noisy graphs** | Developers lose trust immediately and abandon the tool. | Separate *confidence scores*, require file/line *evidence*, default-filter high-confidence/verified edges, and offer *Suppress*. |
| **Scope creep (rebuilding all of Backstage)** | A 1–2 person team burns out before the wedge is sharp. | Lock focus on one loop: **Scan → Accurate Graph → PR Blast-Radius / MCP**. Defer scaffolder, TechDocs, and runtime agents to v2. |
| **Security friction / repo-access reluctance** | Stalls during mid-market security review. | Lead with the **local/CI metadata-only CLI runner**; offer the Cloud GitHub App as a convenience option. |
| **OSS commoditization** | Competitors wrap the scanner as a SaaS. | Keep core Apache 2.0 to drive fast adoption; monetize team workflows (PR bot, drift history, hosted MCP, SSO/RBAC). |
| **Monorepo vs polyrepo boundaries** | Entire monorepo misdetected as a single service. | Support workspace markers (`pnpm`/`nx`/`turborepo`/`go.work`/multi-Dockerfile) plus simple boundary overrides. |

---

## 10. Validation Next Steps

*(Steps 3's technical spike is complete in `cmd/graphdock` and `examples/acme-shop`; see [docs/STATUS.md](./STATUS.md) for current progress.)*

1. **Select 3 real open-source microservices repos** as a *golden benchmark* to measure static analyzer precision (TS/Go/Python + K8s/TF).
2. **Validate messaging with 5–10 engineering leads / staff engineers** at 50–300 dev companies: show a PR blast-radius comment mockup and learn whether they prioritize **PR impact**, **orphan ownership**, or **MCP context**.
3. **Iterate on Milestone 1–4** following the milestone checklists in [docs/STATUS.md](./STATUS.md).
