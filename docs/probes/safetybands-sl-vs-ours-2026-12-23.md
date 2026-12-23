# Safety bands: SoloLeveling / SoloPlay versus ours (card safetybands, study only)

> status: STUDY (card TASK-75504, Fable gap S-6). Doc only; nothing adopted, no code, data or knob edited; not verified live. The 2026-12-22 SoloLeveling decision covers gear weights and builds, not safety bands. Tags: V = read in the cited file this session, U = not checked or inferred.

Prior art is GPL: values and ideas only, no code copied. Two checkouts exist under the prior-art dir, both read: `Kolbot-SoloPlay` (SP, commit 6ce7462) and `SoloLeveling` (SL, commit e938a70). Our classdata drink rows already cite SL, so SL is the reference of record; SP is shown where it differs.

## 1. Their values (per class, softcore unless stated)

All paths below are under the prior-art checkout dir of the worker host. Softcore = `me.hardcore`/`me.playertype` false.

| Setting | SP all classes | SP exceptions | SL | Cite |
|---|---|---|---|---|
| LifeChicken (leave game) | 10 (HC 45) | none | 10 (HC/ladder-HC 60) | V SP `Kolbot-SoloPlay/libs/config/Paladin.SoloPlay.js:83` (same line in the 6 other class files: Amazon 81, Assassin 80, Barb/Druid 83, Necro 82, Sorc 84); V SL `SoloLeveling/libs/config/Paladin.SoloLeveling.js:95`, Sorc `:98`, Barb `:95` |
| UseHP (healing potion below) | 75 (HC 90) | Sorceress 80 | 75 (HC 90) | V SP `Paladin.SoloPlay.js:90`, Sorc `Sorceress.SoloPlay.js:91`; V SL `Paladin.SoloLeveling.js:102`, Sorc `:105`, Barb `:102` |
| UseRejuvHP (rejuv below) | 40 (HC 65) | Sorceress 50 | 40 (HC 65), Sorceress 50 | V SP `Paladin.SoloPlay.js:91`, Sorc `:92`; V SL `Paladin.SoloLeveling.js:103`, Sorc `:106` |
| UseMP (mana potion below) | 55 (HC 75) | Barbarian 45, Sorceress 65 | 55, Sorceress 65 (HC 75) | V SP `Barbarian.SoloPlay.js:92`, `Sorceress.SoloPlay.js:93`; V SL `Paladin.SoloLeveling.js:104`, Sorc `:107` |
| UseMercHP (give merc a healing potion below) | 75 | none | 75 | V SP `Paladin.SoloPlay.js:93`; V SL `Paladin.SoloLeveling.js:105` |
| MercChicken / ManaChicken | 0 / 0 (off) | none | 0 / 0 | V SP `Paladin.SoloPlay.js:84-85`; V SL `Paladin.SoloLeveling.js:96-97` |
| TownHP (town portal when life below, TownChicken thread) | 35 softcore, 0 hardcore | none; builds repeat the same line | 35 softcore, 0 HC | V SP `Paladin.SoloPlay.js:86`, `Builds/Paladin.Start.js:36`; trigger V `libs/SoloPlay/Tools/TownChicken.js:175-176`; V SL `Paladin.SoloLeveling.js:98` |
| HPBuffer / MPBuffer / RejuvBuffer (potions carried beyond the belt) | 0 / 0 / 4 in the class file | per build, early: HP 2 to 8, MP 2 to 10 (`Builds/Paladin.Start.js:26,78-79`; value histogram over `libs/config/Builds`: HP 2 x20, MP 6 x15) | 0 / 0 / 4 if charm slot free | V SP `Paladin.SoloPlay.js:103-105`; V SL `Paladin.SoloLeveling.js:106-108,120` |

