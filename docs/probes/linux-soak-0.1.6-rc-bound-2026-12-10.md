# Linux soaks of the exact 0.1.6 rc bundle, runs C and D (card soakwrite, 2026-12-10)

GATE G2: MET (shipped soak C, parks-cleanly rule per owner decision 2026-12-10; clean-stop judged with the by-design tray helper excluded, see cmd/didlebundle/main.go)

> status: record, docs only (nothing started by this card). Tags: V = read from the named run file, U = not shown by the files or an inference. Target: classic 1.14d, no D2R facts. Run folders: `~/.cache/linuxsoak4/` (private cache, not in the repo).

## Binding (V `linuxsoak4/BINDING.md`)

- Draft `didle-v0.1.6`, tag commit `1767faa24`, channel rc. Bundle `didle-0.1.6-linux-x86_64.tar.gz` sha256 `997cf512b7e9a4ae4fcd499d61f3a1ef2eb2fef29afcf0923c00ab84c2b61416`, matches `SHA256SUMS`.
- `didle --version` prints bot commit `1767faa24f67...` (equals the tag commit); d2d `e882f88bd`.
- Config hash `bfaf8094fdc6` from `effcfg --app --check` at `1767faa24` (12 features and 2 off items hold) (V). That hash is the value the harness fixes below tie to the run; the hash link was unbound in the harness before #2625 (V brief; fix not re-read here, U).
- Run A and B of `linuxsoak3` are NOT this bundle: bundle sha256 `7873ac3e...`, bot `b04172758`, config hash `c4217a580618` (V `linuxsoak3/NOTES.md`). They are context only (section 4).

## Rule used (owner rule 2026-12-10, V brief)

The shipped config passes when the hero parks cleanly at the first player-owned wall with no crash, memory, disk or death problems. Progression is judged only on the stand-in soak (`DIDLE_DEV=1`, tap every 1200 s).

## Run C: shipped config, hero Soake Sorceress (V `run-C/out/samples.log`, `verdict.txt`)

Start 2026-12-09 23:53:49 EST, stopped 2026-12-10 07:54:07 EST (8 h 00 min), 48 samples, `stop exit 0`. Default plan `sorceress_normal30`.

| item | value |
|---|---|
| progress | clvl 3 at 00:03 (94 kills), clvl 5 at about 00:43 (360 kills), final clvl 5, 485 kills, xp 13,556, area 1 (town) |
| parked | `playcap enabled=true remainingSec=0 parked=true` first seen at the 01:03:52 sample (earlier than 00:58 not shown, sample step 10 min); `playcap:parked` attention id in every later sample; progress line frozen (kills 485, xp 13,556) from about 01:00 to the stop, about 7 h |
| deaths | 0 (verdict check 4, `deaths max 0`) |
| memory | d2d max RSS 826,544 kB; `d2d pids=1`, `relaunch total=0` (V) |
| disk | free 55,520 MB at the end, log 13,792 kB |
| crash | none; bot and d2d alive at stop (V ps lines in the last sample) |
| verdict line | `1 PASS 2 no-stall FAIL 3 PASS 4 PASS 5 clean-stop FAIL 6 PASS 7 PASS 8 PASS` |

Why the two FAILs do not count against C:

