# Backlog cleanup, shard todo1 (2026-12-20)

> status: current. Card bcleantodo1 (TASK-75231), branch agent/bclean-todo1, coordinator cleanup RULES of 2026-12-20. Every card of the shard (93 To Do cards) is examined once; the reason is on the card (`result:` for closed cards, `lane_note:` for kept, parked or deferred ones). Tags: V read from git or a ledger file in this job, S read from a card or doc, U not shown.

Context used for every row: the dark-launch ledger files under `data/darklaunch/`, `git log origin/main`, the card files, the owner freeze (AGENTS.md Freeze; Act 1 open for other classes after the Paladin earned kill, Act 2 for other classes only after Paladin is green in Act 2; no new Act 3 to 5 chains).

## Summary

93 cards: 23 Done (16 obsolete or superseded, 7 finished with offline or live evidence), 23 Deferred (parked with an unpark condition), 47 kept To Do (lane and reason checked; town5 and arenagates left `now`; 13 dependency lines removed, on Done cards or a wrong root, and 4 added: town5 -> malusgold, dlv-aim-point -> pointtrap, town10 -> arbmig, arbmig -> dlgradbot). No duplicates closed as such (manaidle closes partly as a duplicate of earlyrules). No lane label changed: every card already had one lane label consistent with its owns.

Open questions: (1) owner: is the Windows PC lab still part of the d2lod lab (four venuslab cards parked)? (2) lane-lab: was the artserve process, tunnel and token torn down (TASK-74699 has no record)?

## Chain roots

- TASK-757 town5: ALIVE (town.plan stays enabled-not-default, extended by the owner 2026-12-18). Dependents: townflip TASK-972 (kept on it), town10 TASK-763 (its real gate is the arbiter leaving shadow, so moved to arbmig TASK-973). town5 now waits for malusgold TASK-74864.
- TASK-19 and TASK-1292 are not in this shard (their dependents are Proposed cards of other shards).

## Table

