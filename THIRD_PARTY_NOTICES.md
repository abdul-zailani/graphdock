# Third-Party Notices

This repository includes workspace agent skills under `.agents/skills/` that were adapted from open-source repositories. All adapted upstream skills are licensed under the **MIT License**.

## 1. samber/cc-skills-golang
- **Repository:** https://github.com/samber/cc-skills-golang
- **License:** MIT License (Copyright (c) 2026 Samuel Berthe)
- **Adapted skills:**
  - `.agents/skills/golang-cli/`
  - `.agents/skills/golang-project-layout/`
  - `.agents/skills/golang-testing/`
  - `.agents/skills/golang-security/`
- **Modifications:** Normalized YAML frontmatter to Antigravity `SKILL.md` format (`name`, `description`) and added attribution footers.

## 2. microsoft/postgres-skills
- **Repository:** https://github.com/microsoft/postgres-skills
- **License:** MIT License (Copyright (c) 2025 Microsoft Corporation)
- **Adapted skills:**
  - `.agents/skills/postgresql-best-practices/`
  - `.agents/skills/pg-graph/`
- **Modifications:** Normalized YAML frontmatter, removed Azure-specific / HorizonDB / Neo4j migration sections and references (`azure-*`, `horizondb-*`, `neo4j-*`), retained vendor-neutral PostgreSQL and graph references, and added GraphDock MVP notes and attribution footers.

## 3. github/awesome-copilot
- **Repository:** https://github.com/github/awesome-copilot
- **License:** MIT License (Copyright GitHub, Inc.)
- **Adapted skills:**
  - `.agents/skills/go-mcp-server-generator/`
  - `.agents/skills/mcp-implementation-security-review/`
- **Modifications:** Normalized YAML frontmatter to Antigravity `SKILL.md` format and added attribution footers.

## Original GraphDock Skills
The following files are original to GraphDock (Apache License 2.0):
- `AGENTS.md`
- `.agents/skills/graphdock-analyzer/`
- `.agents/skills/graphdock-blast-radius/`
- `.agents/skills/session-handoff/`

## Trademarks

Backstage is a registered trademark of The Linux Foundation. GraphDock is an independent project and is not affiliated with, sponsored by, or endorsed by The Linux Foundation or the Cloud Native Computing Foundation (CNCF). Any references to Backstage or `apiVersion: backstage.io/v1alpha1` are solely for factual architectural comparison and one-way interoperability export (`graphdock export-backstage`).

All other product, company, and project names mentioned in documentation (such as Port, Cortex, OpsLevel, Roadie, Riftmap, Spotify, GitHub, Claude, and Cursor) are trademarks or registered trademarks of their respective owners.

---

### MIT License Summary

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
