# Milestone map 2026-11-29 (TASK-1251)

> status: current. The code is the source: `tools/backlog/milestone_map.py` (rules) and `tools/backlog/milestone_fill.py` (backfill). Page of the live numbers: docs/MILESTONES.md.

User request 2026-11-29: every initiative is its own Backlog.md milestone with all its cards under it. This page records how the 1029 cards that had no milestone got one. The 189 cards that already carried m-0 to m-4 kept theirs (V: `git diff` of the backfill commit adds one `milestone:` line per file and changes nothing else).

## Rules, in order (first hit wins)

1. **Initiatives**, by card id (the title part before the colon), full match:

| Milestone | Card ids |
|---|---|
| m-13 Dark ledger | `dark-<knob>` mirror cards (tools/backlog/darkcards.py) |
| m-5 Vault tabs | tabstore tabplace twinsafe filterscope appetite forkcube tabwire tabapi tabui revealoverlay tabshop shopwire shopui cubeback cubewire cubeui tabsscen tabs-docs tabs-pg porter* lootspec lootspec2 adr29 |
| m-6 Combat loadout | loadout* words* demo-* p<N>-* |
| m-7 Item generator fidelity | itemgen* itemoracle* upgrade-remake-trace cubemods |
| m-12 Sandboxes and autodeploy | imgroll* shim* bootpid adfix* sandbox* autodeploy* flipwave* |
| m-8 Fork and upstream sync | forkrebase* forkintegrate* forksync* forkreq* upstreamsync* upstreamindex* rollout* drift* |
| m-9 Dark ledger closeout | *grad ledenable* ledexec userlook watch2h townplanwaive zoneretire cuberetire plannerclose admission* mgmt* inputminion* hotkeyfix retiredfiles gridfix navproof grad<N> led<N> darkthrottle autoflip flipfix* ledgerflips evid<N> fastlane lootstage<N> |
| m-10 Backlog and merge tooling | cardsync* backlogsync boardfix* milestones mergeq* mergefix* ops<N> catchup* backlog* openspec* cards* mglanes roadfresh |
| m-11 Legit hero generator and test heroes | legit* herokit herotpl herorebuild herogen hero* pal19* clone* specfix fromsave d2tools |

2. **Kind** `upstream-pr` goes to m-18 Upstream PRs (decomp).
3. **Older-era areas**, first by card id, then (second pass) by a title keyword:

| Milestone | Card ids | Title keywords |
|---|---|---|
| m-18 Upstream PRs (decomp) | pr* verify* p<N>posted/cr decomp<N> nexthit gearabsorb* | upstream, CodeRabbit, PR |
| m-19 Watch screen and UI | ui* video* viewer* electron* desktop* overlay* *fit minimap* art* layouteditor maphistory* | watch screen, /watch, watch page |
| m-24 Research and reviews | fable* road<N> roadmap* decisions* mine<N> *review grill* morning sweep<N> | review, survey |
| m-12 Sandboxes and autodeploy | devp<N> deploy* autorevert* devupdate* | sandbox |
| m-25 Fidelity gates | fid* ready* oracle* emu* parity* fidelity* | game.exe, fidelity, oracle |
| m-14 Proving Ground and lab | pg* drill* lab* soak* campaign* tapall stage<N> malus* *night toolstrade* survival* longlane | Proving Ground, scenario, drill, soak, lab night |
| m-20 Loot and vault (legacy) | vault* loot* stash* equip* tidy bulkid* itemverbs* labels idfast pickup* ether* | vault, loot, stash, ETHER |
| m-15 Town and economy | town* shop* sell* gold* belt* repair* merc* kit* purse* identify* potion* akara* | town, shop, vendor, gold, belt, repair, merc |
| m-16 Quests and navigation | quest* cain* act<N>* nav* map* warp* route* bsm* countess* andariel* duriel* summoner* walk* exits* grid* zone* door* board* opsquest* layout* | quest, nav, path, warp, Act N, Cain, zone, map |
| m-17 Combat (legacy) | dlv-* combat* necro* druid* cls* class* aura* skill* dodge* kill* amazon* missile* reflex* attack* minion* tele* hotkey* fight* | combat, skill, class names, monster |
| m-22 Agency, ladder and epics | epic-* agency* alloc* ladder* levelsim plan* replan build* dp* whynot* choose* | ladder, agency, planner, build plan |
| m-21 Bot core and arbiter | arb* outcome* ckpt* checkpoint* surv* recover* fix<N> sec<N> savesafe logsink flake* | arbiter, checkpoint, recovery, watchdog |

4. **Fallback by track label**: metacurrency to m-3 Metacurrency v1; tester and onboarding to m-1 Friends build; fidelity to m-25; ladder to m-22; gate to m-14.
5. **Fallback by component label**: watch to m-19, container to m-1, d2d to m-25, ops to m-23 Lab ops and tooling, docs to m-24, bot to m-21.
6. Nothing matched: `unassigned` (the backfill leaves the card alone and lists it). Result of the run: **0 unassigned** (V: `python3 -I tools/backlog/milestone_fill.py` before `--write`).

## Result of the backfill (V: milestone_fill.py dry run on the tree of 2026-11-29)

Bot core and arbiter 127, Watch screen and UI 117, Proving Ground and lab 109, Quests and navigation 107, Upstream PRs (decomp) 100, Combat (legacy) 83, Town and economy 56, Loot and vault (legacy) 56, Agency, ladder and epics 42, Research and reviews 41, Dark ledger closeout 30, Sandboxes and autodeploy 25, Fidelity gates 24, Vault tabs 22, Friends build 17, Legit hero generator 16, Lab ops and tooling 15, Combat loadout 15, Backlog and merge tooling 9, Fork and upstream sync 9, Item generator fidelity 9. Then 25 Dark ledger mirror cards (TASK-1252..1276) were created by darkcards.py.

## Known rough edges (U: not reviewed card by card)

- The area rules are keyword guesses for the older era; a few cards land in a neighbour area (for example a `uib*` watch card titled after a bot behaviour). Move one by hand with `backlog task edit N -m m-K`; the backfill never moves it back.
- Fidelity gates (m-25) is the older fidelity work not already in Fidelity Gate A (m-2); the 39 m-2 cards stayed where they were.
- 17 ledger rows say `enabled` in git (on the sandboxes, not graduated), so the Dark ledger shows them In Progress. If some of them already run default-on in code, the ledger row is what needs the fix (`tools/darklaunch/ledger.py status default-on <knob>`), and the mirror card follows.
