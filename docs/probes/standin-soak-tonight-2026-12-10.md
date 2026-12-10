# Stand-in soak, run E, night of 2026-12-10 (launch sheet)

> status: plan, nothing started by this card. Tags: V = checked today in the named file or command, U = not checked. Target: classic 1.14d. Run folders are in the private cache (`~/.cache/linuxsoak5/`), not in the repo.

## What this is

A fresh 8 h stand-in soak (`DIDLE_DEV=1`, tap every 1200 s) of the exact 0.1.6 rc bundle, Sorceress, default plan. Binding (V `linuxsoak4/BINDING.md`): bundle sha256 `997cf512b7e9a4ae4fcd499d61f3a1ef2eb2fef29afcf0923c00ab84c2b61416`, bot commit `1767faa24`, config hash `bfaf8094fdc6`. Why: run D stopped at 4 h by the h4 floor (clvl 9 < 10) and has no 8 h data (V `docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md`).

## Harness change this run relies on (card soakh4)

`tools/macsoak.sh`: the h4 level floor (clvl 10 at 4 h) is record-only. At each sample the log gets `WARNING record-only tripwire (the soak goes on): h4: clvl N < 10 (record-only)` and the verdict line ends with `NOTE record-only: h4: ...`; criterion 8 stays PASS for that alone. Still abort: crash, stall, memory, death, disk, h4 area (never left the Rogue Encampment/Blood Moor), m10, h1, h6, torso and merc checks. The final floor stays hard: clvl 14 at 8 h (`TRIP_H8_CLVL`), so a hero that ends below 14 gets FAIL in `--verdict-only` (V `tools/macsoak_test.sh`, cases `h4lvl`, `h4lvl8`). The launcher uses `tools/macsoak.sh` from the soakh4 worktree until the branch is merged (set `WT=` to another checkout after).

## Dirs and names

| item | value |
|---|---|
| run dir | `~/.cache/linuxsoak5/run-E/` (`bundle/`, `game/` without `default.key`, `home/` = HOME of the run, `out/samples.log`) |
| agent | `linuxsoak5e` (the waiting launcher is `linuxsoak5w`) |
| hero | `Soakg`, Sorceress, default plan |
| env | `TRIP_SHIPPED=0`, `SOAK_TAP_S=1200`, `DIDLE_DEV=1`, `HOME=run-E/home` |
| window | starts 00:00 EST (the launcher waits; window moved by the owner decision of 2026-12-10, see night-plan-v2), `--hours 8` plus settle, ends by about 08:10 EST, ttl 29400 s |

## Launch (V: the prep part ran today with `PREP_ONLY=1`: sha ok, bundle prints bot commit `1767faa24`, `effcfg: 12 features and 2 off items hold (config bfaf8094fdc6)`)

The launcher `~/.cache/linuxsoak5/launch.sh` does, in order: check the bundle sha256 and unpack it; check `didle --version` is `1767faa24`; copy the game folder from `linuxsoak4/run-D/game` (no key, no saves); clone `d2lod-bot` shared into `linuxsoak5/effrepo` at `1767faa24` and `go build -o ~/.cache/linuxsoak5/effcfg ./cmd/effcfg` (the `--effcfg-bin` binary; `--effcfg-repo` is that checkout so the binding line sees HEAD equal to the bot commit); check the config hash; wait until 00:00 EST; then `exec` the soak through agentrun.

```
# any time before 00:00 (prep only, starts nothing)
PREP_ONLY=1 ~/.cache/linuxsoak5/launch.sh
# arm it (waits until 00:00 EST, then starts)
cd ~/code/d2lod-wt/soakh4 && tools/agentrun.sh linuxsoak5w --ttl 86400 -- ~/.cache/linuxsoak5/launch.sh
```

The command the launcher ends in (V as written in the script):

```
HOME=$RUN/home DIDLE_DEV=1 SOAK_TAP_S=1200 TRIP_SHIPPED=0 \
tools/agentrun.sh linuxsoak5e --ttl 29400 -- tools/macsoak.sh --bundle $RUN/bundle/didle-0.1.6 --game $RUN/game \
  --name Soakg --class Sorceress --hours 8 --out $RUN/out --effcfg-bin ~/.cache/linuxsoak5/effcfg \
  --effcfg-repo ~/.cache/linuxsoak5/effrepo --bundle-sha256 997cf512b7e9a4ae4fcd499d61f3a1ef2eb2fef29afcf0923c00ab84c2b61416
```

Start the arm command from a shell that stays up (a terminal multiplexer pane); the waiter is registered under `linuxsoak5w`, so `tools/agentreap.sh linuxsoak5w` cancels it before 00:00. A start between 00:00 and 07:59 starts at once (give it a shorter ttl by hand after 00:20 so it ends by 08:30); check `tools/agentreap.sh --list` after arming.

## Check, stop, verdict

```
tail -40 ~/.cache/linuxsoak5/run-E/out/samples.log
grep -E 'progress|playcap|tap|trip|TRIPWIRE|WARNING' ~/.cache/linuxsoak5/run-E/out/samples.log
tools/agentreap.sh linuxsoak5e    # stop early; then: HOME=~/.cache/linuxsoak5/run-E/home ~/.cache/linuxsoak5/run-E/bundle/didle-0.1.6/didle stop
tools/macsoak.sh --verdict-only ~/.cache/linuxsoak5/run-E/out
tools/agentreap.sh --list         # must be empty at the end
```

Expected: 48 samples; a clvl 9 at 4 h shows as a WARNING line and a NOTE, not an abort. Read the end result against clvl 14 at 8 h; the other criteria as in the run C/D write-up.
