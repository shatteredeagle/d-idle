# Proposed cards triage, 2026-12-10

> status: point-in-time read of `backlog/tasks` at origin/main 35c0592de. Nothing here edits a card; the coordinator decides what to close.

Tags: V = read in this repo at that commit (file, commit or `git log` line named); U = my judgement.

## Summary

- 195 task files carry `status: Proposed` at that commit (the brief said about 87 of 172; the count is by the `status:` key of each card file, V). Verdicts: STALE 104, LIVE 54, BLOCKED 22, OWNER 9, READY 6 (counts re-derived by the generator, V).
- Main finding: most Proposed cards are not open work. 104 were merged with every real acceptance box ticked, but their status never left Proposed (the "status sync" commits do not move them). A batch close by the coordinator would cut the board roughly in half (U on the mechanism, V on the per-card evidence below).
- Only 6 cards are READY offline, and none moves the release gate much. The gate value sits in LIVE cards (night window): the 8 h soaks and the Andariel no-regression arms.
- Release gate used for ranking (docs/decisions.md lines 180 and 195, V): Andariel 8 of 10 fresh seeds per class under strict Verified; 8 h soak per OS; the update path (0.1.6 is an rc, rc016 merged).

Verdict key: READY = startable offline now; LIVE = needs the night window (or a lab/Mac run); BLOCKED = names its blocker; STALE = already done by merged work; OWNER = needs a user decision (question stated).

## Top 10 READY by release-gate value

Only 6 cards are READY, so slots 7 to 10 are LIVE cards whose offline prep can start now and which carry the gate. Ranking is U.

| # | Card | Verdict | Why it ranks here |
|---|------|---------|-------------------|
| 1 | TASK-1811 ciwinfix | READY | Windows leg of the release: the fix is on main (ci.yml:68 `core.longpaths`, V); read one windows-latest run and tick the box. Minutes of work. |
| 2 | TASK-1327 towerguard | READY | Sorceress low-mana hero in the Forgotten Tower is closed out by the guard; Sorceress is one of the classes in the 8 of 10 gate. Offline, two-class test. |
| 3 | TASK-1314 skb-unsupported | READY | Charge still driver none on Paladin builds (docs/skill-proof-matrix.md:45, V); decide block or dormant, test that no band depends on it. |
| 4 | TASK-2231 mercwire | READY | Merc aura plan in the town hire code (Normal default unchanged). Small, low value. |
| 5 | TASK-2201 respecwire | READY | Respec Owned counts from the hero scan. Small, low value. |
| 6 | TASK-45 upstream-next | READY | Docs only, no PR. No gate value. |
| 7 | TASK-25755 strfloor | LIVE | Prep: write the 8 h soak plan and checks. Linux 8 h soak with Str 12 by clvl 4 and body armour by clvl 8 is the only open box. |
| 8 | TASK-25748 winsmoke | LIVE | The Windows 8 h soak path: script and test merged, the 30 min smoke on the test PC is not run (PC unreachable then). |
| 9 | TASK-1617 macdeploy | LIVE | Mac leg of the 8 h soak: workflow and scripts merged, CI run and artifact check open. |
| 10 | TASK-2200 andystage | LIVE | Andariel pull hold and merc potion line shipped ON; the 8 per arm no-regression check for Paladin and Sorceress is the open box. |

## Table

Columns: id, card, title, verdict, evidence. Sorted by verdict, then id.


### READY

