---
id: TASK-99
title: 'fid-lowvalue: model-check: low-value deviations and unreachable rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-07T18:04:00Z'
labels:
  - bot
  - model-check
  - d2d-monsters
  - d2d-skills
  - d2d-time
  - fidelity
  - parked
milestone: m-2
dependencies: []
priority: low
ordinal: 97000
card: "fid-lowvalue"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/fid/fid-lowvalue.md"
exclusive: []
contracts: []
result: "obsolete: one-line reasons for low-value matrix rows add nothing under ADR 0023 (rules are run on demand); its PR03 trigger (T4 clear Act 1) is now gate G1 work. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "docs/adr/0023-fidelity-by-rule-differentials.md; release/gates.json"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Fidelity matrix rows: SK10 SK15 ME05 EN02 PR03. Method/kind: d2d-measure. Live game (host time): no. Size: S. Fix: none; documented, not fixed (matrix open question 2: no gated metric changes). Dependencies: none. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Per row write the one-line reason it changes no gated metric: Static Field legacy only (SK10), skills the...; Re-open PR03 when T4 'clear Act 1' starts (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per row write the one-line reason it changes no gated metric: Static Field legacy only (SK10), skills the bot never casts (SK15), merc life regen/auras before Act 2 (ME05), RNG streams differ by design (EN02), Cain/Tristram skipped until T4 (PR03) (obsolete: one-line reasons for low-value matrix rows add nothing under ADR 0023 (rules are run on demand); its PR03 trigger (T4 clear Act 1) is now gate G1 work)
- [x] #2 Re-open PR03 when T4 'clear Act 1' starts (obsolete: one-line reasons for low-value matrix rows add nothing under ADR 0023 (rules are run on demand); its PR03 trigger (T4 clear Act 1) is now gate G1 work)
<!-- AC:END -->