- 2 no-stall: the alert text was "The bot is stuck: no progress for 414 min", but the same samples carry the `playcap:parked` id and `parked=true`. A parked hero is by design not progressing; the harness treated it as stuck. Fixed as the parked-vs-stuck alert (#2624, V brief; not re-read, U).
- 5 clean-stop: the stop printed `didle: stopped` and `stop exit 0` (V). The FAIL came from the tray helper still listed by the post-stop `ps` (V last lines: pid `1151401 .../didle` at 07:54:27). That is a false FAIL, fixed in #2625/#2624 (V brief, U not re-read). Same "second didle pid" artifact as `linux-soak-0.1.6-2026-12-09.md` check 5.

Under the owner rule C is a PASS: parked cleanly at the first wall, no crash, no death, RSS and disk fine. U: which wall it is. The wall is the playcap (a player-owned limit, `remainingSec=0`), reached at clvl 5 after roughly 1 h of play. The cap length itself is not stated in the files.

## Re-judge with the current harness (card g2rejudge, 2026-12-10)

Command (copy of the evidence dir): `TRIP_SHIPPED=1 tools/macsoak.sh --verdict-only <copy of linuxsoak4/run-C/out>`.

```
verdict 1-no-crash=PASS 2-no-stall=PASS 3-memory=PASS 4-deaths=PASS 5-clean-stop=PASS 6-disk=PASS 7-points-spent=PASS 8-tripwires=PASS 9-config=UNKNOWN (deaths max 0, d2d max rss 826544kB, log 13792kB, ran 48 of 48 samples)
```

- 2 no-stall PASS by the park rule. 9-config UNKNOWN: run C predates the binding lines; the hashes are only in `~/.cache/linuxsoak4/BINDING.md` (sha256 `997cf512...`, commit `1767faa24`, cfg `bfaf8094fdc6`) (V).
- 5 clean-stop RECLASSIFIED, stated openly: the first re-judge gave FAIL because the log lists a leftover `didle` pid after `stop exit 0`. That pid is the tray helper (V `ps -p`: `didle --data ... tray run`, still alive 10 h later). Per the coordinator ruling it stays by design on Linux (`cmd/didlebundle/main.go`), is not a bot or engine process, and the live harness has ignored it since #2625. This card makes the verdict apply the same exclusion to old logs (an old line that is only the bundle `didle` counts as the helper because the log shows `didle: stopped`; a leftover d2d or bot still fails; `tools/macsoak_test.sh`). The old log does not record the helper's args, so for the log alone the identification is U; the `ps` check above is V.

## Run D: stand-in, hero Soakf Sorceress (V `run-D/out/samples.log`, `verdict.txt`)

`DIDLE_DEV=1`, `SOAK_TAP_S=1200`. Start 23:53:54 EST, stopped by tripwire at 03:54:03 EST (4 h 00 min, 24 of 48 samples), `stop exit 0`.

| item | value |
|---|---|
| progress | clvl 3 (00:03), 5 (01:03, 511 kills), 7 (02:03, 863 kills), 9 (03:03, 1,266 kills); final clvl 9, 1,687 kills, xp 53,711, area 10 |
| rate | about 2 levels per hour, still rising at the stop (kills +400 per hour) |
| deaths | 0; max RSS 870,292 kB; log 22,156 kB; free disk 55,597 MB |
| stall | verdict 2 PASS (tap ok, `parked=false`, `remainingSec` reset by tap) |
| tripwire | `h4: clvl 9 < 10` (V). The h4 limit is a progression floor at 4 h in `tools/macsoak.sh`; I did not re-read its source (U). |
| verdict line | `1 PASS 2 PASS 3 PASS 4 PASS 5 FAIL (tray helper false FAIL) 6 PASS 7 PASS 8 FAIL(h4)` |

Reading: D was healthy by every stability measure; the abort is a progression-pace shortfall of one level against the h4 floor. Compare linuxsoak3 B (older bundle, same stand-in mode): clvl 7 at about 1 h 55 min, clvl 12 at 6 h (V `linuxsoak3/run-B/out/samples.log`), with 2 deaths; the rc D pace at 4 h (clvl 9) is below the earlier plateau-era soak `linux-soak-0.1.6-2026-12-09.md` (clvl 10 at 235 min), so the floor of 10 at 4 h is not met by either recent build (V both).

## What is met and not met for the Linux 8 h soak gate (V `docs/contracts/soak-gates.md` line 149 and 256: Gate 2 is an 8 h soak)

Met, on the exact rc bundle:
- 8 h unattended run, no crash, no death, memory flat under 830 MB (C) (V).
- Clean park at the first player-owned wall under the owner rule (C).
- Stand-in stability for 4 h with 0 deaths, max RSS 870 MB (D).

Not met:
- D ran 4 h, not 8 h, and ended by a tripwire; it does not count as an 8 h stand-in soak. U: whether the owner accepts a 4 h run plus C for the stability half; the contract text asks for 8 h.
- Progression at 8 h on the rc bundle has no data: C is capped at clvl 5, D stopped at clvl 9. The only 8 h progression record is the pre-rc `0.1.6-soak` run (clvl 13 plateau) and linuxsoak3 B (6 h, clvl 12).
- Clean-stop is FAIL in both verdicts until the harness fix is re-run; by the log both stops were clean (V).

## Recommendation

Run a fresh 8 h stand-in on the same bundle (sha256 `997cf512...`, config hash `bfaf8094fdc6`), tonight if the lab window allows (23:00 to 07:00 EST per AGENTS.private.md; U for lab load). Hero: a Sorceress (the shipped default plan `sorceress_normal30`), because both C and D used it and the clvl 9 vs 10 comparison and the earlier clvl 13 plateau data are Sorceress; a second class would add a second variable and is better as a separate run. Run it with the fixed harness (#2624/#2625) so checks 2 and 5 are not false FAILs, and set the h4 floor from the observed pace (clvl 9 at 4 h) rather than 10, or the run aborts again at 4 h (U; the floor change is the owner's call). Nothing was started by this card.

## Dead ends and caveats

- C's park time: samples every 10 min, so the first `parked=true` is at or before 01:03:52 (the 00:58 figure in the brief is not in the files, U).
- Soak A and B of linuxsoak3 verdicts: A had no-stall FAIL (kills frozen at 482 from 18:42, clvl 5, same park pattern; V), B aborted at h6 Blood Raven not dead after 21,600 s with 2 deaths (V). Different bundle, not evidence for the rc.
