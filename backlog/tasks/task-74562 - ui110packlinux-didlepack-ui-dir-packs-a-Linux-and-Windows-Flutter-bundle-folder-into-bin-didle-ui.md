---
id: TASK-74562
title: >-
  ui110packlinux: didlepack --ui-dir packs a Linux and Windows Flutter bundle
  folder into bin/didle-ui/
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T18:17:00Z'
updated_date: '2026-12-15T22:41:00Z'
labels:
  - ops
  - feature
  - lane-ship
dependencies: []
priority: high
ordinal: 68831000
card: "ui110packlinux"
no_milestone: "0.1.10 UI in the downloads (owner decision 2026-12-14), plan card 3"
branch: agent/packlinux
lane: now
verified: live
evidence: "didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md); go test ./cmd/didlepack ; earlier: didle-release dry run 12, GitHub run 49707544490 (success: ui-linux, ui-mac, ffmpeg-mac, mac, build; docs/releases/0.1.10.md); go test ./cmd/didlepack ; earlier: merged via queue #3342 (commit d45846a, 2026-12-15); not verified live"
result: "merged, not verified live; no real UI build was packed. Fake Flutter folders only: linux tar and windows zip pack and extract through the updater extractor, exec bit kept, symlink and missing-binary refusals. | Cleanup 2026-12-20 (bclean-verify7): real UI bundle packed: the Linux and Mac tars of dry run 12 hold bin/didle-ui/ (file lists VERIFIED in docs/releases/0.1.10.md) | Cleanup 2026-12-20 (bclean-verify7): real UI bundle packed: the Linux and Mac tars of dry run 12 hold bin/didle-ui/ (file lists VERIFIED in docs/releases/0.1.10.md)"
owns:
  - "cmd/didlepack/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/research/ui-in-0.1.10-packaging-plan-2026-12-14.md section 5 and card 3: --ui-dir today requires --os darwin and checks Contents/Info.plist, so the Linux and Windows downloads cannot carry the UI. Cards 1, 2, 4 and 5 (ui110a, b, c, uiworkflow) are merged. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didlepack --ui-dir accepts --os linux and --os windows: the dir is a Flutter bundle folder (didle-ui, lib/, data/), copied to bin/didle-ui/ in the tar/zip with exec bits kept, a provenance line, and any symlink refused with an error naming the path; the darwin .app path is unchanged
- [x] #2 tests in cmd/didlepack cover linux and windows folder packing, a symlink refusal, exec bit kept, and a missing didle-ui binary; go test -count=1 -short -p 1 ./cmd/didlepack ./internal/didleupdate passes; GOOS=windows go vet ./cmd/didlepack ./internal/didleupdate
<!-- AC:END -->
