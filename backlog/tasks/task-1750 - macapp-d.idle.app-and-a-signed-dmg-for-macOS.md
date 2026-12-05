---
id: TASK-1750
title: 'macapp: d.idle.app and a signed dmg for macOS'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-04T22:00:00Z'
updated_date: '2026-12-04T22:00:00Z'
labels:
  - ops
  - feature
dependencies: []
priority: high
ordinal: 750000
card: "macapp"
no_milestone: "follows macsign line"
branch: agent/macapp
lane: next
verified: U
owns:
  - "tools/macapp.sh"
  - "tools/macapp_test.sh"
  - "cmd/didleapp"
  - "release/macos/Info.plist.in"
  - "tools/macsign.sh"
  - ".github/workflows/didle-release.yml"
  - "docs/research/mac-installer-2026-12-04.md"
  - "docs/probes/mac-app-2026-12-04.md"
evidence: "go test ./cmd/didleapp (install, refresh, floor, busy, refusals); tools/macapp_test.sh ok; on the Mac: Developer ID signed app and dmg verify, app launched headless from the working copy with d2d in game, refresh keeps data, autostart plist (docs/probes/mac-app-2026-12-04.md)"
result: "d.idle.app (Go launcher + signed bundle in Resources) in a dmg with an Applications link; first run copies the bundle to ~/Library/Application Support/d.idle/bundle and the existing updater works on that copy; a newer app refreshes the copy and keeps data/. tools/macapp.sh builds and signs inside-out (Developer ID, hardened runtime), CI mac-sign builds the dmg (still off). Verified live on the Mac: signing, dmg, install, in-game start, refresh, autostart plist. NOT verified: notarization and stapling (the notary profile didle-notary is not found in the Mac user login keychain, in the GUI session either), Gatekeeper acceptance, Finder launch (an unnotarized app hung in dyld when started from Terminal in the GUI session), the CI job."
exclusive: []
contracts: []
controls: "version compare via internal/selfupdate; never downgrades the working copy; never replaces an instance in use; data/ is moved by rename only"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-04, a real Mac installer for rc1 (0.1.5). Done when: a notarized, stapled dmg with d.idle.app builds in CI and passes Gatekeeper (design in docs/research/mac-installer-2026-12-04.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d.idle.app launcher with working-copy install and refresh (unit tests)
- [x] #2 tools/macapp.sh builds, signs and wraps the app and a dmg (dry-run test; Developer ID signing proven on the Mac)
- [x] #3 CI job mac-sign builds the app and dmg (off; YAML and bash -n only)
- [ ] #4 Notarization and stapling of the app and dmg (live check: needs the notary profile on the Mac)
<!-- AC:END -->
