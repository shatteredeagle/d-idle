# Release evidence model: carry forward, mark STALE, re-run cheaply (2026-12-27)

> status: point-in-time (banner added 2027-01-02, dated-name triage): a dated record, not kept up to date; today's rules are in docs/decisions.md.

> status: design proposal, card relevmodel (TASK-75996). Docs only: no gate, script or `release/` change. Tags: V = read or computed from a file named here, S = secondary (a doc or the lane lead says so), U = unverified. Owner framing (2026-12-27): evidence that cleared once is assumed to clear again; suspicion marks it STALE and queues a low-priority re-run.
> Adoption note 2027-01-01: the G1 states MET, STALE and MISSING are adopted (STALE: a release candidate warns, a stable blocks; owner popup 2026-12-27, `release/gates.json`); the caps (2 releases or 14 days) and the tiers remain a proposal.
> Window text superseded 2027-01-01 (owner): the worker host is open all day (docs/decisions.md section 2027-01-01).

## 1. Why: whole-game testing per class per release does not scale

G1 today is 8 of 10 earned Andariel kills for each of the seven classes with a SoloLeveling build, on fresh seeds, on the evidence pin (`docs/process/cut-0.1.11-checklist.md` section 0b; V). G2 to G5 are soaks and drills on the exact bundle (`release/gates.json`; V). Every code merge can in principle touch any class, so a strict reading re-runs everything per release.

## 2. Measured lab cost (a)

| item | figure | tag |
|---|---|---|
| Paladin Andariel arm, row `level.fresh-andariel-b-recert` | 9.6 to 16.9 wall min, mean 13.1; 166 to 282 vmin | V (`docs/probes/g1-paladin-current-tip-2026-12.md` table, summed) |
| Sorceress arm 129348, 129350, 129351 (GREEN Earned, pin `d07a200e9c`) | 84, 110, 39 wall min (5050, 6589, 2320 s); 1293, 1686, 683 vmin; mean 78 | V (`results.json` `wall_sec`, `virtual_min` in `~/.cache/andyrecert/exp-g1-sorc-2026-12-27/`) |
| Sorceress arm that does not kill (3 VOID arms of exp-mn9a2) | stopped at the 4000 vmin cap after 288 to 321 wall min | V (`results.json` of `exp-mn9a2-r3before-2026-12-27`; VOID, so cost only) |
| wall per vmin | Paladin about 0.07, Sorceress about 0.04 to 0.07; vmin is game minutes, never wall | V (same files) |
| Barbarian, Amazon, Assassin, Druid, Necromancer arm | no finished earned arm found in the cache (the Barbarian and 2 Paladin arms of the 12-27 night were stopped in the slot race, not judged) | V for the absence (`g1-notes.md`), cost U |
| full Act 1/2/3 arm per class | no measured earned run (Freeze: no new Act 3 to 5 chains) | U |
| parallelism | slotkeeper max 4 arms, load under 29 (2026-12-27 state; caps and load gate superseded 2027-01-01), hidden, nice 19; at least 52 GB free; a launcher race once ran 8 arms | S (lane lead brief; V for max_arms 4 in `ARM.txt`) |

G1 as is: 7 classes x 10 arms = 70 arms (8 of 10 needed; the stop-loss ends a class after 3 non-kills).
- Paladin-like speed: 70 x 13 min = 15 arm-hours, about 4 h on 4 slots (S: arithmetic on V figures).
- Sorceress-like speed: 70 x 78 min = 91 arm-hours, about 23 h on 4 slots (S: from only 3 arms).
- Honest bracket for one release: 15 to 91 arm-hours, 4 to 23 wall hours, all four slots, plus failures at up to 5 h each (U for the five classes without a finished arm).

## 3. Tiers (b)

Principle: a MET class stays MET until a trigger (section 4) marks it STALE; a cheap per-release check catches what the triggers miss; the expensive runs move off the release path.

