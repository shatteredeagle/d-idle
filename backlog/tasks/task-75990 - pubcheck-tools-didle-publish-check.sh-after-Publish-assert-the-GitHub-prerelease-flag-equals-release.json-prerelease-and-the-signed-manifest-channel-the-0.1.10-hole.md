---
id: TASK-75990
title: 'pubcheck: tools/didle-publish-check.sh, after Publish assert the GitHub prerelease flag equals release.json prerelease and the signed manifest channel (the 0.1.10 hole)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T19:17:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69446000
card: "pubcheck"
no_milestone: "option B approved by the owner 2026-12-27 (docs/process/channel-simplification-2026-12-27.md, sections 3-4)"
branch: agent/pubcheck
lane: next
verified: U
result: "tools/didle-publish-check.sh TAG [--repo-dir DIR] [--json FILE] compares gh isPrerelease, release.json prerelease and MANIFEST.json channel, fails on a draft or any difference. Not verified live; fake gh only."
evidence: "bash tools/didle-publish-check_test.sh (stable ok, rc ok, 0.1.10 shape fails, draft fails, bad tag fails)"
owns:
  - "tools/didle-publish-check.sh"
  - "tools/didle-publish-check_test.sh"
exclusive: []
contracts: []
updated_date: '2026-12-28 00:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Not on the 0.1.11 tag-build path: run by the owner by hand after pressing Publish (the check cannot run inside the draft job because the flag is flipped by hand at Publish). The checklist step that calls it is added by card previewdocs. Proposed fix of the existing 0.1.10 hole (published non-prerelease, manifest rc): owner step 'gh release edit didle-v0.1.10 --prerelease' after confirming; stable installs then skip it in pick (fetch.go:230) instead of getting ErrChannel (admit.go:43). Outward-facing, owner decides.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Script takes a tag, reads gh release view isPrerelease, release.json at the tag, and the MANIFEST.json channel; exits 1 and says which differ; shell test with fake gh output (stable ok, rc ok, 0.1.10 shape fails); preflight clean
<!-- AC:END -->
