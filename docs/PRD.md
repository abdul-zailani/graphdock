# Blueprint Produk & PRD: Zero-YAML Auto-Discovery Service Catalog & Live Dependency Graph

> [!NOTE]
> Dokumen ini disusun dari hasil wawancara `/grill-me` (4 putaran) sebagai kesepakatan desain awal sebelum penulisan kode. Nama produk masih menggunakan placeholder (**GraphDock** — bisa diganti kapan saja).

---

## 1. Latar Belakang & Celah Backstage.io

Backstage.io adalah *framework* open-source yang kuat, tetapi bukan produk siap pakai. Untuk tim mid-market (50–300 developer), ada empat celah utama yang paling sering dikeluhkan dan dicari solusinya:

| Celah di Backstage.io | Dampak Nyata di Tim Mid-Market | Solusi Produk Kita |
| :--- | :--- | :--- |
| **Framework DIY dengan TCO tinggi** | Butuh tim TypeScript/React khusus (2–3+ engineer) untuk setup, plugin, dan menghadapi *breaking changes* upgrade. | **Produk standalone siap pakai** (single Go binary untuk self-host / Cloud SaaS 5 menit jalan). |
| **YAML manual (`catalog-info.yaml`) cepat basi** | Dependency graph dan metadata *stale* karena developer tidak sempat merawat file YAML manual. Model data & `dependsOn` kaku. | **Auto-discovery zero-YAML** dengan typed edges, confidence score, dan bukti sumber (*evidence*). |
| **Kurang kuat di Day-2 / dampak perubahan** | Bagus untuk Day-0 (membuat repo baru), lemah untuk menjawab *"kalau saya ubah API/DB ini, siapa yang kena?"* sebelum rilis. | **PR Blast-Radius Check** langsung di GitHub PR dengan pemilik tim terdampak & link ke graph. |
| **Belum AI-agent / MCP-native sejak awal** | AI coding agent (Claude Code, Cursor, dll.) tidak otomatis tahu topologi service, kontrak, dan ownership organisasi. | **Read-only MCP server** bawaan sejak MVP agar AI agent dapat meng-query graph secara aman. |

---

## 2. Posisi Pasar & Diferensiasi

| Pemain | Fokus Utama | Kelemahan / Celah untuk Target Kita |
| :--- | :--- | :--- |
| **Backstage.io** | Framework IDP open-source | TCO maintenance tinggi, YAML manual, model relasi kaku. |
| **Roadie / Spotify Portal** | Managed Backstage | Menghilangkan beban infra, tetapi masih mewarisi batasan YAML & plugin Backstage. |
| **Port / Cortex / OpsLevel** | Commercial enterprise IDP | Harga enterprise & sering membutuhkan sales call / kontrak tahunan besar. |
| **Riftmap / static mappers** | Parsed dependency graph | Umumnya tidak menggabungkan PR blast-radius workflow, ekspor Backstage, & MCP server dalam satu paket open-core PLG. |
| **Produk Kita (GraphDock)** | **Auto-discovery + Blast-Radius + MCP** | **Zero-YAML, setup 5 menit, harga flat transparan, privacy-first runner, open-core Apache 2.0.** |

**Target Segmen Utama:** Perusahaan tech mid-market global (**50–300 developer**) yang sudah punya 20–200+ service/repo, merasa Backstage terlalu mahal dirawat, tetapi keberatan dengan harga enterprise Port/Cortex.

---

## 3. Ringkasan Keputusan Desain (`/grill-me`)