| tier | what runs | cadence | cost | feeds / replaces |
|---|---|---|---|---|
| T0 impact note | per class `docs/probes/g1-impact-<class>-<date>.md`: touched paths since the pin, effcfg per-class diff, verdict `stays valid` or `must be re-run` (checklist 0b test (i)) | per release candidate, minutes, no lab | cheap | replaces the G1 re-run when verdict is `stays valid`; STALE state of card g1stale |
| T1 per-class smoke | 3 fresh seeds per class on the rc commit, Andariel arm, Earned; green if 3 of 3 kill (or 2 of 3 plus a fourth seed) | every rc | U for 5 classes; Paladin about 40 min, Sorceress about 4 h (S) over 4 slots about 1 to 2 h total | feeds G1: a pass keeps the class MET at the new pin; a miss is a regression signal (test (ii)) and marks it STALE |
| T2 deep checkpoints | full 10-seed Andariel batch per class, then later-act checkpoint arms (Act 2 and 3 are U: not measured, frozen as new chains) | rolling nightly, one class per night in the 23:00 to 07:00 window, low priority | 13 min to 78 min x 10 per class (V/S) | re-earns G1 (8 of 10) for STALE or oldest-pin classes; this is the queued re-run of a STALE class |
| T3 rolling soak | 8 h Linux soak (shipped config) on main nightly or weekly; Mac and Windows smoke on their own cadence; a release reads the latest green window whose pin differs only by non-code files (rule 2 of 0b) | nightly or weekly | 8 h per window, one slot | feeds G2 (Linux), G3 (Mac), G4 (Windows 30 min); does not replace G5 |
| T4 canary smoke on the exact release commit | tag-commit smoke: the signed bundle starts, parks cleanly and kills nothing; update drill after publish | per release | 30 min | G4 stays as is; G5 stays as is (needs a real client after publish); G6 offline tests unchanged |
| staleness budget | a class older than N pins or D days without a T1 or T2 pass is STALE by age, whatever the notes say | proposal: STALE after 14 days or 400 merged non-test commits touching T0 paths, whichever first | n/a | reuses the STALE state; rc warns, stable blocks (g1stale rule 4) |

G7 (Baal unlock) and G8 (release notes) are one-off or documentary: unchanged, outside this model. G1's `release/gates.json` entry would later gain `pin` and `impact_note` per class (the g1stale patch already has them for Paladin); the title and class list change in a card the owner or coordinator applies, not here.

## 4. When evidence becomes STALE (c)

Triggers (owner test, checklist 0b): (i) a merge since the pin touched that class's combat, town, nav or boss rows, class profile, plan data, default-on knobs, or its effcfg hash; (ii) a regression signal in any lab run (kill rate drop, new stall class, red canary); (iii) proposed: age past the budget above. Paladin is STALE today on (i): 1728 non-merge commits, 7 default-on knob changes, plan tables changed (V: `docs/probes/g1-impact-paladin-2026-12-27.md`).

### Impact-note regression-carry risk

The note is a judgment (J) by the owning lane's lead on a diff, not a measurement. Risks:
- Interaction: seven small default changes (healer 70 to 99 percent, guard exposure 3000 to 2000 ms, road floors, stash rules) can each look harmless and together move the kill rate; a path diff cannot show that (U).
- Shared code: a change in `internal/combat` or `internal/town` judged class-specific by name (for example slpaldrink) can still reach another class.
- Compounding: a class carried forward across several releases accumulates diff the note author no longer reads in full; each note only sees the diff since the pin, so one carry hides drift only if the pin is not advanced; advancing the pin without a run would hide it.
- Reader trust: with 1728 commits the verdict "must be re-run" is easy, "stays valid" is the risky one.

What limits it: the effcfg per-class hash diff (V, mechanical), the rule that only a class that ran earns a new pin, the T1 smoke on every rc, the age budget, and an Earned rerun when the note says so.

### Recommendation

1. Carry a class forward only if T0 says `stays valid` AND the T1 smoke (3 of 3) passes on the rc commit; otherwise STALE, queue T2.
2. Never advance a class's pin on a note alone: the pin moves only with a lab run.
3. Hard cap: a class carried at most 2 releases or 14 days, then T2 is mandatory before a stable cut.
4. Stable requires every class MET at a pin no older than the cap; rc may ship with STALE classes (g1stale rule 4).
5. Budget (S): T1 about 1 to 2 wall hours per rc on 4 slots; T2 one class per night, 7 nights for a full rotation; compare 4 to 23 hours of simultaneous G1 per release today.

### What NOT to drop

- Earned label, zero writes after the start, fresh hero and registered seeds: the carried evidence is only as good as these (AGENTS.md EARNED EVIDENCE).
- 8 of 10 per class, never pooled; the stop-loss stays.
- G5 (update drill on a real client) and G4 smoke on the exact bundle: they test the shipped bytes, which no carried evidence covers.
- The per-class impact note itself (the audit trail) and the effcfg hash comparison.
- A true Act 1 to Andariel run for any class whose note says `must be re-run`; a STALE class is never silently promoted to MET.
- Failure cost matters: a non-killing Sorceress arm runs about 5 h wall (V), so T1 needs the stop-loss or a wall cap (proposal: 2 x the median arm).

## 5. Open points for the owner

- N and D of the staleness budget are proposals (U), no data yet.
- Whether T2 may use the nightly window alone (7 classes x 10 arms Sorceress-like is more than one night for one class: about 13 arm-hours, 3 to 4 wall hours on 4 slots, S).
- The five classes without a finished arm need one timing run before T1/T2 numbers are firm.
