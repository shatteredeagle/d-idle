---
id: TASK-15610
title: 'macdmg: attach the notarized Mac dmg to the didle draft release'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-07T22:00:00Z'
updated_date: '2026-12-07T22:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 734100
card: "macdmg"
no_milestone: "follows macrelease line"
branch: agent/macdmg2112
lane: parked
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): needs a tagged didle release build where mac-sign ran; reopen at the next tagged release"
live_check: "On the next tagged didle release build where mac-sign ran: the build job places d.idle-<version>.dmg in didle-out and in SHA256SUMS, and tools/didle-release-files.sh passes with 8 files in the draft job; success: the draft release lists the dmg and the checksum line matches. (release.json is 0.1.10 rc; the owner has not run a notarized Mac download yet.)"
verified: offline
owns:
  - ".github/workflows/didle-release.yml"
  - "docs/standalone-macos.md"
  - "tools/didle-release-files.sh"
  - "tools/didle-release-files_test.sh"
  - "tools/ci/scripts.sh"
evidence: "bash tools/didle-release-files_test.sh ok (6/7/8 sets, dmg checksum mismatch, wrong name, unsummed dmg, dmg without mac); actionlint v1.7.7 clean (no shellcheck installed); bash -n of every run block"
result: "Owner decision 2026-12-07: the build job downloads didle-mac-app when mac-sign ran, places d.idle-<version>.dmg in didle-out and sums it in SHA256SUMS (not a manifest asset: MANIFEST.json bytes unchanged); the draft job checks the set with tools/didle-release-files.sh (6 without Mac, 7 with the tar.gz, 8 with the dmg; SHA256SUMS names exactly the summed files and matches) and attaches it. docs/standalone-macos.md now says Developer ID signed and notarized since 0.1.5, dmg, Apple silicon, macOS 15+. NOT verified live: the workflow has not run; needs a dry run on a throwaway tag."
exclusive: []
contracts: []
board_note: "agent/macdmg2112 card merged to origin/main (ce84566dae, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-07, the notarized Mac dmg must be attached to the release draft by the workflow. Done when: the draft carries d.idle-<version>.dmg when mac-sign ran, listed in SHA256SUMS, not in the manifest, and the no-Mac draft is unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 build adds the dmg to didle-out and SHA256SUMS only when mac-sign ran; MANIFEST.json unchanged
- [x] #2 draft enforces 6/7/8 files and the dmg checksum line, via a tested script
- [x] #3 docs/standalone-macos.md states the signed, notarized, dmg truth
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
