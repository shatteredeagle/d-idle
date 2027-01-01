# Fast lane: new work ships on by default

> status: current (card fastlane, TASK-1145, 2026-11-28; owner goal of the same day, step 1 of the pre-approved plan). The default path for every feature and fix. [dark-launch.md](dark-launch.md) is now the exception path for risky changes only.

Owner goal: when the owner asks for a feature or a bug is found, it is built and deployed as soon as possible. So a change ships ON (new behaviour active with the code default) to the canary sandbox, the deployer watches it and rolls it back on a hard breach. A default-0 knob with a ledger row is kept for changes that need a human look before they touch a played hero.

## Which lane

**Ship on** (`ship: on`, the default) when ALL of these hold:
1. Reversible by rollback: putting back the previous build (or the previous tuning file) restores the old behaviour completely.
2. Covered: unit tests for the rule, plus a Proving Ground scenario, drill or replay that exercises the changed path (cite it in `evidence:`).
3. No data mutation: no change to the save file layout, the vault store, the plan file schema, the run ledger or any migration that an old build cannot read.
4. No irreversible game effect: no new spend of a quest reward (imbue, socket, respec), stat or skill points, gold above a kit refill, selling, dropping or discarding items, or a new path that abandons a corpse or a quest.
5. No safety floor: does not loosen `bot.arbiterFamilies`, admission or readiness floors, the drink, chicken or retreat lines, the kit gates, or the measured-run guards.

**Ship dark** (`ship: dark`, a default-0 knob, `[dark-launch]` in its description and a row `data/darklaunch/<knob>.json`, the full rule in [dark-launch.md](dark-launch.md)) when ANY of these hold:
- data loss risk, or a vault, save, stash or currency mutation (ADR 0029 writes, plan file or store schema);
- hero-state irreversibility (anything in item 4 above);
- an owner-gated product decision (`by_design` rows, "owner go only");
- anything touching `bot.arbiterFamilies`, admission or readiness floors, or other safety floors (item 5);
- no signal the canary can observe (no invariant, log line or scenario would show it broke).

When unsure, ask in the report; the coordinator picks. A fix for a bug found live ships on unless one of the dark reasons applies.

Knob freeze (owner 2027-01-02, docs/decisions.md; widens rule 1 of the 2026-12-20 lever freeze): no new knob, override or threshold in any lane unless the same change deletes one; a dark-launch knob is a new knob. The paragraph below is read under that freeze. A change with no new knob needs no ledger row, no flip and no cap budget (V: grep of `tools/ci/check.sh`, `tools/ci/ownscheck.py`, `tools/ci/knobbudget.py`, `tools/backlog/check.py` and the ops merge tools on 2026-11-28: the ledger is required only for a default-0 knob marked `[dark-launch]`). A NEW knob is reported by the knob budget (information only, [threshold-governance.md](threshold-governance.md)) and needs a default, a test and a graduation plan; a ship-on change that needs a tunable gives it a working non-zero default, without the marker.

## Ship-on checklist (the card and PR)

- [ ] Card front matter `ship: on` and `evidence: <what to look for>`: a log line (`grep`-able text the bot prints when the new path runs), a scenario name, or a drill. `tools/backlog/check.py` fails `ship: on` without it, and `ship: dark` without a `knob:` key whose row exists. `new_task.py --ship on --evidence ".."` writes both.
- [ ] Unit tests for the rule; for combat or economy rules against two builds (AGENTS.md "Build flexibility").
- [ ] The scenario, drill or replay named in `evidence:` passes; its result is in the card's `result:`.
- [ ] Rollback proven: the change is code only (rollback of the build undoes it), or the card says how an older build reads anything it wrote. No new knob default of 0 used as the off switch.
- [ ] The evidence line is printed when the new path runs, so a canary window (and the morning reader) can tell the code ran, not just that nothing broke.
- [ ] Release notes: the card's title and `result:` become the CHANGELOG line at merge; keep them true and player-readable.

## How the canary judges it

The merge queue lands the branch on main. The ops deployer (`ops:tools/autodeploy.py`, timer every 10 min; V: user timer `d2-autodeploy.timer` active and its deploy log written, 2026-11-28) deploys the newest green main to the canary sandbox only, then watches 900 s through `d2bot ops status --why` and rolls back on:
- a hard invariant counter above its baseline (V: `internal/bot/invariants.go` at 4f5bb5d51, `Hard: true`: `potion-not-drunk`, `refusal-storm`, `life-zero-alive`, `xp-frozen`, `mode-no-exit`, `corpse-unresolved`, `no-combat-profile`);
- a panic in the container log, 3 bot restarts in the watch (crash loop), or the status unreachable for 5 polls.

A rollback puts that code on the held list; a later commit with changed code (the fix forward) is a new candidate. No deploy runs while a flip window is open on the canary or a measured run is set.

Limits (say them, do not hide them): the watch is liveness only. A death is not a hard breach, a town or economy regression is soft, and 15 minutes cannot show slow effects (fable review 5, section 1.3, V there). So the evidence line is the human check: the next window review greps it in the canary log and reads the soft invariants. A change whose harm only those can show belongs in the dark lane.

## How a revert is done

1. Automatic: the deployer's rollback (`tools/dev-update.sh --rollback --to <canary>`), logged as `ROLLED-BACK` in the deploy log; the code is held.
2. By hand, same effect: `tools/dev-update.sh --rollback --to <canary>` on the head box.
3. Then main is fixed: either a fix-forward branch, or `git revert <merge commit>` on a new `agent/revert-<card>` branch, through the merge queue like any branch (`mergeq add agent/revert-<card> --card <card>`). Never a push to main by hand. The card gets a line in `result:` naming the revert.

## Decision (recorded in docs/decisions.md, 2026-11-28; the line below is the original proposal text)

"2026-11-28 (user, pre-approved plan): new work ships on by default to the canary with automatic rollback on a hard breach; a default-0 dark knob with a ledger row is reserved for risky changes (data or save mutation, irreversible hero effects, owner-gated rows, safety floors, nothing observable). Policy: docs/process/fast-lane.md."
