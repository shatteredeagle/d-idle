---
id: TASK-48400
title: 'bake-slint: UI bake-off, the Slint entry'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-11T00:45:00Z'
updated_date: '2026-12-11T00:45:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4840000
card: "bake-slint"
no_milestone: "one-off bake-off entry for the owner's app toolkit decision (natively drawn UI, 2026-12-10), sibling of the Flutter and Gio entries"
branch: agent/bake-slint
lane: next
verified: U
owns:
  - "docs/research/bake-off-slint-2026-12-10.md"
  - "docs/research/data/bake-slint/**"
exclusive: []
contracts: []
evidence: "scratch Rust crate outside the repo (Slint 1.19.1, software renderer, headless PNG at 1280x800); the three views rendered twice each with equal sha256; the same crate built and rendered on the lab Mac; the winit window build started on a private Xvfb display; sources copied under docs/research/data/bake-slint/src; no repo code changed"
result: "PENDING"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner wants a natively drawn app window and compares Flutter, Slint and Gio by pictures of the same first slice: Live (hero card, quest strip with the training info row and the Den of Evil Start button, orders, activity log), Vault (tabs, virtualised 2000-item grid with rarity colours, Diablo-style tooltip, identify/sell/tidy) and the Quest board (state chips, Start, step progress). This card is the Slint entry: a polished design of its own, rendered headless, with honest measurements.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [ ] #1 Three 1280x800 PNGs (Live, Vault with a real hover tooltip, Quest board) under docs/research/data/bake-slint/, each under 250 KB
- [ ] #2 Determinism: each view rendered twice with equal sha256; Linux against the lab Mac compared and reported
- [ ] #3 Measurements recorded: agent time, lines and files, grid render time, binary size, cold start, preview, hard parts, free parts, accessibility, Go core client sketch, licence, agent-friendliness
- [ ] #4 Small source copy and bundled font licences in the repo; leakcheck and preflight clean
<!-- AC:END -->
