# Fight trace: first measured symptoms, Paladin vs Sorceress (card fighttrace, 2026-12-04)

Tags: V = verified (run or read, how is said), S = secondary, U = unverified. Design and the reason codes: `docs/journal.md` section "Engagement journal and the fight trace".

## Question
The owner watches the Paladin bot get distracted mid-combat, ignore enemies and not be aggressive enough. Hypothesis: the Paladin shows more idle-with-hostiles time or target thrash than the Sorceress.

## What could be measured, and what not
- V: no lab log on the worker host has `engage` or `fight` journal lines yet (the lines ship with this card; the newest logs are from 2026-12-01 and earlier). So idle-with-hostiles, thrash and interruption causes are NOT measured on real runs. They are tested on fixtures and on the simulator fights of `internal/combat/engagelog_test.go` (both heroes) only.
- V: the older `combat fight.tick` line (one per Clear: `sec`, `kills`, `attacks`, `moves`, `ticks`, `firstAttackSec`, `lastNoCast`, `end`) is in every lab log. `d2why -fights` reads it in DEGRADED mode, so attack rate, first-attack latency, moves and the last non-cast reason per fight ARE measured.
- The Mac mini soak logs were not usable: the cold split directories (`splits-cold`) hold saves only and the slot directories of the running instances hold no bot log (read-only look over ssh, nothing touched). U: they may appear later in a lab run directory.

## Numbers (V: `d2why -fights -json LOG`, 2026-12-04, logs under the lab dir on the worker host)
Fresh-character loadout runs; the `-cheated` loadouts were left out (setup writes, mechanics only).

| log | hero | fights | atk/s (all) | atk/s (fights with 3+ kills) | kills/min | first attack p50 / p90 | moves per fight | last non-cast reason |
|---|---|---|---|---|---|---|---|---|
| `paladinhammer3` fresh | Paladin | 5249 | 0.78 | 0.75 | 22.6 | 1.76 s / 3.08 s | 1.8 | cast gap 78%, approach (no shot) 15% |
| `andyfix` t18 | Paladin | 428 | 0.20 | 0.38 | 13.0 | 0.16 s / 3.32 s | 1.0 | n/a |
| `featuresoak/calib-a` | Paladin | 241 | 0.68 | 0.69 | 16.3 | 0.24 s / 2.72 s | 2.9 | n/a |
| `sorcproof2` fresh | Sorceress | 5035 | 0.44 | 0.56 | 9.7 | 0.92 s / 3.16 s | 4.3 | cast gap 66%, approach 13%, dodge 6% |
| `sorcproof2` early | Sorceress | 1800 | 0.45 | 0.61 | 12.6 | 0.80 s / 3.04 s | 3.5 | n/a |

Different missions and levels per log, so read the direction, not the decimals (U: the logs are not the same scenario).

## Verdict on the hypothesis
NOT supported by what can be measured today, and not refuted for the part that matters:
1. V: the Paladin attacks at least as often per second as the Sorceress (0.68 to 0.78 vs 0.44 to 0.45 in the like-for-like fresh runs, the Sorceress casting a slower spell cycle) and kills faster per minute in the two big runs. "Not aggressive enough" is not visible in the attack rate.
2. V: the Paladin's median first-attack latency is higher in the big fresh run (1.76 s vs 0.92 s), the 90th percentile is the same (about 3.1 s). The melee class walks to its target first; that is a real, small difference, not a distraction. It fits one visible symptom: a pause before the first hit.
3. V: the Paladin makes fewer non-attack moves per fight (1.8 vs 4.3), so it is not dodging or approaching more.
4. U, and the likely home of the symptom: all of this is INSIDE `Clear`. The owner sees distraction when the goal chain starts a walk, a chore or a hook while hostiles are near, and when `ignore()` drops a target. Neither shows in `fight.tick`. The new `preempted_by` lines from the bot (`walk`, `chores`, `goal_hook`, ...) and the `immune_skip`/`never_in_range_filter`/`no_los` codes cover exactly that.
5. The `no-attack-no-move ticks` share (80 to 87 percent for both classes) is NOT an idle measure: the loop polls faster than the cast gap, so most ticks are `wait: cast gap`. Do not use it.

## Live checklist (not run: no game in this card)
1. On the worker host, build with this branch (`go build ./cmd/d2bot ./cmd/d2why`) and run one stagedtier chain per class (Paladin and Sorceress, same act) through the usual `tools/live.sh` path; keep the bot log.
2. `d2why -fights LOG` for each; compare `idle w/ hostiles` per hero, `thrash /100 sw`, `adjacent never attacked`, and the pre-emptions outside a fight line.
3. `d2why -fights -html fights.html -f LOG` during a run and open the page; scrub to the worst idle moment and compare with the clip of the same stretch (offset method in `docs/journal.md`).
4. Expected check: the log size grows by well under 1 percent (400 lines per fight at most, usually a few dozen).
