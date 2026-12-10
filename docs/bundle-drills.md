# Bundle drills: update path and first hour

> status: current (card drills, weekly review 2026-12-09 action A-5). Tags: V = the self-tests pass offline with fakes; U = not run against a real bundle or the game.

Two scripts, both offline-safe to self-test (`tools/updatedrill_test.sh`, `tools/firsthourcheck_test.sh`, fake `didle`, no game).

## tools/updatedrill.sh (Linux, U on a real bundle)

```
gh release download <tag> -D /tmp/assets      # the SIGNED assets of the new release (a draft is fine)
tools/updatedrill.sh --old didle-0.1.5-linux-x86_64.tar.gz --assets /tmp/assets --new-version 0.1.6
```

It unpacks the old bundle into a temp HOME, seeds a hero (an `active-char` pointer and a save file under `data/`), hashes `data/` (minus logs, update state, patch, caches), serves the assets from a loopback mirror and runs the real client with `DIDLE_DEV=1 DIDLE_UPDATE_BASE=http://127.0.0.1:PORT` (docs/standalone-update.md; adds no trust, the manifest must verify against the key embedded in the OLD bundle). Asserts: old version reported, `--update --check` names the new version and stages nothing, `--update` (answer `y`) followed by one bounded `didle --console </dev/null` start (default 20 s, `--start-timeout`) leaves the new version (a non-interactive `--update` only stages; the next start swaps it, V in docs/probes/update-drill-standin-2026-12-10.md), `data/` hashes the same, every `active-char` is byte-identical, `--rollback` returns the old version with data unchanged. Exit 0 all pass, 1 a FAIL.

Needs an OLD bundle from 0.1.6 on: 0.1.5 and older lack `DIDLE_UPDATE_BASE` and would call the real feed, so the script exits 2 (docs/probes/update-drill-0.1.5-to-0.1.6-2026-12-10.md). A new release marked `channel: rc` needs `--channel rc` (seeds `update_channel` in `data/didle.json`).

Unknowns (U): the instance directory name a real bundle creates (the script reuses the first `data/instances/*`, else `i0`); whether the bounded start always reaches `startupApply` before the setup wizard on a real bundle (stand-in drill: yes).

## tools/firsthourcheck.sh (needs the game)

```
tools/firsthourcheck.sh --bundle ~/didle-X.Y.Z --game "<game folder>" --name Hero --class Sorceress   # 60 min, sample every 5
tools/firsthourcheck.sh --verdict-only <folder>                                                       # judge an old run
```

`tools/firsthour.sh` already exists (container first-hour row from docker logs), hence the name. The check runs `tools/macsoak.sh` with `TRIP_SHIPPED=1` (the shipped config, no player) for `--minutes` and asserts: starts, the local API answers, the hero levels (clvl or kills rise) or parks (`parked=true` or the "Parked: waiting for you" banner in a copied log), macsoak's no-crash and clean-stop criteria pass, no tripwire abort. Use a FRESH bundle folder and a FRESH hero name so nothing is inherited.

## Mac and Windows (by hand, U)

Same assertions as the update drill, with the real files:

1. Install the previous release (Mac: unpack the tarball or mount the dmg and copy the app; Windows: unzip the portable zip) into a scratch folder or a fresh user profile. Run it once with `--setup` so a hero exists, then stop it.
2. Record hashes of `data/` without `logs/`, `update/`, `patch/` (Mac: `find data -type f ! -path 'data/logs/*' -print0 | sort -z | xargs -0 shasum -a 256`; Windows PowerShell: `Get-ChildItem data -Recurse -File | Where-Object { $_.FullName -notmatch '\\(logs|update|patch)\\' } | Get-FileHash`), and `data/instances/*/active-char`.
3. Run the update path: `didle --update --check`, then `didle --update`, answer `y` (the Mac app also offers Check now in the footer). Windows: the helper copies itself, swaps and prints "start didle again"; start it again.
4. Compare: `didle --version` shows the new version, hashes and `active-char` are identical, the hero starts. Then `didle --rollback` and compare once more.
5. For a drill against a draft release, set `DIDLE_DEV=1 DIDLE_UPDATE_BASE=<loopback http mirror>` (Windows: `$env:DIDLE_DEV=1`); the same python mirror in `tools/updatedrill.sh` works on a Mac. A real publish is the owner's step.