| Dimensi | Keputusan Terkunci |
| :--- | :--- |
| **Wedge Utama** | Auto-discovery catalog + live dependency graph tanpa YAML manual |
| **Posisi Ekosistem** | Standalone lightweight IDP (pengganti Backstage tanpa DIY) |
| **Target Pasar** | Mid-market global (50–300 dev) |
| **Kapasitas Tim & Model** | 1–2 orang, Open-core + Managed Cloud SaaS |
| **Strategi Ingestion** | Hybrid bertahap: MVP Git/IaC static scan (zero-agent) → v2 layer K8s/Cloud/OTel runtime |
| **Killer Use Case** | Blast-radius & PR impact check (*"kalau ubah API/DB ini, service & tim mana yang kena?"*) |
| **Cakupan Stack MVP** | GitHub + TS/JS, Go, Python + Docker Compose/K8s manifests + Terraform + OpenAPI/gRPC |
| **Kontrol Data & Migrasi** | Auto-discover default + override ringan di UI + ekspor opsional ke `catalog-info.yaml` |
| **Noise Control** | Confidence score + bukti sumber (*evidence*) + toggle *"verified only"* |
| **Perilaku PR Bot** | Default informational comment (dampak + owner + link graph); opsi auto-request review & blocking check |
| **Privasi Kode** | CLI/runner di jaringan user (kirim metadata graph saja) + opsi GitHub App untuk Cloud SaaS |
| **Lisensi Open-Source** | Apache 2.0 untuk scanner/core; fitur kolaborasi/SSO/PR bot di proprietary/cloud |
| **AI / MCP di MVP** | Ya — read-only MCP server sejak MVP |
| **Tech Stack** | Go (scanner & API backend) + PostgreSQL + React/Next.js (Web UI) |
| **Skema Harga** | PLG transparan: OSS gratis + Cloud Free tier (10–15 service) + flat team pricing ($99–$299/bln/org) |

---

## 4. Arsitektur Sistem

```mermaid
flowchart LR
    subgraph Sources["Sumber Data (MVP)"]
        GH["GitHub Repos\n(TS/JS, Go, Python)"]
        IAC["Infra & Contracts\n(Docker, K8s, TF, OpenAPI, gRPC)"]
    end

    subgraph Ingest["Ingestion Layer (Apache 2.0)"]
        CLI["Local / CI Runner\n(Go Single Binary)\nKirim Metadata Saja"]
        APP["GitHub App\n(Opsi Cloud SaaS)"]
    end

    subgraph Core["Backend Core (Go)"]
        PARSE["Static Analyzers &\nEdge Inference Engine"]
        CONF["Confidence Scorer &\nOverride Merger"]
        API["REST / GraphQL API\n+ Blast-Radius Engine"]
        MCP["Read-Only MCP Server"]
        BOT["PR Blast-Radius Bot\n(Cloud Paid)"]
    end

    DB[("PostgreSQL\nEntities, Typed Edges,\nOverrides, Snapshots")]

    subgraph Clients["Antarmuka"]
        UI["Web UI\n(Next.js / React)"]
        AI["AI Coding Agents\n(Claude, Cursor, dll.)"]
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

### Prinsip Arsitektur Kunci
- **Zero-YAML First:** User tidak perlu menulis `catalog-info.yaml` agar graph muncul. Nilai awal tercapai dalam <5 menit dari satu perintah CLI atau instalasi GitHub App.
- **Privacy-by-Default:** Runner Go mem-parsing AST/manifest di CI/jaringan pelanggan dan hanya mengunggah JSON metadata topologi (nama service, tipe, owner dari `CODEOWNERS`, endpoint, referensi dependency, nomor baris/file bukti) — *source code* tidak pernah dikirim keluar.
- **Single-Binary Self-Hosting:** Scanner & backend Go + PostgreSQL standar (menggunakan `WITH RECURSIVE` CTE untuk traversal *blast-radius* upstream/downstream). Tidak memerlukan Neo4j di MVP sehingga biaya operasional tetap sangat rendah.
- **Kompatibilitas Backstage:** Fitur ekspor opsional menghasilkan `catalog-info.yaml` agar tim yang masih mengevaluasi Backstage tetap nyaman mencoba.

---

## 5. Model Data Inti (Typed Graph dengan Confidence)

Berbeda dari Backstage yang mengunci relasi ke `dependsOn`, model data kita menggunakan **typed edges** dengan tingkat kepastian (*confidence*) dan bukti sumber (*evidence*):

```text
Entity
├── id, org_id, kind (service | library | api | database | queue | cloud_resource | team | external_api)
├── name, repo_url, path, runtime_lang (ts | go | python | ...)
├── owner_team (dari CODEOWNERS / override)
├── metadata (jsonb: versi runtime, framework, tags, annotations)
└── source_state (discovered | overridden | archived)

