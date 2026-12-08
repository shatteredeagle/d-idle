# 0.1.4 client vs a one-manifest release with a darwin asset (2026-12-08)

Question (update path design D2, user chose ONE MANIFEST.json): does the
`didle-v0.1.4` client accept a MANIFEST.json that also lists darwin/arm64?

## Verdict: FAIL. The 0.1.4 client rejects it; Linux and Windows would not update.

## Method (VERIFIED LIVE where run)
Read `internal/didleupdate/{manifest,keys,fetch}.go` at tag `didle-v0.1.4`
(read-only worktree, since removed), then ran a throwaway Go test there (not
committed) on the real 0.1.4 and 0.1.5 MANIFEST.json + .sig downloaded from
the release assets.

## Results
| Case | Result | Error text |
|---|---|---|
| (a) real 0.1.4 manifest + real sig, embedded key | PASS; linux/x86_64 and windows/x86_64 pick the right archive | none |
| (b) 0.1.4 manifest + a darwin/arm64 asset entry, validly signed (test key, since the real key is private) | FAIL | `manifest: asset darwin/arm64: unknown os "darwin"` |
| (c) real 0.1.5 manifest (has the darwin entry) + real sig, embedded key | signature VERIFIES (Verify checks it before parsing); parse FAIL | `manifest: asset darwin/arm64: unknown os "darwin"` |

## Why (VERIFIED by reading and by the run)
- `Parse` uses `DisallowUnknownFields` (extra top-level fields also fail) and
  `Validate` checks every asset against `platforms` (only linux, windows) and
  `arches` (only x86_64). A darwin/arm64 entry fails on os first, arm64 would
  fail on arch too.
- One bad asset fails the whole manifest, so `Check` returns the error for the
  newest release. `pick` takes the newest release for the channel; there is no
  fallback to an older release (read, UNVERIFIED by run).
- Re-signing does not help: the signature check passes, Validate is the gate.
  The 0.1.4 embedded key does verify the real 0.1.5 signature.
- The 0.1.5 notes already say 0.1.4 cannot update itself to it, so 0.1.5 is
  consistent; but any later release that keeps darwin in MANIFEST.json also
  breaks every 0.1.4 client's update check (error shown instead of "up to date").

## Consequence for D2
One shared MANIFEST.json cannot carry darwin while 0.1.4 clients exist. Options
(not decided here): keep MANIFEST.json to linux and windows plus a separate
MANIFEST-darwin.json (design's recommendation), or accept that 0.1.4 clients
stop updating (they need a manual install of 0.1.5 anyway).
