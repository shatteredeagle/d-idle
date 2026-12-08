# Official Andariel rows: why every cell prints `Unverified, OFFICIAL [CHEATED setup]`

> status: current (card labelrows, diagnosis only; no label rule, gate or classifier changed, nothing relabelled). Author: Claude agent labelrows, 2026-12-08.

Cells (all 12 of 12 GREEN, origin/main af8496ef9): Sorceress `official-20261208-000930-af8496ef` seeds 9300-9311, Paladin `official-20261208-000936-af8496ef` seeds 9400-9411, Necromancer `official-20261207-215737-b5a33e71` seeds 9760-9771. Evidence read: Sorceress seed 9300 `ledger.jsonl` and `*.cheats.jsonl` (M4 run dir).

## (a) Which writes make the tag CHEATED

Ledger line, seed 9300: `setup: CHEATED`, `setup_tags: [CHEATED, gear_tier=Sorceress/T18, gear-tier, merc, quest-word, waypoint, gear_stat=str>=12]`, `writes_after_start: 0`, `worn_start_ok: true`, `run_label: Unverified`. The clean conditions (zero writes after start, worn set confirmed, judged) all hold; only the setup tag blocks Verified (`RunLabelOf`: tag must be EARNED or SETUP-EQUIPPED).

Pre-start writes in the cheat ledger (all `SETUP:` reasons, then one `runstart`): the gear tier (pack clear, items, str move, gloves, quiver; allowed by the tier) PLUS level 18, experience, stat points, skill points (hero "played sorceress clvl 18" tables, hand-bound attack), purse (gold 2900), every waypoint, quest records 4/1/2, belt cleared and four belt boxes (`pre.belt`, hp1 hp1 mp1 mp1; Paladin also `kit_extra` 2 hp1), hired merc plus merc level and life, life/mana to full. `-from-town` start is the plain town start, no position write.

Classifier (`internal/scenario/setup.go` ~l.353-366): `cheated` is true on tags merc, quest-word, waypoint, stat-write, difficulty, position and others; `otherWrites` is true when seeds exceed the gear plan or any verb exists (level, gold, belt). With a gear tier and either condition the tag is `CHEATED` plus `gear_tier=`. SETUP-EQUIPPED is only emitted when the gear tier is ALL the run writes before the start.

## (b) What the rules intend

- `docs/process/run-labels.md` Verified = "a fixed gear tier ... with the worn set confirmed at the run start", clean; maps SETUP-EQUIPPED tag + `gear_tier=` -> Verified, CHEATED -> Unverified.
- `docs/process/labels-and-claims.md` section 1: SETUP-EQUIPPED = the gear tier written before `runstart`, "levels, skills, quests and the boss kill are earned (the hero starts from a played clone). Any other pre write breaks the label." CHEATED includes "a pre write outside the tier kit".
- The same file line 22 (owner decision 2026-12-04) says kit-solid certifies "a hero at the gate's own level with the tier for that level, a capped purse, the gate's potions and the merc as the gate says". This reads as if level, purse, potions and merc belong to the kit, but it is a claim-wording rule; the label definition in section 1 and the code say the opposite. The two texts conflict.
- Earlier cells: grep of docs/probes finds no cell that printed `Verified, OFFICIAL`; `official-town-2026-12-06.md` labelled the town rows EXPLORATORY/dry runs, `solid-status-2026-12-06.md` states every arena cell is a CHEATED/IMPOSSIBLE setup usable only as "kit-solid (setup-equipped)". The label word Verified was never produced for the `-town` rows.

## (c) Classification

Not a classifier bug. The classifier implements the written label definition exactly: the town rows write level, stats, skills, quests, waypoints, purse, belt, merc, which the SETUP-EQUIPPED definition excludes. The row (not the code) cannot reach Verified. The row's own `provenance` text already says "CHEATED/IMPOSSIBLE-setup, SETUP-EQUIPPED ... label kit-solid ... only", i.e. it was written to the claim-wording rule (line 22), not the label rule. So: intended outcome under the current definition, plus a documentation conflict that needs an owner decision. The designed Verified path is the clone-staged row `official.sorceress-andariel-t18` (`pre.from_save` a played clone + `gear_tier` only); its clones `official-<class>-andariel` are not in the lab corpus on the Mac (see official-town-2026-12-06.md), so no such row can run there.

Because this is not a classifier bug, no code was changed.

## Proposal and owner decisions

Smallest honest options (pick one; I recommend A):

A. Keep the rules. Stage played clones (clvl 18, banked/played save with quests, waypoints, merc and skills earned) per class into the lab corpus and run the `from_save` rows (`official.<class>-andariel-t18`) with only the tier written. These print `Verified, OFFICIAL` honestly. Cost: corpus clones for Sorceress, Paladin, Necromancer plus a rerun on fresh registered seeds.

B. Define a new, named kit tier "gate kit" (decision for the owner, then a classifier change with tests for Sorceress, Paladin, Necromancer and a regression that a post-start write stays Unverified): level-to-gate, tier-capped purse, belt potions, merc, quest/waypoint access words declared in the row as `pre.gate_state` and listed in the tag as `gate_state=`; the label would be Verified (gate kit), a distinct claim from Verified (tier kit). Larger rule change, needs ADR, would be a weakening of "Any other pre write breaks the label" and so is the owner's call.

C. Keep the town rows Unverified and phrase the result as "kit-solid <class>/T18 (setup-equipped), Unverified" per labels-and-claims; "solid against d2d" then cannot rest on them.

Owner decisions: (1) A, B or C; (2) if B, are level, purse, potions, merc, quests and waypoints "gate state" (my view: level, purse, potions yes; quest words and waypoints only as access, not power); (3) fix the line-22 vs section-1 conflict in labels-and-claims.md either way.

Rerun needed: no rerun for a relabel (never relabel); under A or B a new run on fresh registered seeds is needed.