| TASK | old | new | lane | reason + evidence | open question |
|---|---|---|---|---|---|
| TASK-723 | To Do | To Do | bot, later | dlv-upkeep-minions: AC 2 moot (combat.deliveryUpkeep default-on mode 2, V ledger); AC 3 A11 for summoner specials kept; Done dep 721 removed | |
| TASK-727 | To Do | To Do | bot, later | dlv-aim-point: AC 1 scenarios ran RED 2026-12-17; now depends on pointtrap TASK-74865; Done dep 726 removed | |
| TASK-730 | To Do | To Do | bot, later | dlv-press: A1 rate and race x20 remain; Done dep 726 removed | |
| TASK-731 | To Do | To Do | bot, later | dlv-move-tele: D22, row 16/A5, race x20 remain; Done deps 720, 721 removed | |
| TASK-732 | To Do | To Do | bot, later | dlv-move-melee: race x20 and live rows remain; waits for 730, 731 | |
| TASK-757 | To Do | To Do | bot, next (was now) | town5 root alive; AC 3 waits for malusgold TASK-74864 (RED 4/4, V card); Done dep 715 removed | |
| TASK-763 | To Do | To Do | bot, later | town10: dependency moved 757 -> arbmig TASK-973 (AC 2 is the arbiter leaving shadow); Done dep 715 removed | |
| TASK-972 | To Do | To Do | bot, later | townflip: owner kept town.plan dark until the earned runs (V ledger 2026-12-18); Done deps 955, 758, 759, 761 removed | |
| TASK-973 | To Do | To Do | bot, later | arbmig: AC 2 now depends on dlgradbot TASK-74799 (graduate or by_design bot.arbiterControl) | |
| TASK-983 | To Do | Done (obsolete) | bot | bsmdef: quests.boardSM graduated default-on and deleted in gradwave-quests b91c59b86e (V); restart drill never recorded, not claimed | |
| TASK-1628 | To Do | Deferred | lab, parked | arenagates: cheated-arena level re-derivation overtaken by the owner order 2026-12-17 (SL align, earned runs decide); sweep never written up (V probe doc) | |
| TASK-1677 | To Do | To Do | lab, next | paladinrow: row still asserts an uncast buff (V readycombat.json unchanged); hygiene fix | |
| TASK-1714 | To Do | Deferred | lab, parked | necroarena: cheated arena gate read conflicts with SL alignment and the earned rule; Necromancer path is act1-ready-necromancer 2026-12-20 | |
| TASK-1735 | To Do | To Do | bot, later | monxp: still the 10 x mlvl fit (V code) | |
| TASK-1736 | To Do | Done (obsolete) | bot | monretreat: d2d is the product engine; fiddyn TASK-1721 found Andariel equivalent (S) | |
| TASK-1792 | To Do | To Do | bot, later | roadmanasupply: AC 2 unmet; manaKitFit default-on; current Sorceress analysis is sordeath TASK-75026 | |
| TASK-1873 | To Do | To Do | bot, later | act2xp: rows still missing (V csv); Act 2 open for the Paladin | |
| TASK-1875 | To Do | To Do | bot, later | act2targets: name list still in target.go (V) | |
| TASK-1877 | To Do | To Do | bot, later | mercboss: no boss damage percent read (V grep); waits for D13 | |
| TASK-1879 | To Do | To Do | core, next | summonercaster: quick stale check, test absent (V) | |
| TASK-1902 | To Do | Done (offline) | bot | flatwatch: all boxes ticked, delivered by nestfight/pinfirst (1891, 1892 Done) | |
| TASK-1903 | To Do | Done (offline) | bot | holyfirst: opt-in data variant, A/B no difference (direction only), boxes ticked | |
| TASK-1908 | To Do | To Do (partial) | bot, later | potionact: chooser on main, walk open; matters from Act 2 | |
| TASK-1909 | To Do | To Do (partial) | bot, later | bosscure: thawing line for Duriel open; Mephisto frozen | |
| TASK-2001 | To Do | To Do (partial) | ops, next | priorartprocess: register update and next sweep card open | |
| TASK-2025 | To Do | Done (offline) | bot | evademask: always on, pure tests; rode in the earned pin 6c033f5d1 (V ancestor), no targeted live read | |
| TASK-2027 | To Do | Done (obsolete) | lab | mercdrink: merc.potionLifePct already 75 = SoloPlay since 2f2ebddc09 (V); SL-align rule | |
| TASK-2028 | To Do | To Do (partial) | bot, later | shrinewell: lab count and walk wiring open | |
| TASK-2029 | To Do | Done (obsolete) | lab | stagehold: pre-pull hold built default-on (2f2ebddc09, V); earned kills exist | |
| TASK-2047 | To Do | Deferred | bot, parked | affixrows: rows empty in Normal; Nightmare/Hell follow the frozen Acts 3-5 | |
| TASK-2049 | To Do | Deferred | bot, parked | earlyrules: data-only, defaults = today; Koolo values deviate from SL setup | |
| TASK-2061 | To Do | Deferred | bot, parked | andgateladder: community arena study predates SL alignment; earned Paladin kills | |
| TASK-2062 | To Do | Deferred | bot, parked | sorcfirevs: SL Sorceress Start is CB + Static to 28 (S inventory doc); Sorceress dies on the road, not at Andariel | |
| TASK-2063 | To Do | Deferred | bot, parked | stairstage: pull hold default-on (andystage) | |
| TASK-2064 | To Do | Done (obsolete) | bot | antidotekit: Andariel row already pre 1, carry 4, merc 4 (V encounters.json) | |
| TASK-2065 | To Do | Deferred | bot, parked | rogueandy: free Rogue auto-claim decided (ADR 0039) | |
| TASK-2066 | To Do | Deferred | bot, parked | necroiron: profiles already order Iron Maiden on bosses (S necro audit) | |
| TASK-2067 | To Do | Deferred | bot, parked | gaspotions: new play behaviour outside the SL setup | |
| TASK-2068 | To Do | Deferred | bot, parked | townchip: unpark on andyledger attempts data | |
| TASK-2069 | To Do | Deferred | bot, parked | bloodpool: terrain kite study | |
| TASK-2070 | To Do | To Do | bot, later | xpcrosscheck: cheap data read, no play change | |
| TASK-2087 | To Do | To Do (partial) | ops, later | calledgraph: AC 2 needs the Redivivus clone | |
| TASK-2089 | To Do | To Do | lab, later | serverhost: docs-only go/no-go, no consumer waiting | |
| TASK-2090 | To Do | Done (obsolete) | core | savetools: stdlib-only module; own save reader exists (V files) | |
| TASK-2121 | To Do | To Do (partial) | bot, next | kolbotbuffs: cited by the Barbarian Act 1 audit (candidate 6) | |
| TASK-2122 | To Do | Deferred | bot, parked | kolbotsorccaps: Hydra/Thunder Storm final-build skills | |
| TASK-2123 | To Do | Deferred | lab, parked | kolbotsorcmeasure: Meteor/Nova/Mephisto cells; Mephisto Act 3 frozen | |
| TASK-2124 | To Do | To Do (partial) | bot, later | kolbotpaladin: only the Vengeance driver open | |
| TASK-2125 | To Do | To Do | bot, next | kolbotbarbmarks: Barbarian Act 1 audit candidate 6 (Act 1 open for other classes) | |
| TASK-2126 | To Do | To Do | bot, later | kolbotamazon: early skills relevant to Act 1 Amazon | |
| TASK-2127 | To Do | To Do | bot, later | kolbotassassin: check against the Assassin audit first | |
| TASK-2128 | To Do | Deferred | bot, parked | kolbotdruid: Volcano/Armageddon/Hurricane final-build skills | |
| TASK-2129 | To Do | To Do | bot, later | kolbotnecro: curse ladder and CE touch the Necromancer Act 1 path | |
| TASK-2130 | To Do | Deferred | ops, parked | kolbotrecast: poisonnova and javelin final builds | |
| TASK-2131 | To Do | To Do | lab, later | kolbotranges: early ranged reach for other classes | |
| TASK-2300 | To Do | Done (obsolete) | lab | kolbotlane2: rules in the earned pin (V ancestor 5d0543fb84); cheated arena never run | |
| TASK-2242 | To Do | Done (offline) | lab | townstall: cause named and detector fixed (S probe doc) | |
| TASK-2243 | To Do | Done (offline) | lab | packfull: items listed (values U), rule built 983564222c | |
| TASK-2251 | To Do | Done (obsolete) | bot | mercantidote: built default-on by stage2 530c90d2aa (V knob) | |
| TASK-2252 | To Do | Done (obsolete) | bot | stageonce: built default-on by stage2 530c90d2aa; phase in the earned kill log | |
| TASK-2253 | To Do | Done (obsolete) | bot | townloopguard: bot.townLoopTrips built in fca2e262ce (V) | |
| TASK-2254 | To Do | Done (obsolete) | bot | manaidle: rule 1 exists (resource.idleBasicClvl); rule 2 duplicates earlyrules | |
| TASK-2255 | To Do | Deferred | bot, parked | sfopener: SL Sorceress already plays Static Field | |
| TASK-2256 | To Do | Done (obsolete) | bot | mercwhen: decided by the owner (ADR 0039) | |
| TASK-2257 | To Do | Deferred | bot, parked | necrostance: Koolo stance, SL rule | |
| TASK-2258 | To Do | Done (obsolete) | bot | palfirezeal: Paladin follows SL by owner order; earned kills | |
| TASK-2259 | To Do | Deferred | lab, parked | codexscenarios: lab time goes to earned runs | |
| TASK-2261 | To Do | Deferred | ops, parked | venuslabops: PC lab unused for d2lod since 2026-12-06 (V git log) | Is the Windows PC lab still part of the d2lod lab? |
| TASK-2262 | To Do | Deferred | lab, parked | venuslabdrill: same | same |
| TASK-2263 | To Do | Deferred | lab, parked | venuslabledger: same | same |
| TASK-2264 | To Do | Deferred | lab, parked | venuslabsweep: same | same |
| TASK-2345 | To Do | To Do | api, later | returndecisions: ADR 0034 follow-up, unbuilt (V); after Act 1/2 per order of work | |
| TASK-2346 | To Do | To Do | bot, later | rulesfreeze: same; TASK-19 root Deferred, ladder.cards 0 | |
| TASK-2347 | To Do | To Do | bot, later | sheettrim: same; budget decided in ADR 0034 | |
| TASK-2348 | To Do | To Do | bot, later | onedial: same; one dial decided in ADR 0034 | |
| TASK-2349 | To Do | To Do | bot, later | setuppicks: design page absent (V) | |
| TASK-2350 | To Do | To Do | bot, later | qretire: waits for 2345, 2346, 2347 | |
| TASK-2351 | To Do | To Do | api, later | noadvice: 'Worth making' still built (V advisorsection.go) | |
| TASK-6910 | To Do | Done (obsolete) | lab | slgearres: A/B question decided by the owner SL switch 2026-12-17; seeds 2604/2605 never added | |
| TASK-16600 | To Do | Done (obsolete) | lab | soakmac1208: 0.1.5 verdict never written; release now 0.1.9 (V gates.json) | |
| TASK-74321 | To Do | To Do | lab, next | planswitchdrill: respec.planSwitch dark, review_by 2026-12-23 (V) | |
| TASK-74613 | To Do | To Do | lab, next | andyledger: columns still absent (V grep) | |
| TASK-74614 | To Do | Done (obsolete) | lab | earnedfixes: both fixes inside the earned-kill pin (V ancestors); hold-fired question stays on TASK-74603/74604 | |
| TASK-74628 | To Do | To Do | ui, next | uiattachver: waits for attach404 (Verify) | |
| TASK-74675 | To Do | Done (offline) | bot | skilltabsrc: AC 2 overtaken by the owner decision 2026-12-17 ('Combat Skills') | |
| TASK-74699 | To Do | To Do | lab, next | artserve: server ran (74782 cites it) but no teardown record | lane-lab: is the art server, tunnel and token torn down? |
| TASK-74781 | To Do | Done (live via UI) | api | herostatapi: fixture carries the fields, wirecheck green (V run), 74782 saw them live | |
| TASK-74799 | To Do | To Do | bot, next | dlgradbot: owner decision 2026-12-16; four rows past review_by (V) | |
| TASK-74800 | To Do | To Do | ship, later | dlgradship: conditional on 74799 | |
| TASK-74864 | To Do | To Do | bot, next | malusgold: fresh lab finding; blocks town5 TASK-757 | |
| TASK-74865 | To Do | To Do | bot, next | pointtrap: fresh lab finding; blocks dlv-aim-point TASK-727 | |
| TASK-74866 | To Do | To Do | bot, next | sorcdodge: fresh lab finding | |
| TASK-74875 | To Do | To Do | lab, later | pr29run: decomp-lane request, read-only emulator run | |