Findings about how they apply the lines (V `Kolbot-SoloPlay/libs/SoloPlay/Tools/ToolsThread.js`):
- The loop checks `hp < UseHP%` (drink heal), `hp < UseRejuvHP%` (rejuv), then `hp <= LifeChicken%` (leave the game at once, no reflex) at `:735-749`. Mana and merc lines follow at `:750-805`.
- Gap rules `:210-232`: healing and mana potion at least 1000 ms apart AND skipped while the game's potion state is active (state 100 for life, 106 for mana, `:210`); rejuv gap 300 ms (`:214`); merc rejuv 2000 ms (`:220`); any other type 8000 ms (`:226`). So SP never drinks a second healing potion while one is still working. Its 75 percent line is the margin that makes up for that lock.
- No per-class chicken, no hardcore-versus-softcore difference beyond the numbers above (V, all 7 class files read for the chicken and use lines). The only per-class differences are Sorceress (UseHP 80 in SP, UseRejuvHP 50, UseMP 65) and Barbarian mana 45 (SP only).

## 2. Our values

Defaults are Go constants in the knob table; classdata rows override only drink life and mana.

| Setting | Ours | Cite |
|---|---|---|
| Chicken line | 25 Normal/Nightmare, 30 Hell (combat.chickenPct, combat.chickenHellPct) | V `internal/env/tuning_combat.go:130` (defaults), `internal/combat/safety.go:331-336` (`chickenLine`) |
| What the chicken line does in softcore | `softcoreReflex`: ready rejuv, else ready heal, else a town portal in a fight, else (potion on cooldown) fight on; leave the game only with neither potion nor portal | V `safety.go:342-354`, used at `:376-378`; owner decision 2026-12-14 in the comment above it |
| Chicken line, hardcore | leave at the chicken line (after a ready rejuv; a heal only out of a fight or staged boss) | V `safety.go:379-392`; a hardcore safety rule block exists (`internal/combat/safetyrule.go:32`, `ForMode("hardcore")` `:58-86`), no profile in profiles.json sets one (U: not grepped in every file; `grep hardcore profiles.json` found nothing) |
| Healing potion below | knob 55; classdata row 75 for every profile except Paladin | V knob `tuning_combat.go:130`; V rows `internal/combat/classdata/profiles.json` (`"drink"` at lines 5, 88, 172, 237, 300, 625, 670, 729, 856, 978, 1115 ...; 27 of 32 profiles); V resolver `internal/combat/drinkrule.go:25-27,43-49`; read at `safety.go:414` |
| Rejuv below | 40, all classes (no per-class field in `DrinkRule`) | V `tuning_combat.go:130`; V `drinkrule.go:14-18` (the rule has `lifePct`, `manaPct`, `source` only); read `safety.go:411` |
| Mana potion below | knob 25; row 65 Sorceress, 55 other classes except Paladin | V `tuning_combat.go:130`, profiles.json rows as above (Sorc `:5`, Amazon `:625`); read `safety.go:426` (fighter sets mana 0 for Decide, so the resource policy owns it: `drinkrule.go:97` comment) |
| Paladin (5 profiles: base, hammerdin, hammerdin_zeal, palsac, zealer) | NO drink row: life 55, mana 25 from the knobs | V profiles.json entries at lines 365, 499, 1962, 2086, 2985 have no `"drink"` key (checked with a JSON load) |
| Portal early (fight, scroll, life below, above chicken line) | 40 | V `tuning_combat.go:130`, `safety.go:397-401` |
| Crowd / far-crowd lines | crowdDrinkPct 65, crowdPortalPct 70, crowdFarPct 55; Barbarian row 45 | V `tuning_combat.go:131`; V profiles.json `crowdPortalPct` 45 at `:1118` (barbsme) |
| Potion gap | 1000 ms heal and mana, 300 ms rejuv; below 30 percent life a heal is allowed while one works (`potionEmergencyPct`); above it only a higher tier or after the effect | V `tuning_combat.go:132`; V `internal/combat/potioneffect.go:6-12,46-64` (the game's effect model, class factor per class) |
| Merc potion | merc.potionLifePct 75, healing only, non-trivial fight, 4 s gap, never rejuv | V `internal/env/tuning_merc.go:62`, `internal/merc/gear.go:168-170`, `internal/combat/mercfield.go:17` |
| Merc chicken | none | V no merc leave-game rule found (`grep` in internal/combat, internal/merc) |
| Potion carry | loot.potionBuffer 4, potionBufferMana 2, rejuvSpare 3 (total) | V `internal/env/tuning_loot.go:83-85` and `docs/knobs.md:258-260` |
| Town trip | on an empty belt only (town.beltTrigger 1, the SL alignment); no life-percent town trigger beyond portalEarly | V `docs/knobs.md:224` |
| Band table by clvl and difficulty | exists, ONE default row (changes nothing), `BandedTuning` is not called by the fighter | V `internal/combat/bandhealth.json`, `bandhealth.go:117-125` ("not wired yet") |

Read paths: the Runner reads the profile row through `drinkLines` (`internal/bot/resource.go:581-600`, card sldrink-one-bot); the invariants, autopsy and drill-retreat sites still read the bare knobs (`drinkrule.go:101-103`), which only matters for diagnostics (U: not traced further).

## 3. Per class: SL value | ours | same? | safer

"Safer" means keeps the hero alive in a fight, ignoring potion cost. Life/Rejuv/Mana = drink lines in percent.

| Class | SL (life / rejuv / mana, chicken) | Ours (life / rejuv / mana, chicken) | Same? | Safer |
|---|---|---|---|---|
| Sorceress | 75 / 50 / 65, 10 | 75 / 40 / 65, 25 (soft: reflex) | life, mana yes; rejuv no (ours 40 vs 50) | SL on rejuv (earlier); ours on the exit (acts at 25 with potion or portal, SL leaves at 10, no reflex). V rows above |
| Amazon | 75 / 40 / 55, 10 | 75 / 40 / 55, 25 | yes on drink lines | ours (higher exit line, reflex) |
| Necromancer | 75 / 40 / 55, 10 | 75 / 40 / 55, 25 | yes | ours |
| Barbarian | 75 / 40 / 55, 10 (SP mana 45) | 75 / 40 / 55, 25 | yes (SL); SP mana differs | ours |
| Druid | 75 / 40 / 55, 10 | 75 / 40 / 55, 25 | yes | ours |
| Assassin | 75 / 40 / 55, 10 | 75 / 40 / 55, 25 | yes | ours |
| Paladin | 75 / 40 / 55, 10 | 55 / 40 / 25, 25 | NO: life 55 vs 75, mana 25 vs 55 | SL: it starts healing 20 points earlier and keeps mana flowing |
| Merc (all) | 75 heal, no chicken | 75 heal, no chicken | yes | equal |
| Hardcore (all) | 45 chicken, 90 / 65 / 75 | no row; knobs life 55, rejuv 40, chicken 25 (U that no hardcore run is planned) | no | SL; out of scope by the softcore decision |

Reading: since the 2026-12-21 sldrink cards our drink lines already equal SL's softcore lines for six of seven classes; the gaps are Paladin (no row, 5 profiles) and Sorceress rejuv (50 versus 40), and the exit line (ours 25 with a reflex, SL 10 with none).

## 4. Does adopting each difference move config_hash?

Sources: `docs/research/config-scope-2026-12-10.md` (config hash covers every knob value and its layer, plandata tables; embedded data outside plandata is not hashed) and `docs/probes/hash-classdata-2026-12-22.md` section 1 (V: the necroband edit to classdata changed the ship digest and left `--app` hash `39f8bed6fe65` alone; classdata and Go constants are not hashed; knob values are). Both docs are PROPOSALS to widen the hash; until one lands the statements hold (U: not re-run on the current tip, I did not run `effcfg`).

| Difference | Where the change would live | Moves config_hash? | Moves ship digest? | Behaviour that changes |
|---|---|---|---|---|
| Paladin drink row 75 / 55 | classdata `profiles.json` (5 rows), no Go | NO | yes (report-only, `ship_digest_blocking` false, V `docs/process/ship-digest.md:25`) | Paladin drinks a healing potion at 75 instead of 55, mana at 55 instead of 25; every Paladin run spends more potions and triggers the lines above (portal early 40, crowd 65) less often before a drink; the 5-class SL chain loses its one outlier |
| Sorceress rejuv 50 | needs a new `rejuvPct` field in `DrinkRule` (Go struct in `drinkrule.go:14-18`, plus validation) plus rows | NO (Go constant and classdata) | yes | Sorceress drinks rejuv at 50, earlier than 40; rejuv count in the belt (3 spare) drains faster |
| Barbarian mana 45 (SP only) | classdata row | NO | yes | Barbarian drinks mana later; SL itself says 55, so this is SP-only and not recommended |
| Chicken line 25 to 10 (SL) | knob default `tuning_combat.go:130`, or a class row | YES for a knob default (every knob value is hashed); NO for a classdata row | yes | in softcore the reflex still runs at the line, so a lower line delays the portal and the potion by 15 points of life; in hardcore it would delay the exit |
| Global drinkLifePct 55 to 75 | knob default | YES | yes | changes the unclassed fallback only (everything but Paladin already has the row); Paladin included |
| Town portal at 35 (SP TownHP) | would be a new line; ours is portalEarly 40 (higher, earlier) | knob: YES | yes | none worth adopting: ours already opens the portal above 35 |
| Merc lines | already equal | n/a | n/a | none |
| Potion gap lock (SP skips while the effect runs) | n/a, ours is looser | n/a | n/a | not adopted: ours drinks again below `potionEmergencyPct` 30 while an effect runs and card 75477 (branch agent/potiondrink2b, not read here, U) widens it for a crowd; SP's lock is the opposite direction |
| Band table rows by clvl and difficulty | `bandhealth.json` plus a wiring call | NO (data outside plandata) for the rows; the wiring is Go | yes | none until `BandedTuning` is called (V: not wired) |

## 5. Ranked change list (highest value, lowest risk first; nothing adopted)

1. Give the five Paladin profiles the SL drink row (75 life, 55 mana), classdata only. It removes the one class that still drinks at 55 and keeps 25 mana while the class has the most mana-hungry build (Hammerdin; U how heavily the resource policy already tops mana for it). Source tag `S SoloLeveling Paladin.SoloLeveling.js:102,104` (V read here). Risk: more potions spent; gold and the belt supply gate are the cost (U, no run). Hash: not config_hash; ship digest only.
2. Add a per-profile `rejuvPct` to `DrinkRule` and set Sorceress 50 (SL and SP both do). Small Go change (struct, validation, `ResolveDrink`/`DrinkLines` carry it, three read paths), no hash move. Value: the squishiest class gets its emergency potion 10 points earlier. Risk: a Go change needs a card and the two-build test; low.
3. Make the `DrinkReads` bare-knob sites (invariants, autopsy, drill-retreat) read the resolved row, so checks do not judge a class against the wrong line. Pure consistency, no play change (U: whether those sites matter to a gate).
4. Keep the chicken line at 25/30: SL's 10 exits later with no reflex and ours acts earlier with a potion or portal first. Not adopting is the safer choice and matches the owner's softcore decision; only worth a card if a run shows the reflex fires too early (no such evidence read).
5. Leave `bandhealth.json` unwired; band rows by clvl are a later A/B (V file note).
6. Do not copy SP's drink lock, SP's Barbarian mana 45 or SP's hardcore numbers (HC is out of scope).

## 6. The question the owner has to answer

Do you want the drink lines of SoloLeveling carried to the classes that still lack them, meaning Paladin 75/55 and Sorceress rejuv 50 (items 1 and 2), as a classdata and small-Go change that moves the ship digest but not `config_hash`, to be judged on the next earned run alongside the potiondrink2b fix? Or is the potion-not-drunk problem a timing matter (the effect lock and the crowd), so that raising lines before that fix lands would only muddy the earned run?

Open points not settled here: Paladin's mana behaviour under the resource policy (U); whether any run exists where life 55 for Paladin was the cause of a death (not searched); the card 75477 branch diff (not read).
