---
id: TASK-76107
title: 'armsdb: derived arm database spike'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T23:13:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 69492000
card: "armsdb"
serves: "infra"
no_milestone: "lab data index spike"
branch: agent/armsdb
lane: next
verified: U
owns:
  - "tools/provingground/armsdb.py"
  - "tools/provingground/armsdb_test.py"
  - "docs/probes/armsdb-spike-2026-12-28.md"
exclusive: []
contracts: []
result: 'spike built, 167 of 168 published cells reproduced by SQL (one published median wrong), recommend keep as derived file; not verified live (offline read of the corpus, no game)'
evidence: 'python3 -I tools/provingground/armsdb.py build + query lever/g1; python3 -m unittest tools/provingground/armsdb_test.py; docs/probes/armsdb-spike-2026-12-28.md'
updated_date: '2026-12-28 23:14'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One-day spike; keep only if published numbers reproduce exactly. Done when the probe doc has the comparison and a recommendation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 armsdb.py builds the SQLite file from the corpus and its unit test passes
- [x] #2 published lever and G1 necro numbers compared by SQL, verdict written
<!-- AC:END -->
