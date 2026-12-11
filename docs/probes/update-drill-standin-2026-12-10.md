# Update drill with a STAND-IN client, Linux x86_64, 2026-12-10

GATE G5: PARTIAL, stand-in client with a throwaway key passed all assertions, but it is not the shipped binary or real feed; the real 0.1.5 to 0.1.6 update is unrun.

> status: RECORD. The client in this drill is a STAND-IN: built from the source at tag `didle-v0.1.6` with a THROWAWAY ed25519 public key embedded in place of the release key, and a stub `d2d`. It is NOT the shipped 0.1.6 binary. The shipped path (release key, real signing, real `d2d`, real GitHub feed) stays untested until after publish. Nothing was published or uploaded; the throwaway key was deleted at the end.
> Tags: V = observed in this run, U = not verified.

## Why a stand-in

The 0.1.6 client trusts only the key embedded from `internal/didleupdate/pubkeys/` and has no test override (V, `keys.go`). A release signed by anyone but the real key holder is refused, so the update path cannot be driven before publish with the shipped binary.

## Build recipe (all in a scratch directory outside the repo, source from `git worktree add --detach <scratch>/src didle-v0.1.6`)

1. `d2sign keygen -dir <scratch>/key -name drill` (throwaway; the real key was never read or touched).
2. Copy the throwaway `.pub` over `internal/didleupdate/pubkeys/container-current.pub` in the scratch tree only.
3. For V in 0.1.6 and 0.1.7: `CGO_ENABLED=0 go build -trimpath -ldflags "-X main.bundleVersion=V -X main.botCommit=<zeros> -X main.version=V"` for `cmd/didlebundle` (as `didle`), `cmd/d2bot`, `cmd/d2dview`; then `go run ./cmd/didlepack --os linux ... --d2d <stub script> --licenses <release/licenses> --overlay data/overlay/didle-v1 --tar didle-V-linux-x86_64.tar.gz`. The `d2d` is a one-line shell stub (U: no real engine, so no start of a hero is possible or attempted).
4. New release: `didlemanifest build -version 0.1.7 -seq 8 -channel rc -min-from 0.1.0 -data-schema 1 -asset linux/x86_64=<tar>,<unpacked bytes>`, signed with `release/didlesign sign -key <throwaway>`; `didlesign verify` OK.
5. Version note: the intended `0.1.7-drill` is refused by the tools (`didlemanifest`: bad part "7-drill"), so the stand-in new release is plain `0.1.7`. It exists only in the scratch directory.

## Run

Loopback mirror, `DIDLE_DEV=1 DIDLE_UPDATE_BASE`, temp HOME, seeded hero (`active-char` plus a random 4 KB `.d2s`), no game. Script: `tools/updatedrill.sh` from origin/main lacks `--channel` (it is on branch `agent/updrun`, not merged). The rc release is only offered to an install with `update_channel: rc`, so a copy of the `agent/updrun` script was used with ONE added line before assertion 3 (a plain `didle --console </dev/null` start, see finding 1). Command shape:

`updatedrill-standin.sh --old didle-0.1.6-linux-x86_64.tar.gz --assets <dir with 0.1.7 tar, MANIFEST.json, .sig> --new-version 0.1.7 --prerelease --channel rc`

Runs, in order:
- run1 (origin/main script, no channel): FAIL 2 and 3, "no release found" (V: rc release hidden from a stable install; expected).
- run2 (agent/updrun script, channel rc, no start): 2 passes; `--update` downloads, verifies and stages 0.1.7, then says it will be installed at the next start; FAIL 3.
- run3 (plus one start): ALL PASS.

## Result of run3 (V)

- 1 old bundle reports `didle 0.1.6`: PASS
- 2 `--update --check` names 0.1.7, 2b nothing staged by the check: PASS
- `--update` (stdin piped, so non-interactive): downloaded 37 MB, verified against the throwaway key, staged, "installed the next time you start didle"
- start (`didle --console`): printed `updated 0.1.6 -> 0.1.7`, then opened the setup wizard (no game folder configured; stopped by the 120 s timeout)
- 3 version is 0.1.7 afterwards: PASS
- 4 `data/` hashes identical (logs, update, patch, caches excluded): PASS
- 5 `active-char` byte-identical and still `Drillhero`: PASS
- 6 `--rollback` returns `didle 0.1.6`: PASS; 6b `data/` unchanged after rollback: PASS
- `writes after start: 0`, no game started.

## Findings

1. `tools/updatedrill.sh` assertion 3 cannot pass as written: a non-interactive `--update` only stages (V, `offerApply`: needs a TTY and a free lock), and the swap happens at the next real start (`startupApply`, skipped for `--check` and `--dry`). The script's own comment mentions a self-test start but none is run. Suggest: add a `didle --console </dev/null` (bounded by timeout) before assertion 3, and merge `--channel`. Not changed here (the script is not in this card's `owns`).
2. A start with no game configured still applies the update first and then lands in the setup wizard; harmless here.

## What this proves and does not

V: the real update code of the 0.1.6 source (check, download, signature and hash verification, staging, wrapper-folder extraction, swap at start, rollback, data and hero preservation) works end to end on Linux with a valid signature from the embedded key.
U: the shipped binary, the real release key and signing path, the GitHub release feed and prerelease flag as published, a real `d2d` and a real hero start, Windows and macOS (docs/bundle-drills.md), a bad-signature and a tampered-asset refusal (not run here).
