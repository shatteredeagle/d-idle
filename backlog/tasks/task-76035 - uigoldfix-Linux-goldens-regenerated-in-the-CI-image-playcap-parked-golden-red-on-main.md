---
id: TASK-76035
title: 'uigoldfix: Linux goldens regenerated in the CI image; playcap parked golden red on main'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T00:09:00Z'
labels:
  - docs
  - bug
  - lane-ui
dependencies: []
priority: high
ordinal: 69460000
card: "uigoldfix"
serves: infra
no_milestone: "red ui job on main run 52190920154 (owner-relayed coordinator ask 2026-12-27)"
branch: agent/uigoldfix
lane: next
verified: U
owns:
  - "ui/test/goldens/linux"
  - "tools/ci/ui-goldens-regen.sh"
  - "docs/ui-linux-build.md"
exclusive: []
partial: true
partial_reason: "the ui job green on a branch run needs a pushed branch; agents cannot push"
result: "tools/ci/ui-goldens-regen.sh added; run on the worker host (docker). Hypothesis held: the committed playcap_parked_60.png also failed in debian:13 (box-made). Regenerated in debian:13; playcap_running unchanged; GOLDEN_STRICT=1 flutter test test/playcap_golden_test.dart passes in debian:13 and in ubuntu:24.04. Box 2 partial: the ui job on a pushed branch run is not verifiable by an agent (no push). Not run: the other goldens in the image."
evidence: "labrun <worker host> -- tools/ci/ui-goldens-regen.sh --check test/playcap_golden_test.dart (2 pass, debian:13 and UI_GOLDENS_IMAGE=ubuntu:24.04)"
contracts: []
updated_date: '2026-12-28 01:22'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CI ui job on main (run 52190920154, head f69e195c89) failed ONE test: playcap_golden_test 'parked': Golden playcap_parked_60.png pixel diff 0.21% (1152px). 584 passed. Cause (hypothesis, U): the golden was generated on the box's Linux, not the debian:13 CI image. At risk on unmerged branches (box-made goldens): live_unlocks_1280/800 + unlock_chip (nextunlockchip), vault_bulk_* (tidynative), builds_by_hand (ptsnative), onboarding_welcome (firstrunnative), capresume goldens.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/ui-goldens-regen.sh regenerates Linux goldens inside the same debian:13 image CI uses (docker via labrun on a worker host, never local docker build on the small dev box)
- [ ] #2 playcap_parked_60.png regenerated in that image; ui job green on a branch run; docs/ui-linux-build.md says how and that box-made Linux goldens are not valid
<!-- AC:END -->