| id | card | title | verdict | evidence |
|---|---|---|---|---|
| TASK-1314 | skb-unsupported | block skills with no driver that profiles still name | READY | offline: profile bands/test for the unsupported tier (Charge still driver none, docs/skill-proof-matrix.md:45 V); skb-paladin-dead and skb-sorc-lightning already merged, this one is not |
| TASK-1327 | towerguard | mid-route verdict for the 3-mana-potion Forgotten Tower | READY | offline test on two classes; no merge for towerguard in git log V; sorcstall road guard (TASK-1325) is the template |
| TASK-1811 | ciwinfix | Windows CI job needs long paths to check out | READY | fix 2dde1d7b5 is on main (ci.yml:68 core.longpaths V); remaining box = read one windows-latest CI run and tick |
| TASK-2201 | respecwire | fill RespecState.Owned from the hero scan and run the g | READY | offline wiring card "not started" per its result; low value (respec Owned counts) |
| TASK-2231 | mercwire | let the town hire code read merc.AuraPlan (Prayer tempo | READY | offline wiring card "not started" per its result; low value (merc.AuraPlan in hire code, Normal default unchanged) |
| TASK-45 | upstream-next | next upstream PR batch candidates (one open batch at a  | READY | docs only: candidate table for the next upstream PR batch, no PR opened; no release-gate value |

### LIVE

| id | card | title | verdict | evidence |
|---|---|---|---|---|
| TASK-103 | fid-poison-res-diag | diagnose Freshe poison resist 6 in d2d, absent in game. | LIVE | needs the d2d item list with socket contents and a game.exe read (hidden instance) |
| TASK-105 | fid-fixtures | create the true fresh Paladin and a sorc-6 with gear te | LIVE | needs a fresh Paladin and a clvl 6 Sorceress created through OOG on a hidden instance |
| TASK-1136 | missilekind | combat.missileDodge writes no evidence line against Glo | LIVE | needs a debug missiles reply from one evid.missile-dodge lab run, then green on two classes |
| TASK-1137 | amazonbow | a fresh Amazon on the default bow table loses her javel | LIVE | merged offline fix (3e417a758); AC3 amazon.level-1-30 lab run open |
| TASK-1291 | skp-paladin-default | proof paladin default: Blessed Hammer, Holy Shield, ... | LIVE | m-26 proof card, partial (probe doc merged); needs a zero-write lab run |
| TASK-1292 | skp-sorceress-cold | proof sorceress cold: Ice Blast, Glacial Spike, ... | LIVE | m-26 proof card, partial (probe doc merged); needs a zero-write lab run |
| TASK-1295 | skp-amazon-default | proof amazon default: Exploding Arrow, Multiple Shot, . | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1296 | skp-amazon-javelin | proof amazon javelin: Lightning Bolt, Poison Javelin, . | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1297 | skp-amazon-multishot | proof amazon multishot: Multiple Shot, Magic Arrow, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1298 | skp-assassin-default | proof assassin default: Fire Trauma, Quickness, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1299 | skp-barbarian-default | proof barbarian default: Frenzy, Bash, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1300 | skp-barbarian-frenzy | proof barbarian frenzy: Frenzy, Double Swing, Bash, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1301 | skp-barbarian-warcry | proof barbarian warcry: War Cry, Bash, Double Swing, .. | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1302 | skp-druid-default | proof druid default: Eruption, Firestorm, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1303 | skp-druid-fire | proof druid fire: Eruption, Firestorm, Molten Boulder,  | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1304 | skp-druid-tornado | proof druid tornado: Twister, Arctic Blast, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1305 | skp-necromancer-default | proof necromancer default: Bone Spear, Teeth, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1306 | skp-necromancer-bonespear | proof necromancer bonespear: Bone Spear, Teeth, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1307 | skp-necromancer-poisonnova | proof necromancer poisonnova: Poison Nova, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1308 | skp-necromancer-summoner | proof necromancer summoner: Teeth, Bone Armor, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1309 | skp-paladin-hammerdin | proof paladin hammerdin: Blessed Hammer, Smite, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1310 | skp-paladin-hammerdinzeal | proof paladin hammerdin_zeal: Blessed Hammer, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1311 | skp-sorceress-blizzard | proof sorceress blizzard: Blizzard, Glacial Spike, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1312 | skp-sorceress-fire | proof sorceress fire: Fire Ball, Fire Bolt, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1313 | skp-sorceress-lightning | proof sorceress lightning: Charged Bolt, ... | LIVE | skill-proof run per build (m-26, verify live, CHEATED allowed per owner 2026-12-01); lab zero-write run + proven.json promotion |
| TASK-1454 | bundleuserdir | didle launcher sets D2D_USER_DIR=<bundle>/data on every | LIVE | merged; remaining: Windows drill on the test PC |
| TASK-1475 | skpbarb | Barbarian CHEATED skill-proof row (frenzy build) | LIVE | merged PARTIAL, CHEATED; Frenzy blocked, one more run for per-skill result |
| TASK-1512 | didlestatus | didle status and stop, state.json schema 2, last-exit.j | LIVE | merged; remaining: real Windows and Linux desktop drill |
| TASK-1594 | cainfix4 | the player''s Cain report tap passes the reward hold | LIVE | merged; remaining: Smith split reached in a live PG run |
| TASK-1596 | navsweep | Andariel route sweep, seed 104 door chain and no_path r | LIVE | merged; remaining: sweep of exploratory seeds 200-239 |
| TASK-1615 | earnedsorc | earned Sorceress to Andariel, seed 7 verified, held-out | LIVE | merged; remaining: run seeds 401-403 and a verdict per seed |
| TASK-1617 | macdeploy | Mac bundle CI workflow, deploy and soak scripts | LIVE | merged; workflow now on main, remaining: CI run green and artifact verified |
| TASK-1618 | sorcfields | Sorceress leveler starts a fresh game instead of poor A | LIVE | merged; remaining: lab before/after clvl 14 to 18 minutes |
| TASK-1643 | navbot | nav inference measurement and bot-only nav fixes | LIVE | merged; remaining: nav sweep before/after on the same seeds |
| TASK-1650 | engagefix | melee fights finish: fight completion, no mid-fight can | LIVE | merged; remaining: before/after arena metrics, seeds 800-807 |
| TASK-1651 | townnpcpreset | town NPCs found from the level''s preset reply, uncheat | LIVE | merged; remaining: uncheated Act 3 town shop/repair/hand-in run (Larzuk/Anya parks noted) |
| TASK-1658 | sorcstatic | default Sorceress owns Static Field and Frost Nova? (ow | LIVE | owner decided 2026-12-04 (Static Field at clvl 6, merged); remaining: Duriel/Mephisto arena cells n>=8 |
| TASK-1804 | openwait | open the dashboard only after the server answers | LIVE | merged; remaining: timing check on the Mac |
| TASK-1813 | navstall | melee blocked-swing memory, watchdog typed park nav_no_ | LIVE | merged; remaining: before/after nav sweep, runner judged |
| TASK-216 | ready-audit | live read of Player.Resist on Nightmare and Hell charac | LIVE | live read of Player.Resist on Nightmare and Hell characters, zero setup writes |
| TASK-2200 | andystage | Andariel staging gaps (pull hold, merc potion line 75) | LIVE | merged; remaining: no-regression arms 8 seeds per arm, A/A |
| TASK-23800 | gatekn2 | expose fullKitPotions, minPotionPrice and GearGateLevel | LIVE | merged; remaining: run the arms (no lab run yet) |
| TASK-23901 | planrespecgold | paid plan-switch respec wired to the fork verb debug re | LIVE | merged; remaining: live drill of the paid plan-switch respec (a later card) |
| TASK-2400 | beltrefill | field belt refill and belt-first potion counting for th | LIVE | merged offline part; remaining: seeds registered, three arms on the lab |
| TASK-2430 | stage2 | Koolo and SoloPlay research in the bot (restock visit,  | LIVE | merged ON; remaining: 8 fresh seeds per arm no-regression on the clvl 18 Andariel cell |
| TASK-2440 | wiredeliv | call the Kolbot research deliverables (shrines, hammer  | LIVE | merged ON, offline tests only; remaining: no-regression cells and shrines-per-game measure |
| TASK-2472 | barbsmelevers | portal-first crowd rule and Howl crowd row for the Barb | LIVE | merged; remaining: paired 16-seed measurement with A/A first |
| TASK-25200 | phase2arms | paired earned rows for the keep line and merc revive ca | LIVE | merged; remaining: paired earned runs judged |
| TASK-2560 | slgear | gear score equip knob and fresh Paladin to Andariel A/B | LIVE | merged; remaining: A/B rows on the Mac lab |
| TASK-25748 | winsmoke | one-command Windows bundle smoke and soak (winsoak.sh) | LIVE | merged; remaining: 30 min Windows smoke on the test PC (PC was not reachable) |
| TASK-25755 | strfloor | the app allocator applies the class Strength floor (bod | LIVE | merged offline fix; remaining: new 8 h soak, Str 12 by clvl 4, body armor by clvl 8, shop spent > 0 |
| TASK-40 | tpreserve-live | prove the scroll reserve and no-portal leave with the t | LIVE | read the tp field in the next gate or soak lines, F2b confirm or refute |
| TASK-990 | ckptlive | Checkpoint portals live drill: portal cast, retreat at  | LIVE | checkpoint portals drill on a hidden instance, UNVERIFIED knob |
| TASK-998 | flipwave2 | flip arbiterControl and stepExec on one sandbox, 24 h w | LIVE | flip arbiterControl and stepExec on one sandbox, 24 h watch |

### BLOCKED

| id | card | title | verdict | evidence |
|---|---|---|---|---|
| TASK-1331 | fam-dlv | delivery drivers family (parent of the dlv-* slices) | BLOCKED | family parent; single AC "all child cards Done"; description is a TODO stub |
| TASK-1332 | fam-town | town.plan stages family (parent of town1..town12 and it | BLOCKED | family parent; single AC "all child cards Done"; description is a TODO stub |
| TASK-1333 | fam-vaulttabs | vault tabs build family (parent of the tab, shop, cube  | BLOCKED | family parent; single AC "all child cards Done"; description is a TODO stub |
| TASK-1334 | fam-vaultv | Ethereal Vault V-series family (parent of vaultv0..v7 b | BLOCKED | family parent; single AC "all child cards Done"; description is a TODO stub |
| TASK-1572 | earnedandy | accelerated earned Paladin run to Andariel | BLOCKED | staged setup-equipped run recorded as BLOCKED in its probe doc section 5 (merged earnedandy, other 6 boxes ticked) |
| TASK-736 | dlv-cleanup | delete skills.json, skillKinds, profile bands, class sw | BLOCKED | needs every driver knob at 2 for an agreed number of green nightly runs, then a CI literal check at zero (AC1-2 V) |
| TASK-745 | mgonejob | merge gate as one locked builder job; failing tests and | BLOCKED | parked; ops-repo work (builder job), not this tree |
| TASK-936 | epic-act1 | Act I complete in Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-937 | epic-act2 | Act II complete in Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-938 | epic-act3 | Act III complete in Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-939 | epic-act4 | Act IV complete in Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-940 | epic-act5 | Act V complete in Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-941 | epic-class-amazon | Amazon playable through Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-943 | epic-class-barbarian | Barbarian playable through Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-944 | epic-class-sorceress | Sorceress playable through Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-945 | epic-class-paladin | Paladin playable through Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-946 | epic-class-druid | Druid playable through Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-947 | epic-class-assassin | Assassin playable through Normal | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-948 | epic-normal | Normal difficulty complete (Acts I to V) | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-949 | epic-nightmare | Nightmare difficulty complete | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-950 | epic-hell | Hell difficulty complete | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |
| TASK-951 | epic-merc | mercenary hire, revive and gear per act | BLOCKED | epic rollup (lane later, m-22): done only when its child cards and live criteria close; living status in docs/epics/ |

### OWNER

| id | card | title | verdict | evidence |
|---|---|---|---|---|
| TASK-107 | h1baseline | H4 and H1 baseline sessions (the user plays 1 h watchin | OWNER | the owner plays a 1 h session. Question: are the H1/H3/H4 comparison sessions still wanted after ADR 0018 and ADR 0036, or retire the card? |
| TASK-112 | h3verdict | H3 orders session and the H1 verdict (the user plays 1  | OWNER | the owner plays a 1 h session. Question: are the H1/H3/H4 comparison sessions still wanted after ADR 0018 and ADR 0036, or retire the card? |
| TASK-114 | designbrief | design brief v1 (the loop that won, three metrics with  | OWNER | draft brief for the grill. Question: is a design brief v1 still wanted now ADR 0036 (accepted 2026-12-09) set the agency contract? |
| TASK-246 | sessions | H4/H1, H3 and 4-hour away runs with one record format | OWNER | merge TASK-43/110/134 into one session record; needs the owner session. Question: keep or retire the H4/H1/H3/away session set? |
| TASK-248 | awaydrill | 4-hour away run and return-screen read | OWNER | 4 h unattended run plus owner reads the return screen in under 3 min. Question: when does the owner do it (also needs the night window)? |
| TASK-29 | testerpack | install path, tester pack with guide and first-stranger | OWNER | Docker tester pack, re-scoped 2026-11-10. Question: is a compose tester pack still wanted now the standalone bundle (0.1.6 rc) is the install path (decisions D1-D10 2026-11-30)? |
| TASK-420 | stashany | stash and take from anywhere as an unlockable feature | OWNER | card: "decide the unlock trigger and the fidelity marking". Question: what unlocks stash-from-anywhere and is it marked non-vanilla? |
| TASK-56 | fidprobe-vendor | vendor stock and quote probe, phase 2 | OWNER | blocked on the owner answer to open question 4 (input on the hidden game.exe instance) and on fidprobe-core |
| TASK-999 | classorder1 | owner picks the class order after Sorceress and Paladin | OWNER | owner names the next two classes after Sorceress and Paladin (waiting-owner) |

### STALE

| id | card | title | verdict | evidence |
|---|---|---|---|---|
| TASK-10501 | sliceab3 | clock check and 36-seed Paladin slice A/B | STALE | merged 52445ee0a; every AC ticked; status never moved off Proposed |
| TASK-108 | qdensity | question-density variant as data (ladder catalogue vari | STALE | card text: deferred 2026-11-07 (ADR 0018), superseded; questions system parked by owner |
| TASK-1139 | auraoffclass | the invariant monitor writes aura-off for a Barbarian ( | STALE | 94ace4b09 "clsfix: aura-off watches only toggled auras" cites TASK-1139 V; card still shows 0/2 |
| TASK-115 | qqueue | questions queue for the player''s return; remove the 45 | STALE | card text: deferred 2026-11-07 (ADR 0018), folded into returnscreen (TASK-127); questions system parked by owner |
| TASK-1474 | updwire | launcher sets DIDLE_BUNDLE_DIR and DIDLE_DATA for the b | STALE | ec6091c09 "bannerkind: Status.Kind (container/bundle)" supplies the missing status field (engine.go:73 V); plan env part merged |
| TASK-1520 | sorcenergy2 | Sorceress default table becomes the energy plan | STALE | 4e54cf6d0 merged, both real AC ticked (energy table is the default) |
| TASK-1627 | maclab | Proving Ground on the Mac minis, remote dispatch | STALE | result says verified live on M4 and M1 (pallheld T18 Andariel seeds 560-562, 0 deaths); last box left unticked |
| TASK-18101 | modevars | mode overlay file, loader and validation | STALE | merged d7db1b548; every AC ticked; status never moved off Proposed |
| TASK-18301 | modeguard | test that fails on a hardcore-flag read outside the con | STALE | merged 4e4d091ea; every AC ticked; status never moved off Proposed |
| TASK-18302 | labelrows2 | fixed-kit label rule note and relabel test | STALE | merged f22b5dbf2; every AC ticked; status never moved off Proposed |
| TASK-18901 | marks | call the earned currency Marks in user-visible text | STALE | merged 44bbc3c85; every AC ticked; status never moved off Proposed |
| TASK-18902 | ignorelist | draft ignore list of CRT code in game.exe for d2decompe | STALE | merged 45a6df3e8; every AC ticked; status never moved off Proposed |
| TASK-19000 | earnedsnap | earned before-andariel snapshots, inventory and plan | STALE | merged 5393ab586; every AC ticked; status never moved off Proposed |
| TASK-1901 | packbuffer | a pack buffer of potions separate from the belt (SoloLe | STALE | merged 4523feafc; every AC ticked; status never moved off Proposed |
| TASK-19100 | vfromgate | Verified from gate label tier below strict Verified | STALE | merged 8c8587f93; every AC ticked; status never moved off Proposed |
| TASK-19101 | upd014compat | does the 0.1.4 client accept a one-manifest release wit | STALE | merged 86fd45e12; every AC ticked; status never moved off Proposed |
| TASK-19400 | modewire | wire the mode overlay into cmd/d2bot, start log line an | STALE | merged 11e21869c; every AC ticked; status never moved off Proposed |
| TASK-19410 | modeclass | class rows and the game hardcore bit at character load | STALE | merged d5c961a8b; every AC ticked; status never moved off Proposed |
| TASK-19600 | gateprof | add gate_profile to the three official Andariel town ro | STALE | merged e5d05765d; every AC ticked; status never moved off Proposed |
| TASK-19701 | sorcgear | Sorceress earned row sorc-b sets leveler.gearScore so a | STALE | merged ed264b252; every AC ticked; status never moved off Proposed |
| TASK-19901 | macsoakprog | macsoak records progress, disk, relaunches, log and a v | STALE | merged d9275af74; every AC ticked; status never moved off Proposed |
| TASK-19903 | labelpredict | predict the best run label of each scenario row offline | STALE | merged 6abcaf2ca; every AC ticked; status never moved off Proposed |
| TASK-19904 | reachtest | offline check that every build table reaches the road l | STALE | merged 706317fa1; every AC ticked; status never moved off Proposed |
| TASK-21701 | updbase | DIDLE_UPDATE_BASE dev-only drill override | STALE | merged 838c2905d (updcards); every AC ticked |
| TASK-21901 | updui | Settings Updates row, Check now, once-a-day check | STALE | merged 838c2905d (updcards); every AC ticked |
| TASK-21902 | rel016draft | 0.1.6 release notes draft (first stable) | STALE | merged 838c2905d (updcards); every AC ticked |
| TASK-23001 | d2dbin | one lab binary pointer (d2d.current + d2dbin.sh) | STALE | merged 659415f06; every AC ticked; status never moved off Proposed |
| TASK-23101 | planrespec | scope the Plan page change-plan respec (not built) | STALE | merged 3cb84b496; every AC ticked; status never moved off Proposed |
| TASK-23501 | planrespecgo | player plan switch uses the free respec first, then gol | STALE | merged 8a87a9e42; every AC ticked; status never moved off Proposed |
| TASK-24311 | knobwf | expose worthFloor and earlyGap as knobs (defaults uncha | STALE | merged 630fcea48; every AC ticked; status never moved off Proposed |
| TASK-2461 | levelfresh | fresh to clvl 18 leveling row (stop_on level_at_least)  | STALE | merged 317be36db; every AC ticked; status never moved off Proposed |
| TASK-2468 | barbsme | veteran review of the Normal Barbarian Andariel failure | STALE | merged ce730a046; every AC ticked; status never moved off Proposed |
| TASK-24701 | taskids | collision-free task ids across worktrees | STALE | merged 9b5240a93; every AC ticked; status never moved off Proposed |
| TASK-25301 | knobh2 | expose potion-trip gold, poverty sell items, left-behin | STALE | merged bbe0b9e95; every AC ticked; status never moved off Proposed |
| TASK-25302 | earnedpal2 | register earnedpal2 Paladin seeds 2628-2631 | STALE | merged 37d0cf946; every AC ticked; status never moved off Proposed |
| TASK-25701 | soakamend | soak record 0.1.5 verdict amended (plumbing PASS, progr | STALE | merged f59099233; every AC ticked; status never moved off Proposed |
| TASK-25703 | soakplan | macsoak plan line, points-spent verdict, --plan | STALE | merged 0af142b44; every AC ticked; status never moved off Proposed |
| TASK-25704 | soaktoken | macsoak plan token from data/watch.token | STALE | merged 1d78cfddc; every AC ticked; status never moved off Proposed |
| TASK-25705 | palearned | Paladin earned-save Andariel row | STALE | merged 7d1394ea5; every AC ticked; status never moved off Proposed |
| TASK-25706 | engflags | engine and bot launch-flag audit, packaged app vs caps | STALE | merged f1468c794; every AC ticked; status never moved off Proposed |
| TASK-25707 | bundlepay | bundle starts d2d with --vault-pay, strips stale D2BOT_ | STALE | merged 7d9c62e7e; every AC ticked; status never moved off Proposed |
| TASK-25708 | readcombat | bundle starts d2d with --read-combat | STALE | merged 4ca2eda3a; every AC ticked; status never moved off Proposed |
| TASK-25711 | decisions1208 | record the 2026-12-08 owner decisions | STALE | merged 7c6d75d5d; every AC ticked; status never moved off Proposed |
| TASK-25712 | rel016 | prepare didle 0.1.6 (first stable) release metadata and | STALE | merged d306270e8; every AC ticked; status never moved off Proposed |
| TASK-25713 | clfix | release notes pick Unreleased plus newest section by na | STALE | merged ebb289376; every AC ticked; status never moved off Proposed |
| TASK-25714 | vaultgold | app preset turns the Vault gold reveal and finished pla | STALE | merged dc692fd93; every AC ticked; status never moved off Proposed |
| TASK-25715 | planswitchon | plan switch on in the d.idle app preset (free token) | STALE | merged eb5095b5c; every AC ticked; status never moved off Proposed |
| TASK-25716 | nightflake | fix three nightly test flakes (invdesk race, didleboot  | STALE | merged 718dfb3bc; every AC ticked; status never moved off Proposed |
| TASK-25717 | act2val | Act 2 validation plan (state, quest checklist, class ga | STALE | merged 61a324081; every AC ticked; status never moved off Proposed |
| TASK-25718 | decomp46 | Countess firewall and Blood Raven raise and arrow, game | STALE | merged 8dff0c368; every AC ticked; status never moved off Proposed |
| TASK-25719 | decomp47 | monster missile flight (L6) and hit recovery (L10), gam | STALE | merged 8025b000b; every AC ticked; status never moved off Proposed |
| TASK-25721 | act2offline | Act 2 offline checks O1-O7 (reachcheck, drop-requires s | STALE | merged 4507f6476; every AC ticked; status never moved off Proposed |
| TASK-25722 | decomp48 | monster attack cadence L7, game.exe vs d2d vs bot | STALE | merged ee5c3b650; every AC ticked; status never moved off Proposed |
| TASK-25723 | act2floors | one owner for Act 2 floors, pinned by a golden test | STALE | merged f55a13939; every AC ticked; status never moved off Proposed |
| TASK-25724 | summjournal | Summoner chunk ends at the town thanks talk (record 12  | STALE | merged 1a727cc23; every AC ticked; status never moved off Proposed |
| TASK-25725 | decomp49 | Fallen pack integration (rally, group corpse search, ra | STALE | merged 2c6ae22ed; every AC ticked; status never moved off Proposed |
| TASK-25726 | decomp50 | Act 1 unique and champion mod runtime effects (F20) | STALE | merged 3c02e1490; every AC ticked; status never moved off Proposed |
| TASK-25727 | decomp-syn | decomp45 to 50 synthesis (engine deviations, bot fix ca | STALE | merged d2e50abe2; every AC ticked; status never moved off Proposed |
| TASK-25728 | bfdata | bot data fixes from decomp45-50 synthesis (ranks 1,2,4) | STALE | merged 719432fb0; every AC ticked; status never moved off Proposed |
| TASK-25729 | timingfix | two bot tests stable under host load | STALE | merged 51eec9d31; every AC ticked; status never moved off Proposed |
| TASK-25730 | soak016 | Linux 0.1.6 soak verdict and the clvl 13 plateau | STALE | merged 66e328519; every AC ticked; status never moved off Proposed |
| TASK-25731 | fidelity-apply | apply decomp45-50 synthesis edits to the Act 1 fidelity | STALE | merged 4d9fbd810; every AC ticked; status never moved off Proposed |
| TASK-25732 | appprog | the d.idle app runs gear, merc and Act 1 quests on its  | STALE | merged e92afab29; every AC ticked; status never moved off Proposed |
| TASK-25733 | phase2int | phase 2 interim results 2026-12-09 | STALE | merged ce9b1dfa8; every AC ticked; status never moved off Proposed |
| TASK-25734 | decomparms | knobs and paired arms for decomp synthesis ranks 3 and  | STALE | merged 7e92d8985; every AC ticked; status never moved off Proposed |
| TASK-25735 | decomp51 | d2d side of the Fallen Shaman raise reach (harness on r | STALE | merged 738409424; every AC ticked; status never moved off Proposed |
| TASK-25737 | dp51rev | independent review of the Fallen Shaman raise-reach cla | STALE | merged 11c70f77a; every AC ticked; status never moved off Proposed |
| TASK-25739 | decomp52 | Act 1 think differentials replayed at the newest fork h | STALE | merged d8638fb5a; every AC ticked; status never moved off Proposed |
| TASK-25740 | decomp53 | L9 monster path and crowd at doors and corners vs game. | STALE | merged 70d471303; every AC ticked; status never moved off Proposed |
| TASK-25741 | soaktrip | soak tripwires, fail-closed verdict, app-preset lab row | STALE | merged 26d9a11ba; every AC ticked; status never moved off Proposed |
| TASK-25742 | labdriver | tested lab driver, watchdog and compare in the repo | STALE | merged 20269e599; every AC ticked; status never moved off Proposed |
| TASK-25743 | effcfg | resolved effective config dump and release feature asse | STALE | merged 9321b3c14; every AC ticked; status never moved off Proposed |
| TASK-25744 | engline1209 | pin the 20261209 engine line (didle-line-20261209) for  | STALE | merged 259f733c9; every AC ticked; status never moved off Proposed |
| TASK-25745 | soaktrip2 | merc tripwire conditional on Blood Raven | STALE | merged afdfad4f1; every AC ticked; status never moved off Proposed |
| TASK-25746 | glossaryticks | add mode end tick and strike tick to the glossary | STALE | merged f5a7a94e4; every AC ticked; status never moved off Proposed |
| TASK-25749 | grill0006 | prebrief for idle-vs-play-balance | STALE | merged 07a83e6f3; every AC ticked; status never moved off Proposed |
| TASK-25750 | ghclean | GitHub cleanup of open PRs and issues 2026-12-09 | STALE | merged f5d04b39a; every AC ticked; status never moved off Proposed |
| TASK-25751 | rel016docs | 0.1.6 notes update | STALE | merged 5a5bbb0bb; every AC ticked; status never moved off Proposed |
| TASK-25752 | rel016fix | correct the Paladin earned control count in the 0.1.6 n | STALE | merged 2e1f9ce49; every AC ticked; status never moved off Proposed |
| TASK-25753 | soakboss | why Andariel waits in soak linuxsoak2 | STALE | merged efb2de826; every AC ticked; status never moved off Proposed |
| TASK-25754 | soakarmor | why the soak Sorceress has no body armour | STALE | merged a05d6d99d; every AC ticked; status never moved off Proposed |
| TASK-25756 | adr0036 | land the grill 0006 outcome: ADR 0036 (proposed), its d | STALE | merged 077639e52; every AC ticked; status never moved off Proposed |
| TASK-25758 | decomp55 | active rooms, first think, rally, Resurrect step | STALE | merged 2aeaaa4cb; every AC ticked; status never moved off Proposed |
| TASK-25759 | classfloor | Strength floor from class traits data | STALE | merged 4d638b75c; every AC ticked; status never moved off Proposed |
| TASK-25761 | adr0036acc | owner accepts ADR 0036 as written (2026-12-09), with th | STALE | merged a7dd8ea2b; every AC ticked; status never moved off Proposed |
| TASK-25762 | decomp54 | Act 2 think differentials replayed at the newest fork h | STALE | merged 44b2acbb5; every AC ticked; status never moved off Proposed |
| TASK-25763 | hcdouble | hardcore feat counts double toward account unlock | STALE | merged b805c0f1f; every AC ticked; status never moved off Proposed |
| TASK-25764 | forkflip | switch the lab line to rebase-20261208 (verify, flip, r | STALE | merged c50a41859; every AC ticked; status never moved off Proposed |
| TASK-25765 | agencydocs | docs follow ADR 0036 agency contract | STALE | merged 0c54c6cc5; every AC ticked; status never moved off Proposed |
| TASK-25766 | linuxsoak3 | shipped-config tripwire switch and the 0.1.6 Linux soak | STALE | merged e9b6bd2ed; every AC ticked; status never moved off Proposed |
| TASK-25767 | tunefix | saved tuning.json layers over the app preset instead of | STALE | merged 72f9850c6; every AC ticked; status never moved off Proposed |
| TASK-25768 | zeromod | item tooltip never shows +0 Life or Mana | STALE | merged f2523bd27; every AC ticked; status never moved off Proposed |
| TASK-25770 | vaultaudit | Vault actions and flows audit, ranked refinements | STALE | merged c2b8ad25c; every AC ticked; status never moved off Proposed |
| TASK-25775 | relvault | 0.1.6 release notes for the Vault work | STALE | merged f7ad482ac; every AC ticked; status never moved off Proposed |
| TASK-25776 | macswitch | character switch parks over stale files, preflight, hea | STALE | merged 801b298b2; every AC ticked; status never moved off Proposed |
| TASK-25777 | statdesc2 | item property wording sweep (singleskill, %d, repair, c | STALE | merged 952bf8046; every AC ticked; status never moved off Proposed |
| TASK-25778 | rel016notes | 0.1.6 notes for character switching and item tooltips | STALE | merged 2793584ef; every AC ticked; status never moved off Proposed |
| TASK-25780 | rc016 | publish 0.1.6 as a release candidate | STALE | merged 0c060590e; every AC ticked; status never moved off Proposed |
| TASK-26101 | soakbind | macsoak binds the bundle''s effective config hash and s | STALE | merged 83f707009; every AC ticked; status never moved off Proposed |
| TASK-26201 | pgnight | Proving Ground nightly red since 12-04, diagnosis and l | STALE | merged bb2794450; every AC ticked; status never moved off Proposed |
| TASK-26202 | gateown | one owner per gate conflict (registry and pin test) | STALE | merged de5d6691b; every AC ticked; status never moved off Proposed |
| TASK-26203 | denarm | paired Den of Evil arm (SoloLeveling vs SoloPlay vs our | STALE | merged d9c08f7a0; every AC ticked; status never moved off Proposed |
| TASK-9504 | sliceab | A/B of the boss slice cadence fix (#2376) on Andariel k | STALE | NOT RUN (M4 disk full); superseded by TASK-9902 and TASK-10501 which ran the slice A/B on the M4 (merged) |
| TASK-9902 | sliceab2 | rerun of the slice A/B on the M4 (TASK-9504 follow-up) | STALE | merged 42f485093; every AC ticked; status never moved off Proposed |
