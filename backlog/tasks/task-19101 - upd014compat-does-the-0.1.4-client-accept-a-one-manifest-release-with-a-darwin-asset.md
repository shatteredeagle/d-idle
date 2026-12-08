---
id: TASK-19101
title: 'upd014compat: does the 0.1.4 client accept a one-manifest release with a darwin asset'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-08T13:10:00Z'
labels:
  - docs
  - probe
dependencies: []
priority: medium
ordinal: 15004100
card: "upd014compat"
no_milestone: "offline probe for update path design D2"
branch: agent/upd014compat
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/manifest-014-compat-2026-12-08.md"
exclusive: []
result: "0.1.4 client REJECTS a manifest with a darwin entry (unknown os darwin; signature still verifies); run offline against the 0.1.4 tag parser, see docs/probes/manifest-014-compat-2026-12-08.md."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Probe run against the 0.1.4 tag parser, result documented
<!-- AC:END -->
