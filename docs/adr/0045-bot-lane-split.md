---
status: accepted
date: 2026-12-20
decision-makers: owner
---
# 0045: The bot lane splits into bot (campaign and orchestration) and hero (combat and economy)

Source: owner, 2026-12-20 (V, relayed by the coordinator in the brief of card lanesplit): "start the lane-bot split". The owner named the shape: `bot` keeps the campaign and orchestration side with the hot file `internal/bot/goal.go`; a new lane takes the combat and economy side. Amends [ADR 0044](0044-lanes-first-revision.md) item 1 (the lane list). The path map, the lane name, the tie-break rules and the relabel plan are the worker's design inside that order, measured below; the owner or the coordinator may move a package later with one manifest line.

## Context

- The bot lane owned all of `internal/` and `data/` that no other rule claims: 2,962 tracked files and 79 Go packages under `internal/` (V, `python3 -I tools/lanes/check.py --list bot` on origin/main bd986c0417). It had 534 open `lane-bot` cards (status not Done; 590 lane-bot labels in all), one lead session and the one hot file `goal.go` (V, `tools/lanes/relabel_cards.py`).
- Branches merged to main in the 30 days from 2026-11-20 (V, `docs/research/lane-drafts/botsplit.py --until origin/main`): 860 touched the old bot lane. Under the new map 518 (60 %) touch only bot, 133 (15 %) only hero, 209 (24 %) both.
- Cards whose `owns:` touch the old bot lane, all statuses (V, same script): 1,192; 679 bot only, 205 hero only, 308 both.
- Imports between the two sides' `internal/` packages (V, `go list`): bot to bot 61, bot to hero 27, hero to hero 58, hero to bot 12. The hero to bot edges: `combat` reads `admit`, `arbiter`, `journal`, `ladder`, `nav`; `gear`, `resource` and `town` read `plandata`; `town` reads `ladder` and `leveler`; `hotkeymap` reads `agency`; `loadoutwords` reads `unlock`. There is no clean layer: bot calls hero and hero reads bot's plan tables and decision record.
- How the map was chosen (`docs/research/lane-drafts/botsplit.py` reproduces the final numbers; the per-package moves were measured the same way against the owner's list): starting from the owner's list, each package was moved alone between the sides and the count of merged branches touching both sides was re-measured. Moving `combat` to bot would cut the seam by 37 branches but halve the hero lane's own work (134 to 69 hero-only branches), so it stays hero. `admit` (10 fewer seam branches on bot, no hero-only loss), `survival` (4), `power` (2) and `danger` (1) go to bot. `leveler` on hero adds 15 seam branches, so it stays bot. Wire files of `cmd/d2bot` assigned by content would save 3 seam branches only, so `cmd/d2bot` stays whole. Moving `plandata` to hero adds 36.
- The areas manifest (`tools/areas/areas.tsv`, areas proposal 2026-12-14) already cut bot into loop, plan, quests, nav, combat, town and vault. The split follows those areas where the numbers agree.

## Decision Outcome

1. **A new session lane `hero`** (label `lane-hero`): how the hero fights, drinks, loots, shops and keeps items. `bot` keeps where the hero goes and why. Name: short, lowercase, no clash with ui, api, bot, core, lab, ship, ops, decomp, board or commons.
2. **Path map** (`tools/lanes/lanes.tsv`, section "hero"; longest prefix wins):
   - hero, `internal/`: `combat` (with `classdata`), `town` (with `belt`, `hand`, `panel`, `sim`), `resource`, `loot`, `lootrules`, `gear`, `gearscore`, `merc`, `repair`, `supply`, `invdesk`, `itemreq`, `bulkid`, `charms`, `cubejobs`, `cuberecipes`, `appetite`, `tidy`, `vault`, `vaultplace`, `vaulttabs`, `vaultcube`, `vaultkeep`, `ether`, `advisor`, `loadout`, `loadoutwords`, `delivery`, `hotkeymap`, `d2dloot`, `d2dtown`, `d2dmerc` (32 prefixes, 37 packages).
   - hero, knob files in the core package `internal/env`: `tuning_combat`, `tuning_identify`, `tuning_invdesk`, `tuning_items`, `tuning_loot`, `tuning_merc`, `tuning_resource`, `tuning_town`, `tuning_vault` (and the tests of combat, items and vault, which were core by accident).
   - hero, data by consumer: `data/bulkid`, `data/capabilities`, `data/gearTiers`, `data/loadout`, `data/vault`, `data/questitems`, `data/research`; `tools/capgen`; the contracts `combat-loop`, `town-basics`, `merc-policy`, `vault-tabs` and the digests `combat`, `town-economy-loot`.
   - bot keeps everything else it had: `internal/bot`, `cmd/d2bot`, task, nav, boss, questboard, questspec, talk, ops, leveler, points, buildfile, levelplan, campaign, plandata, admit, arbiter, decide, ladder, journal, attempt, agency, power, danger, survival, readiness, diffready, unlock, automation, goldfarm, pact, playcap, modevars, skilltree, reach, the d2d adapters `d2denv`, `d2dworld`, `d2dcombat`, the other knob files, the other `data/` trees, `docs/classes/` and the bot tools.
   - `data/ffmpeg/` moves to ship (its only consumer is `cmd/didlepack`). No core path moves.
3. **Default.** `internal/` and `data/` still default to bot. A new hero package needs its manifest line (and its area line) in the card that creates it.
4. **Straddlers and tie-breaks.**
   - `cmd/d2bot` is the composition root: all of it is bot, including the `*wire.go` files that wire hero packages. Bot integrates the binary.
   - `internal/plandata` (plan and build tables) is bot although hero packages read it: a table change is a bot card; the hero call sites ride in a linked hero card.
   - `internal/power/profiles.json` (bot) carries a block generated by `tools/capgen` (hero): the generated block rides along in the capgen card, never hand-edited there.
   - A file whose package is in one lane and whose content belongs to the other (as `internal/bot/vaultkeep.go`) follows its package.
5. **Cross-lane jobs.** A job across bot and hero is one card per lane, linked with `dependencies:`: the hero card first (package and tests, main green alone, new code unused or behind its knob), the bot wiring card after it. An exported change in a bot package hero imports (`plandata`, `nav`, `journal`, `ladder`, `leveler`, `admit`, `arbiter`, `agency`, `unlock`) is the bot card first.
6. **Hot files.** `internal/bot/goal.go` stays bot's, one integrator per day, unchanged. The hero lane's busiest file (`internal/combat/fighter.go`, 58 merged branches in 30 days) is not made a hot file here; that is the owner's list in AGENTS.md.
7. **Areas.** `tools/areas/areas.tsv` follows: `hero/vault` (the closed pilot area, file `lanes/hero/vault/CLAUDE.md`), `hero/combat`, `hero/town`; bot keeps `bot/loop`, `bot/plan` (now with leveler and buildfile), `bot/quests`, `bot/nav`, and `bot/survival` (agency, power, danger, survival, boss); `bot/vault` names the vault wiring in `cmd/d2bot` and `internal/bot`.

## Consequences

- **Labels of existing cards.** Open lane-bot cards (status not Done) are relabelled by `python3 -I tools/lanes/relabel_cards.py --write`, run by the coordinator once the card cleanup of 2026-12-20 has merged. Dry run on origin/main bd986c0417: 107 move to lane-hero (every `owns:` path in hero, ignoring core, commons and board paths), 249 stay bot, 121 are mixed and stay lane-bot until a lead takes one and the coordinator splits it, 57 carry paths of a third lane (api, lab, ship, ops) and are left as they are. Done cards keep their label.
- **Tools.** `tools/lanes/check.py` and `tools/backlog/check.py` know `hero` and `lane-hero`; `backlog/config.yml` lists the label; `tools/lanes/supervise.sh` needs no change (a lane is any `lane-<name>` worktree). The hero lane session starts like the others (`supervise.sh start hero`), in a worktree `lane-hero` linked with `tools/ops.sh link --lane hero`, when the owner or coordinator decides.
- **Cost.** About a quarter of the branches that touched the old bot lane (209 of 860) would now be two cards. The bot lane keeps the larger share of the work (727 of 860 branches touch it); the hero lane takes 342 branches' worth of work off its queue.
- **AGENTS.md** names the session lanes; its Lanes paragraph is changed by the coordinator with the text in the card lanesplit report.

## Alternatives considered

- **Split by area into more lanes** (nav, quests, plan as their own lanes). More seams for one lead each, and nav and quests both run through `internal/bot`; not taken now.
- **Move `cmd/d2bot` wire files to hero by content.** 3 fewer seam branches out of about 225, and every new wire file would default to the wrong lane; not taken.
- **Put `plandata`, `leveler`, `points`, `buildfile` on hero** (the build side). 38 more seam branches; not taken.
- **Strict layering (hero never imports bot).** Would need `nav`, `plandata`, `journal` and `ladder` in hero or core, against the owner's shape; not taken. The 12 hero to bot edges are named above so a later move can target them.

## Rollback

Revert the merge of card lanesplit and run `relabel_cards.py --from hero --to bot --write` if the relabel ran. No code moved and no import changed.

## Evidence

- `docs/research/lane-drafts/botsplit.py` (the numbers above), `tools/lanes/relabel_cards.py` (the relabel counts), `tools/lanes/test_check.py` (`test_real_manifest_bot_hero_split`), `tools/areas` tests.
