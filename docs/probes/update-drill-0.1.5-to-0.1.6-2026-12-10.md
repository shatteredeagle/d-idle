# Update drill 0.1.5 to 0.1.6, Linux, real bundles (2026-12-10)

GATE G5: PARTIAL, the real 0.1.5 client could not reach the drill (no update-base override), only offline checks of the 0.1.6 manifest against 0.1.5 code; no real swap run.

> status: current. Tags: V = observed in this run, S = read from code, U = not run.

Inputs: the 0.1.5 draft's `didle-0.1.5-linux-x86_64.tar.gz` and the signed assets of the 0.1.6 draft (manifest, signature, SHA256SUMS, tarball), downloaded with `gh release download` into new empty cache dirs. Everything local, nothing published, no key read, no game, temp HOME. Command: `tools/updatedrill.sh --old <0.1.5 tarball> --assets <0.1.6 dir> --new-version 0.1.6 [--channel rc]`.

## Result: the loopback drill CANNOT run against the real 0.1.5 bundle (V)

The 0.1.5 client has no `DIDLE_UPDATE_BASE` override: V (`grep -a DIDLE_UPDATE_BASE didle` finds nothing; the mirror log shows zero requests; the string appears in the 0.1.5 tree only in a design doc). The override landed after 0.1.5 (task updbase). So the 0.1.5 binary always asks the real GitHub release list; a draft is invisible there. Observed (V):

| run | assertion outcome |
|---|---|
| default channel | 1 PASS, 2 FAIL ("no release found"), 3 FAIL (still 0.1.5), 4 5 6 PASS (nothing changed) |
| `update_channel: rc` seeded | 1 PASS, 2 FAIL ("didle 0.1.5 is up to date": the real feed shows only 0.1.4 rc), 3 FAIL, 4 5 6 PASS |

This is a drill limit, not a client bug. The script now refuses such an old bundle (exit 2, message) instead of calling the real feed, and gained `--channel rc`.

## Unknowns resolved

- Channel (V): the 0.1.6 manifest says `channel: rc`, so a 0.1.5 install is offered it only with `update_channel: rc` in `data/didle.json` (stable installs get "no release found" once published as a prerelease, as designed). The drill seeds that file with `--channel rc`.
- Instance dir (V): a fresh 0.1.5 bundle already has `data/instances/i0`; the script reused it.
- Staged swap needing a restart (U): not reached, the 0.1.5 client never found the update.

## What was verified offline with the real files and the 0.1.5 CODE (V)

Tree of bot commit `6c25da7b9` (the 0.1.5 bundle's commit), scratch copy, throwaway tests:

- `didleupdate.Verify` accepts the 0.1.6 `MANIFEST.json` + `.sig` with the key embedded in that tree (0.1.6, seq 7, rc, min_updatable_from 0.1.0, data_schema 1).
- `Admit` for installed 0.1.5, data schema 1: rc channel admits; stable refuses ("release channel not enabled").
- `PickAsset linux x86_64` gives the tarball; its SHA-256 and size equal the manifest's.
- `FindLayoutOS` (the stage validator) accepts the unpacked 0.1.6 tarball (bin/d2bot, bin/d2dview, d2d/d2d, didle, data).

Not covered (U): the download over HTTP, `.upd` staging, the swap, `--selftest-update`, data survival and `--rollback` with the real 0.1.5 launcher.

## To finish (needs the owner)

Either publish 0.1.6 as a prerelease and run on a 0.1.5 install with `update_channel: rc` (`didle --update --check`, `--update`, compare `data/` hashes, `--rollback`), or accept that the swap code is covered by the 0.1.6-and-later drill: from 0.1.6 on, `tools/updatedrill.sh` works against the loopback mirror (for example 0.1.6 to the next release).