Edge
├── id, org_id, from_entity_id, to_entity_id
├── relation_type (calls_http | calls_grpc | reads_db | writes_db | publishes_topic | consumes_topic | provisions_infra | depends_package)
├── confidence (0.0 – 1.0)
│   ├── 0.95–1.00 : Kontrak eksplisit / IaC (OpenAPI ref, proto/gRPC, Terraform output/ref, Docker Compose depends_on, K8s Service ref)
│   ├── 0.70–0.85 : AST client call / SDK / ORM terstruktur (fetch/axios/gRPC stub, DSN config)
│   └── 0.40–0.65 : Heuristik env var / URL string (*_SERVICE_URL, *_API_BASE)
├── evidence (file_path, line_range, snippet_hash, analyzer_name, last_seen_at)
├── is_verified (bool — true jika dikonfirmasi manusia atau berasal dari kontrak eksplisit)
└── override_action (none | pinned | suppressed)
```

> [!IMPORTANT]
> **Aturan Emas Anti-Stale:** Override manusia disimpan di tabel terpisah (`entity_overrides` / `edge_overrides`) dan di-*merge* saat query. Scan otomatis berikutnya **tidak pernah menghapus** koreksi manual, dan juga **tidak mengunci** fakta baru yang ditemukan di repo.

---

## 6. Cakupan MVP (In-Scope vs Out-of-Scope)

### ✅ In-Scope MVP (Target Rilis Awal)
1. **Go CLI Scanner (`graphdock scan`)**:
   - Deteksi service boundary (monorepo & polyrepo) dari `package.json`, `go.mod`, `pyproject.toml`, `Dockerfile`.
   - Ownership otomatis dari `CODEOWNERS` (plus fallback git blame/top contributors opsional).
   - Static analyzers:
     - **Kontrak & Infra:** OpenAPI/Swagger, `.proto` (gRPC), `docker-compose.yml`, Kubernetes YAML manifests (Deployment/Service/Ingress/ConfigMap env refs), Terraform (`.tf` resources & outputs).
     - **Bahasa (3 bahasa utama):** TypeScript/JS, Go, Python (HTTP/gRPC clients, env var refs, DB/queue connection patterns).
   - Output JSON terstruktur + push ke server + flag `--export-backstage` (`catalog-info.yaml`).
2. **Web UI Minimal & Cepat (Next.js/React)**:
   - Service Catalog table dengan filter (team, runtime, orphan/no-owner, risk/fan-in).
   - Interactive Dependency Graph (upstream & downstream blast-radius explorer).
   - Toggle **"Verified Only"** & slider ambang *confidence*.
   - Drawer bukti (*evidence*) saat mengklik edge + aksi *Confirm / Suppress / Override Owner*.
   - Query pencarian lintas-service (mis. *"service Python tanpa owner yang memanggil `payments-api`"*).
3. **Read-Only MCP Server**:
   - Endpoints/tools standar untuk Claude Code, Cursor, dll.:
     - `search_services(query, team, runtime)`
     - `get_service_context(service_id)` (owner, repo, APIs, resources)
     - `get_blast_radius(service_id, direction, min_confidence, max_depth)`
     - `list_orphans()`
4. **Cloud Wedge — PR Blast-Radius Bot (GitHub App)**:
   - Saat PR dibuka/diperbarui, bandingkan diff terhadap file/kontrak/service terdampak.
   - Posting **informational comment** berisi: daftar service downstream terdampak, tim pemilik, confidence badge, dan deep-link ke visualisasi graph.
   - Pengaturan per-repo opsional: auto-request review ke CODEOWNER terdampak atau jadikan blocking CI check.

### ❌ Out-of-Scope MVP (Tunda ke v2+)
- Runtime discovery (Kubernetes live cluster agent, AWS/GCP API polling, OpenTelemetry/eBPF tracing).
- GitLab / Bitbucket / Azure DevOps integration (tambahkan setelah GitHub matang).
- Self-service scaffolding / Day-0 template generator (bukan wedge utama).
- TechDocs full portal / Slack incident automation / FinOps cost-per-service.
- Custom RBAC matrix kompleks & multi-region enterprise deployment.
- Bahasa tambahan (Java/Kotlin, Rust, Ruby, PHP, .NET).

---

## 7. Open-Core Split & Strategi Harga (PLG)

| Fitur | OSS (Apache 2.0) | Cloud Free (PLG) | Cloud Team ($99–$299/bln/org) |
| :--- | :---: | :---: | :---: |
| Go CLI Scanner + Static Analyzers | ✅ | ✅ | ✅ |
| Export `catalog-info.yaml` | ✅ | ✅ | ✅ |
| Web UI Catalog & Interactive Graph | ✅ (self-host) | ✅ (s.d. 10–15 service) | ✅ (unlimited / tiered) |
| Confidence Score & Evidence Viewer | ✅ | ✅ | ✅ |
| Read-Only MCP Server | ✅ (lokal/stdio) | ✅ | ✅ (hosted + API token scoped) |
| Managed GitHub App (auto-sync) | — | ✅ | ✅ |
| PR Blast-Radius Bot & Impact Diff | — | Basic (1–2 repo) | ✅ + Auto-review & Gate |
| Drift Alerts & Historical Graph Snapshots | — | — | ✅ |
| Team Workspaces, Audit Log, SSO (SAML/OIDC) | — | — | ✅ (tier atas / add-on) |

**Catatan Strategi Harga:** Harga flat per organisasi tanpa *call sales* untuk menghindari friksi pengadaan (*procurement*) yang dialami mid-market saat mengevaluasi Port/Cortex.

---

## 8. Roadmap Eksekusi MVP (10 Minggu, 1–2 Orang)

```mermaid
flowchart LR
    M1["Minggu 1–2\nCore Schema &\nGo CLI Scanner (Infra)"]
    M2["Minggu 3–4\nAST Analyzers\n(TS, Go, Python)"]
    M3["Minggu 5–6\nBackend API, Postgres\nGraph & Override Merge"]
    M4["Minggu 7–8\nWeb UI Catalog,\nGraph & Evidence Drawer"]
    M5["Minggu 9\nRead-Only MCP Server\n& Backstage Export"]
    M6["Minggu 10\nPR Blast-Radius Bot\n& Private Beta (5 Tim)"]

    M1 --> M2 --> M3 --> M4 --> M5 --> M6
