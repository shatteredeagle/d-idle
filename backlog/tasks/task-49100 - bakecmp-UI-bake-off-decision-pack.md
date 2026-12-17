---
id: TASK-49100
title: 'bakecmp: UI bake-off decision pack'
status: Done
assignee:
  - live-agent
created_date: '2026-12-11T02:00:00Z'
updated_date: '2026-12-11T02:00:00Z'
labels:
  - research
  - docs
  - lane-ui
dependencies: []
priority: medium
ordinal: 4910000
card: "bakecmp"
no_milestone: "one-off decision pack for the owner's app toolkit choice (natively drawn UI, 2026-12-10), compares the Flutter, Slint and Gio bake-off entries"
branch: agent/bakecmp
lane: next
verified: offline
owns:
  - "docs/research/bake-off-comparison-2026-12-10.md"
exclusive: []
contracts: []
evidence: "the nine bake-off PNGs looked at one by one; the three write-ups and results.tsv read; Linux against Mac pixel differences recomputed from the entries' raw renders with one threshold tool (>0, >2, >8, >16 levels); no builds run; no repo code changed"
result: "Decision pack for the UI toolkit: ranked Slint, Flutter (close), Gio; executive summary with three risks, visual critique and 1-5 scores of the nine pictures (totals a tie: 61, 62, 59 of 75), measured table with recomputed cross-OS pixel differences (Slint 0 to 0.002%, Gio 38-41% at 1-2 levels and 1.7-3.2% above 2, Flutter survey spike 5.1% above 2, max 225), architecture per toolkit, staged N1 plan with gates and kill criteria, a one-day Mac second opinion, eight owner decisions. Docs only; nothing verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner compares Flutter, Slint and Gio for the natively drawn app window. This card writes the decision pack: a ranked recommendation, a design review of the nine pictures, a measured comparison, the architecture each implies, a staged plan for the winner and the decisions left to the owner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 docs/research/bake-off-comparison-2026-12-10.md opens with a one-page executive summary: ranked recommendation, reasons, three honest risks
- [x] #2 Visual critique of all nine PNGs with 1-5 scores on five dimensions per view per entry
- [x] #3 Measured comparison table from the three write-ups, with cross-OS pixel differences recomputed on common thresholds
- [x] #4 Architecture per toolkit, staged plan with gates and kill criteria, second-opinion step, owner decisions; leakcheck and preflight clean
<!-- AC:END -->
