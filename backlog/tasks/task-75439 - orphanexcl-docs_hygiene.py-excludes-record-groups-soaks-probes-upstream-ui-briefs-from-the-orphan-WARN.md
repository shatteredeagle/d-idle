---
id: TASK-75439
title: 'orphanexcl: docs_hygiene.py excludes record groups (soaks, probes, upstream, ui briefs) from the orphan WARN'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T20:11:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69239000
card: "orphanexcl"
no_milestone: "from docs/process/orphan-docs-2026-12-22.md (card orphandocs); coordinator: LOW priority, warnings only"
branch: agent/orphanexcl
lane: next
verified: U
owns:
  - "tools/ci/docs_hygiene.py"
  - "tools/ci/test_docs_hygiene.py"
exclusive: []
contracts: []
result: "docs_hygiene.py skips ORPHAN_SKIP_PREFIXES (soaks, probes, upstream, ui briefs); orphan WARNs 136 -> 67; verified offline, not live"
evidence: "python3 -I tools/ci/test_docs_hygiene.py and test_docs_hygiene_statusdiff.py OK; docs_hygiene.py before/after; merge 2210fc50f4 of agent/orphanexcl on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Warnings only; not an owner priority. Evidence: docs/process/orphan-docs-2026-12-22.md (branch agent/orphandocs). Run only when nothing from the owner's three priorities is available.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/docs_hygiene.py skips an orphan path-prefix list (soaks, probes, upstream, ui redesign briefs: 69 of the 135 WARNs) with a test; research, process, proposed contracts and top-level fix notes stay checked
<!-- AC:END -->
