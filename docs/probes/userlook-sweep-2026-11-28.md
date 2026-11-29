# User-look sweep, 2026-11-28

Policy (user, 2026-11-28, [ADR 0031](../adr/0031-synthetic-proof-over-user-look.md)): a condition that needs the user to see or approve something live is dismissed unless it cannot be proven synthetically (taste, feel). Synthetic proof is enough: scenarios, scripted API calls, headless-browser clicks with screenshots, replays, differentials. The user reports what feels off afterwards. Source: `data/darklaunch/*.json` (`why_off`, `enable_criteria`) and the knob descriptions in `internal/env/tuning*.go`.

Applied in this branch: only rows whose git status is `dark` (open). Rows already `enabled`, `default-on`, `retired` or `by_design` are listed for the record and not edited. No knob default and no code changed.

"Live drill" in a row means an agent-run drill on a lab instance or sandbox; it is not a user look and stays as it is. Only user or owner looks and owner-go clauses are in scope.

## Open rows (status dark): rewritten

| Row | Condition found | Synthetic proof | Result |
|---|---|---|---|
| bot.arbiterShadow | "owner go per family" | Replays, incident scenarios, 24 h invariant watch with auto revert already named | REWRITTEN: go clause dropped |
| loot.rulesEngine | "owner go" after the stage 1 replay | Replay vs pickit differential on recorded drops, then one sandbox 24 h watch | REWRITTEN: go clause dropped, sandbox watch named |
| ui.managementFast | "Live check of equip/drop/stash from the viewer" | Headless-browser clicks with screenshots plus API calls, read back from the item list | REWRITTEN |
| combat.minionRead | "Necromancer live drill" | Agent drill, census vs fork read over a scripted summon sequence | REWRITTEN: says agent-run, no user look |
| input.planner | "Live skill-select drill on 2 classes" | Agent drill, active skill read back after each select | REWRITTEN: says agent-run |
| input.hotkeyMap | "hotkey drill" | Agent drill, hotkey file read back, key selects skill | REWRITTEN: says agent-run |
| bot.admission | shadow replay "reviewed sample", 24 h watch | Review is an agent review of logged lines; no user look | KEEP: no user condition |
| nav.fullGrid | A/B nav drill | Agent drill | KEEP: no user condition |
| nav.warpRead | warp drill | Agent drill | KEEP: no user condition |
| quests.layoutRead | quest layout drill | Agent drill | KEEP: no user condition |

## Rows not open: not edited (listed so the sweep is complete)

| Row (status) | Condition | Synthetic proof | Proposed text or verdict |
|---|---|---|---|
| agency.autoAlloc (enabled) | "Owner go" | Build-lock drill green is the proof | Proposed: "Build-lock drill green; no owner go" |
| agency.planner (default-on) | "owner go for mode 2" | Mode 2 was deleted in card plannerclose | Moot, row is history |
| bot.arbiterControl (enabled) | "owner go per family" | arbiter-replay verdict, incident scenarios, 24 h watch | Proposed: drop "owner go per family" |
| bot.arbiterFamilies (enabled) | none (45 min watch) | n/a | KEEP |
| bot.diffReadyV2 (enabled) | "an owner-go verb exists"; "owner granting the hop by hand" for a week | The verb is a product feature (owner grants the Nightmare hop); the check on a throwaway hero is agent-run | KEEP: product OWNER DECISION (mode gate). Only the live-check part is agent-run |
| bot.tickLogSec (default-on) | "owner approved 2026-11-28" | Already approved | Moot |
| combat.deliveryExpect / deliveryUpkeep / checkpointEnable / threatDodge / missileDodge / standOK (enabled) | live drill | Agent drills and scenarios | KEEP: agent-run, no user look |
| quests.boardSM / stepExec / refusalPark / resumeAfterDeaths (enabled) | scenarios and 24 h watch | n/a | KEEP |
| town.plan (enabled) | "owner looks before 3 to 5, ADR 0028" | Stage scenario sets green, invariant counts (invmon) before and after, 24 h watch | Proposed: "scenario set green per stage and invmon counts do not rise; no owner look". Needs the user's word, since ADR 0028 names the look; the policy covers it, ADR 0028 itself is not edited here |
| items.advisor (enabled) | "d2-sme reviews the advice lines" | d2-sme is an agent | KEEP: not a user look |
| loot.vault (default-on) | "Vault page live check; owner go" | Headless-browser clicks and API calls on the Vault page | Proposed: "Vault page scripted check green (screenshots), no owner go" |
| watch.paletteFeed (default-on) | "Owner go after viewer check" | Viewer fetch with the palette feed on, byte count compared to the feed off | Proposed: "feed size and viewer render checked by script" |
| items.ladderRunewords (by_design) | "Owner go (ladder context)" | n/a | KEEP: product OWNER DECISION (ladder mode) |
| resource.pointsDecisions / gearDecisions (by_design) | "Owner go only" | n/a | KEEP: product OWNER DECISION (the player decides, user decision) |
| ladder.enabled, town.identifyTome (by_design) | permanent mode switch / option | n/a | KEEP: product OWNER DECISION |
| bot.cubeJobs, bot.mercReviveUnverified, invdesk.*, bot.zoneModel, resource.skillCapPerLevel, bot.portalGuard, bot.farmReset (retired or enabled) | live drill, A/B, "sandbox day" | Agent drills | KEEP: no user condition |

## Knob descriptions (internal/env/tuning*.go)

Descriptions say "unverified live", "off until a live drill" or "U until a live drill" for combat.missileDodge, minionRead, threatDodge and standOK, and "UNVERIFIED live" for the merc Str/Dex knob. These are honesty tags about an agent drill, not user looks. KEEP, and no code is changed here (the brief forbids it).

## What stays a user look (taste and feel)

Nothing in the ledger is purely taste today. Rows that stay with the owner are product decisions, not looks: the by_design rows above, the mode gates `ladder.enabled` and `items.ladderRunewords`, and the Nightmare hop grant in `bot.diffReadyV2`.

## Open question for the coordinator

`town.plan` (owner looks before stages 3 to 5, ADR 0028) is the one place where an ADR requires a look. The policy covers it; the proposed text above awaits the coordinator's word, so the row is not edited (it is `enabled`, not open).
