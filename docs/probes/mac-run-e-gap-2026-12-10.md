# Mac run-E sampling gap, 2026-12-10

Read-only look (nothing killed, restarted or edited on the Mac). Times EST. Tags: V = verified by command output, U = unverified.

## Verdict

Sampler dead since 17:11:20: soak invalid from 17:11, needs a restart decision. The game side (didle, d2bot, d2d) is alive and playing.

## Facts

- V: `out/samples.log` last written 17:11 (last line 17:11:20 `trip ...`). No process named macsoak exists at 17:29; the only run-E processes are didle (started 13:10:44), d2dview, two d2bot and the current d2d.
- V: `stdout.log` ends with `tools-E/macsoak.sh: line 403: lastnote: unbound variable`. Line 403 reads `[ "$twn" != "$lastnote" ]` after the first record-only tripwire note; `lastnote` is never initialised and the script runs with `set -u`, so the harness exited at the first non-empty note (cause: harness bug, U whether `set -u` or `-e` ends it, the message is V). The stdout.log is the evidence; it was last written 17:11.
- V: the two `bash -c wpid=$1 wst=$2 dir=$3` processes (17:06, 17:07) are not watchers of this soak: they are the guardian helpers of two Proving Ground scenario runs (act2m4 seeds 2800 and 3800) started by `agentrun-mac.sh` / `d2dslot.sh` on the same Mac.
- V: d2d relaunches are by design, not crashes. The bot log shows `relaunch` lines with reasons `chicken` (life 28/115, 62/115, 26/115), `leave` (combat abort without a chicken decision) and `savepoint` (level=10); d2d quits through Save and Exit and d2bot starts a new one (17:11, 17:20, 17:22, 17:24, 17:27, 17:29). No panic, signal or crash lines; no d2d crash report in DiagnosticReports. Criterion 1 (no crash) is not broken by these.
- V: but the chicken rate is high (about 1 relaunch per 2 to 3 minutes since 17:20, clvl 10, life ~28/115 at chicken, potions 0 to 5): the bot is low on life at area 3 and 10 and 17 (Blood Raven run cancelled at 17:27). A behaviour finding for the soak review, not an infrastructure fault.
- V: playcap `remainingSec=3600 parked=false` at 17:11:20; no sign it interfered (no park/resume line seen in the sampler output).
- V: no sleep: `pmset` sleep 0, uptime 6 days 7 h, d2bot log written continuously to 17:29; the gap is the harness, not the Mac.
- V: load average 14 (10 cores) at 17:29 because two Proving Ground runs share the Mac (maclab slots 0 and 1); disk 38 GiB free, 91 percent used. The game's own free-space sample said 39886 MB at 17:11.

## Consequence

Criteria 1 to 9 are uncollected after 17:11:20 (no tap, trip, disk or relaunch samples). Counting the run needs a restart of the harness (fix: initialise `lastnote=` near the other state variables in `tools/macsoak.sh`, then rerun) or a declared shorter run ending 17:11. The repo `tools/macsoak.sh` has no `lastnote` line at all, so tools-E on the Mac is a different copy than main; check that before relying on either.
