---
id: TASK-75983
title: >-
  ghmac: build the Mac window (ui-mac) on a GitHub-hosted macos-15 runner for
  0.1.11; exact workflow patch prepared for the owner
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T18:39:00Z'
updated_date: '2026-12-27T19:16:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69442000
card: "ghmac"
no_milestone: "0.1.11 release path, ops"
branch: agent/ghmac
lane: next
verified: U
owns:
  - "docs/process/ghmac-ui-mac-2026-12-27.md"
  - "docs/process/ghmac-ui-mac.patch"
exclusive: []
contracts: []
result: "Prepared, not applied: patch + doc for the owner (hosted macos-15 for ui-mac, no secret needed, failure with DIDLE_UI_PACK on fails the release). Not run live; first hosted run is the owner dry run."
evidence: "git apply --check docs/process/ghmac-ui-mac.patch clean; yaml.safe_load of patched copy ok; no .github edit on branch"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-27 via coordinator: Mac window ships in 0.1.11, built on hosted macos-15. Workflow files are applied by the owner (lane rule), so the card carries the exact patch. Must pass the dry run before the tag. Owner dispatches the dry run and creates the tag; we do not.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc lists what the hosted macos-15 build needs (Flutter setup and pin, ui/tools/mac.sh lab-only parts, codesign/notarize interplay with mac-sign, how the window is packed into the Mac tar/dmg), V/U tagged
- [x] #2 docs/process/ghmac-ui-mac.patch is the exact diff of .github/workflows/didle-release.yml (job ui-mac from labmac-1 to macos-15, DIDLE_UI_PACK kept as the switch), applies cleanly with git apply --check, yaml parses; the Mac About stamp fix is in it or named as a follow-up
- [x] #3 Doc gives the owner commands for apply + dry-run workflow_dispatch + the proof to check (ui-mac green on hosted runner, window files listed in the Mac tar); no .github edit on the branch; tools/preflight-local.sh clean
<!-- AC:END -->
