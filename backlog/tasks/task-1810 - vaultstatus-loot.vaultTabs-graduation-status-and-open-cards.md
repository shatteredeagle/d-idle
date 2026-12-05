---
id: TASK-1810
title: 'vaultstatus: loot.vaultTabs graduation status and open cards'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T14:42:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 761000
card: "vaultstatus"
no_milestone: "follows vaultstatus line"
branch: agent/vaultstatus
lane: next
verified: U
evidence: "docs/probes/vaultflip-2026-11-29.md (clean 2 h windows), docs/probes/darklaunch-ready-town-quests-vault-2026-12-03.md (scenarios RED), code read of tuning_loot.go at didle-v0.1.4"
result: "Status doc: 0.1.4 still has the item-count vault (loot.vaultTabs default 0, tabs dark; both sandboxes run it, clean 2 h windows). Graduation NOT ready: vault.tabs-place and the loot.* tab rows are RED on scenario data faults, vault.tabs-nowhere does not exist, and the image d2d line blocks seeding (item full #-1). Four To Do cards written (vaultscfix, vaultnowhere, vaultverbs, vaultgrad). No scenario was run (no lab tool for it here)."
controls: "none (docs only)"
owns:
  - "docs/probes/vault-tabs-graduation-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 status doc written
<!-- AC:END -->
