---
id: TASK-76292
title: 'provedocs: round 2 cleanup of process docs and lane files against the 2027-01-01 owner decisions'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T18:37:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 69562000
card: "provedocs"
serves: "infra"
no_milestone: "owner decision cleanup"
branch: agent/provedocs
lane: next
verified: U
evidence: "tools/preflight-local.sh; python3 tools/backlog/check.py; docs only, not verified live"
allow-adr: true
owns:
  - "docs/process"
  - "docs/contracts"
  - "lanes"
  - "backlog/tasks"
  - "docs/decisions.md"
  - "docs/adr"
  - "GLOSSARY.md"
  - "AGENTS.md"
  - "docs/backlog-howto.md"
  - "docs/adaptive-save.md"
  - "docs/d2d-deviations.md"
  - "docs/diffready.md"
  - "docs/invariants.md"
  - "docs/research/devctl-exit-plan-2026-12-19.md"
  - "docs/cheats.md"
  - "docs/plan/STATUS.md"
  - "docs/ci.md"
  - "docs/operator.md"
  - "docs/standalone-quickstart.md"
  - "docs/roadmap-fable.md"
result: "Round 5 (records half, final fix round): recorded the knob freeze (AGENTS.md Doc rules, docs/backlog-howto.md, lanes/*/CLAUDE.md, decisions.md 2027-01-02 section with the systemic review, merc, chicken and G1 attempt 4 lines), Q11/Q17/Q18 resolved text in ADRs 0009, 0011, 0015 and the index, ScenarioRunner per-PR go and one counting rule in AGENTS.md and lanes/decomp, plus the S2 and S3 pointers in decisions.md, ADRs and README, GLOSSARY, STATUS and lane files; knob count before and after: 0 and 0 (docs only). Left for the owner or a code card: S2-09, S2-35, S2-39, S2-42, S2-43, S2-44. Docs only, not verified live. Round 4 (records half): S1 applied in AGENTS.md (Freeze per-act rule, characters), lanes/bot, STATUS, cheats, decisions.md (Q11 line, stale not-done lines), GLOSSARY, ADR pointers; the 2027-01-02 owner decisions (Q11, Q15, Q17, Q18, Q21, Q23, scenario runner program) recorded in docs/decisions.md; owns widened to docs/cheats.md and docs/plan/STATUS.md. Docs only, not verified live. Round 3: merged agent/provedec into this branch (labels-and-claims conflict resolved, GENERATED row plus provedec CHEATED wording); leftovers applied (diffready banner Q7, shim row R10 in d2d-deviations Q9, lab-rules notes Q16, invariants Hard line Q19, verify-methods CHEATED wording, adaptive-save window, devctl plan marked decided, decisions.md index trims D1-10). Docs only, not verified live. Owns widened to the decisions, ADR and guarded files named above (pre-approved). Round 2: Applied the 2027-01-01 audit findings for process docs, contracts prose, lane files and two cards (docs only, not verified live). Owns widened to: docs/process, docs/contracts, lanes, backlog/tasks. Open points: Q9 shim list, Q15, Q21, Q23, Q12/Q18/Q20 (records worker), #1245 question. Round 4 finish: merged provedocs-b; owns widened to docs/ci.md, docs/operator.md, docs/standalone-quickstart.md and docs/roadmap-fable.md (changed by TASK-76311); decisions.md gained the 2027-01-02 round 4 additions section (P1-12, P2-4, P2-6, P2-16, P3-12, P3-13, P3-14, P3-34, rcdrop answers, Orrery pilot, naming execution, scenario runner post rule); S3 text fixes P2-25, P3-19, P1-26. Not verified live (docs only)."
exclusive: []
contracts: []
updated_date: '2027-01-01 20:51'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 S1 findings in process docs, lane files and task cards applied
- [x] #2 S2 and S3 findings for process docs and contracts applied
- [x] #3 Owner questions left open and listed in the result
<!-- AC:END -->