```

### Target Validasi Sebelum Scaling
- **Akurasi Graph:** ≥85% precision pada edge dengan `confidence >= 0.70` di 3–5 codebase nyata (open-source microservices demo + repo beta user).
- **Time-to-Value:** User berhasil menjalankan `graphdock scan` dan melihat peta dependency interaktif pertama dalam **≤5 menit**.
- **Sinyal Retensi / WTP:** Minimal 3 dari 5 tim beta aktif memakai komentar PR blast-radius atau MCP server setiap minggu.

---

## 9. Risiko Utama & Mitigasi

| Risiko | Dampak | Mitigasi |
| :--- | :--- | :--- |
| **False-positive / noise di graph** | Developer langsung tidak percaya dan meninggalkan tool. | Pisahkan *confidence score*, wajib tampilkan *evidence* file/baris, default filter *high-confidence/verified*, dan sediakan tombol *Suppress*. |
| **Scope creep (mencoba jadi Backstage penuh)** | Tim 1–2 orang kehabisan waktu sebelum produk tajam. | Kunci fokus pada 1 loop: **Scan → Graph Akurat → PR Blast-Radius / MCP**. Tunda scaffolder, TechDocs, dan runtime agent ke v2. |
| **Friksi keamanan / enggan kasih akses repo** | Gagal di security review mid-market. | Jadikan **CLI runner lokal (metadata-only)** sebagai jalur utama yang aman; GitHub App Cloud ditawarkan sebagai opsi praktis. |
| **Monopoli / persaingan OSS** | Kompetitor membungkus scanner jadi SaaS. | Core memakai Apache 2.0 untuk memacu adopsi cepat; monetisasi fokus pada workflow tim (PR bot, historical drift, hosted MCP, SSO/RBAC). |
| **Akurasi monorepo vs polyrepo** | Batas service salah terdeteksi (1 monorepo dianggap 1 service). | Berikan deteksi workspace (`pnpm`/`nx`/`turborepo`/`go.work`/multi-Dockerfile) sejak Minggu 1 plus override batas service yang mudah. |

---

## 10. Langkah Validasi Berikutnya (Sebelum Coding Penuh)

1. **Tentukan 3 repo microservices open-source besar** sebagai *golden benchmark* untuk menguji presisi static analyzer (TS/Go/Python + K8s/TF).
2. **Validasi pesan nilai ke 5–10 engineering lead / staff engineer** tim 50–300 dev: tunjukkan mockup komentar PR Blast-Radius & tanya apakah mereka lebih dulu butuh **PR impact**, **orphan ownership**, atau **MCP context**.
3. **Buat spike teknis 3–5 hari**: Go CLI scanner yang membaca 1 repo polyglot dan menghasilkan JSON `entities` + `edges` lengkap dengan `confidence` & `evidence`, lalu tampilkan di UI graph sederhana.
