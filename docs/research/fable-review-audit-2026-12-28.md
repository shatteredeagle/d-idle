# Fable review audit, 2026-12-28

> status: audit snapshot of 2026-12-28; the per-item assessments (because, citation, source) live in the workflow output, this page is the condensed index. Every verdict was read against origin/main at the time; the file and commit citations are in that output (tag V where cited, U otherwise).

Scope: 797 review items from six review sets, each assessed against origin/main and a skeptic pass. Columns for source, because and citation are not repeated here to keep the page readable; ids match the review item ids (set prefix, then item).

## Counts

| verdict | r1119 | r1121 | r1122 | r1128 | r1220 | rother | total |
|---|---|---|---|---|---|---|---|
| implemented | 17 | 40 | 34 | 64 | 17 | 63 | 235 |
| partial | 36 | 56 | 18 | 68 | 27 | 63 | 268 |
| still_needed | 21 | 18 | 7 | 50 | 27 | 57 | 180 |
| direction_obsolete | 5 | 1 | 3 | 6 | 0 | 12 | 27 |
| superseded | 4 | 2 | 4 | 8 | 3 | 16 | 37 |
| moot_by_evidence | 0 | 0 | 1 | 0 | 3 | 1 | 5 |
| owner_decision | 4 | 5 | 3 | 8 | 9 | 16 | 45 |
| **all** | 87 | 122 | 70 | 204 | 86 | 228 | 797 |

Recommendation counts: close_as_done 250, do 156, do_later 275, keep_open_owner 62, retire 54.

## still_needed (180)

Ordered by value, then effort.

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1128-05-1.1 | do | high | small | watcher reverts on tool fault |
| r1128-15-M1 | do | high | small | charsel delete leaves savebackups |
| r1220-PALCTL | do | high | small | no Paladin control arms on tip |
| r1220-C09 | keep_open_owner | high | medium | portal refusals 8.5-18.5/vh vs gate under 2; owner call |
| r1220-C14 | do | high | medium | detpair six-run proof |
| r1220-GT3 | do | high | medium |  |
| r1220-H1 | do | high | medium |  |
| r1220-SORCCTL | do_later | high | medium |  |
| rother-lab-benchcheck | do | high | medium | door bench vs fresh arms comparison |
| rother-lab-start | do | high | medium | launcher refusal for lottery class |
| rother-rs-flip | do | high | medium | flip evidence rules (see 06-fix6/7) |
| rother-ss-F5 | do | high | medium | swap helper ignores custom data folder |
| r1119-B5 | do_later | high | large | merc hire path inert on d2d (card 2231) |
| r1128-05-1.3b | do | high | large | exposure/exercise proof before CLOSE |
| rother-act-s7 | do_later | high | large |  |
| r1119-F2 | do_later | medium | small | riskmap and capabilities.md stale since early Nov |
| r1119-F3 | do | medium | small | per-skill built/unbuilt table for 210 skills never run |
| r1121-pg-c08 | do | medium | small | selfcheck life floor and purse literal check not done |
| r1121-tp-portalcast | do | medium | small | in-town check outside cast function |
| r1128-01-F10 | do | medium | small | vault log: no truncate on short write |
| r1128-05-1.2 | do | medium | small | watcher logging/alarms |
| r1128-07-state | do | medium | small | arbiterControl/Families ledger rows still 'enabled', dates lapsed (overturned by skeptic) |
| r1128-09-pull | do_later | medium | small |  |
| r1128-12-B4 | do | medium | small | ratchet only goes down; sentry traps test |
| r1128-14-L3 | do_later | medium | small | boss fight vs watchdog check |
| r1220-CTB | do | medium | small | crowdTripBreakMin decision due 2026-12-28 |
| r1220-E10-5 | do_later | medium | small |  |
| r1220-E5-PROF | do | medium | small | alloc profile of current arm |
| r1220-E6-5 | do | medium | small | pure-function goldens for plan/leveler/shop |
| r1220-H6 | do | medium | small |  |
| rother-arch-C3 | do | medium | small | second-distro Linux run and uninstall path missing (overturned by skeptic) |
| rother-bf-G9 | do | medium | small | per-boss maxResets |
| rother-dir-P3 | do | medium | small | close stale Proposed cards (225 Proposed) |
| rother-lab-0.5 | do | medium | small | attempt-cause question to hero/bot lanes |
| rother-lab-handoff | do | medium | small | coordinator handoff 1639 lines vs 40 |
| rother-lab-labpen | do | medium | small | lab lead pen amendment |
| rother-lab-labrounds | do_later | medium | small |  |
| rother-lab-reader | do_later | medium | small |  |
| rother-rs-scrub | do | medium | small | scrubber leaks |
| rother-sf-5 | do | medium | small | nightly waits for load; wall-clock ceiling lint |
| rother-ss-F13 | do | medium | small | SIGHUP not handled |
| r1119-A15 | do_later | medium | medium | poison replacement, DoT, magic resist |
| r1119-A6 | do_later | medium | medium | Whirlwind/War Cry fixes; rerun nexthit harness first |
| r1119-B6 | do_later | medium | medium | frozen/slowed reads, curse/aura reflexes |
| r1119-R16 | do | medium | medium | shapeshift/martial arts not marked unsupported; Amazon pace and fidelity gates (overturned by skeptic) |
| r1119-R1c | do_later | medium | medium | nightly quality number and board/capabilities feed from PG report |
| r1121-ce-q8hammer | do_later | medium | medium | live look H1 for Blessed Hammer unrecorded |
| r1121-ce-upkeepminions | do_later | medium | medium | necro.go/druid.go class loops not deleted |
| r1121-pg-c11 | do | medium | medium | merge.sh not wired to gatemark; GATE_MIN 20 s remains |
| r1121-pg-c15 | do | medium | medium | nightly failing; post-push T2 smoke not wired |
| r1121-qb-q6handin | do | medium | medium | quests.handinIdleMin etc not implemented (accepted ADR 0025 item) |
| r1121-tp-c11 | do_later | medium | medium | stage-0 deletion waits on town.plan flip |
| r1121-tp-chunksupply | do_later | medium | medium | chunk supply/gold fields absent |
| r1122-T7 | do | medium | medium | report-only scenario tier in merge queue (ops repo) |
| r1128-04-11 | do | medium | medium | err.Error() returned to page |
| r1128-04-P | do | medium | medium | runtime privacy leak test |
| r1128-05-1.3a | do_later | medium | medium | deaths as hard breach row |
| r1128-06-fix4 | do | medium | medium | after-push T2 canary not installed |
| r1128-06-fix6 | do | medium | medium | flip.py --evidence |
| r1128-06-fix7 | do | medium | medium | knob-off arm and exercise counter |
| r1128-09-evcmd | do_later | medium | medium |  |
| r1128-12-C2 | do | medium | medium | flip run check fails open |
| r1128-12-D2 | do | medium | medium | ledger vs results by key; failed ingest |
| r1128-12-D3 | do_later | medium | medium | stability setup hash |
| r1128-14-L4 | do | medium | medium | MeleeTank class literal |
| r1220-GT1 | do | medium | medium |  |
| r1220-GT2 | do_later | medium | medium |  |
| r1220-GT4 | do | medium | medium |  |
| r1220-H3 | do | medium | medium |  |
| r1220-PT1 | do_later | medium | medium |  |
| r1220-PT7 | do | medium | medium | per-class tunable sheet card not filed |
| r1220-PT8 | do_later | medium | medium |  |
| rother-act-s3 | do_later | medium | medium |  |
| rother-bf-G8 | do | medium | medium | revive merc before pull |
| rother-bf-N2 | do_later | medium | medium |  |
| rother-fg-E | do_later | medium | medium |  |
| rother-rf-keep | do | medium | medium | roadmap-fable.md not updated since 11-28 |
| rother-ss-F11 | do | medium | medium | update download total timeout |
| rother-ss-F12 | do | medium | medium | stage lock and READY file list |
| rother-ss-save | do_later | medium | medium |  |
| r1119-A11 | do_later | medium | large | summon specials no oracle |
| r1119-A7 | do_later | medium | large | Assassin skills 0 of 30 oracle-run |
| r1119-A8 | do_later | medium | large | Druid effects no verdict |
| r1119-B4 | do_later | medium | large | immunity input to zone choice |
| r1119-R5b | do | medium | large | stepExec default 0, 15 of 80 steps on exec rows |
| r1121-ce-simulator | do_later | medium | large | table-driven effect simulator not built |
| r1121-qb-c09 | do_later | medium | large | board intent source for arbiter |
| r1122-C11 | do_later | medium | large | overlay surfaces |
| r1122-S2 | do_later | medium | large | safety/supply rule table |
| r1128-05-1.4a | do_later | medium | large |  |
| r1128-06-fix9 | do_later | medium | large | evidence: log marker |
| r1128-09-su10 | do_later | medium | large |  |
| r1220-DIR2 | do_later | medium | large |  |
| r1220-E6-2 | do_later | medium | large |  |
| rother-act-F6 | keep_open_owner | medium | large |  |
| rother-lab-canary | do_later | medium | large |  |
| rother-lab-labhosts | do_later | medium | large |  |
| rother-lab-sigrows | do_later | medium | large |  |
| rother-rs-arbiter | do_later | medium | large |  |
| rother-sr-F5 | do_later | medium | large |  |
| rother-ss-F9 | do | medium | large | token in backups, no rotate |
| rother-ss-win | do_later | medium | large |  |
| r1119-A14 | do_later | low | small | /players no-op on d2d |
| r1119-A16 | do_later | low | small | four d2d shims still in code |
| r1119-B12 | do_later | low | small | charm advisor text |
| r1119-R1d | do | low | small | release-check not called by any release tool; L2 gate on sandbox uncited (overturned by skeptic) |
| r1119-R3e | do | low | small | resist order right, but whether dump stat includes penalty (TASK-216) unverified (overturned by skeptic) |
| r1121-ce-notecorr | do | low | small | three merged notes still wrong |
| r1121-ce-q9park | do | low | small | Whirlwind built despite A6 park; tail (arrow qty, prebuff) has no card (overturned by skeptic) |
| r1121-pg-hosts | do | low | small | nightly.json and proving-ground.md still carry pre-ADR-0037 window and one-slot rule (overturned by skeptic) |
| r1121-sme-07 | do | low | small | field healing clvl band |
| r1121-sme-09 | do | low | small | recovery_farm healing min 3 |
| r1121-sme-10 | do_later | low | small |  |
| r1122-M5 | do | low | small | watch.map.fog-travel scenario and live look never built (overturned by skeptic) |
| r1128-02-9 | do | low | small | reward hold per quest id |
| r1128-03-7 | do_later | low | small |  |
| r1128-04-10 | do | low | small | option injection |
| r1128-04-12 | do | low | small | mergeq env file 0664 |
| r1128-04-6 | do_later | low | small |  |
| r1128-04-9 | do_later | low | small |  |
| r1128-07-A7 | do | low | small | wantAura with named reason and dwell, two-build test (overturned by skeptic) |
| r1128-07-A9 | do_later | low | small |  |
| r1128-08-B4 | do | low | small | advisor unknown class |
| r1128-08-C13 | do_later | low | small |  |
| r1128-08-C14 | do_later | low | small |  |
| r1128-10-B4 | do | low | small | difficulty go taken before hop verified |
| r1128-13-L2 | do | low | small | no live consumer of Decision.Hold after zoneretire (overturned by skeptic) |
| r1128-14-L1 | do | low | small |  |
| r1128-14-L2 | do_later | low | small |  |
| r1128-15-M2 | do_later | low | small |  |
| r1220-E10-8 | do_later | low | small |  |
| r1220-M2 | do_later | low | small |  |
| r1220-PT9 | do | low | small | owner decision lives only in mirror-card lane_note, not decisions.md (overturned by skeptic) |
| rother-act-corpse | do | low | small | corpse retrieval only Andariel row; other acts' bosses written off (overturned by skeptic) |
| rother-arch-C5 | do | low | small | Windows control channel only tagged U (overturned by skeptic) |
| rother-arch-C6 | do | low | small | licence/Bink-only check of Windows DLL set (overturned by skeptic) |
| rother-arch-parity | do_later | low | small |  |
| rother-bf-N3 | do | low | small |  |
| rother-bf-N4 | do_later | low | small |  |
| rother-dir-H2 | do | low | small | earned unattended return-screen read not covered (overturned by skeptic) |
| rother-dir-P5 | do_later | low | small |  |
| rother-lab-0.4 | do | low | small | bare andyrecert.sh still uncapped; capenforce in Verify (overturned by skeptic) |
| rother-pa-7 | do_later | low | small |  |
| rother-rf-op | keep_open_owner | low | small |  |
| rother-rs-dev | do | low | small |  |
| rother-rs-misc | do_later | low | small |  |
| rother-sf-knobs | do | low | small | false D2BOT_RUN sentence in knob text |
| rother-ss-F15 | do | low | small |  |
| rother-ss-misc | do_later | low | small |  |
| r1119-B16 | do_later | low | medium | Cow Level |
| r1119-N1 | do_later | low | medium | NIP importer |
| r1121-ce-survivalrot | do_later | low | medium | survival model reads profile bands not Rotation |
| r1122-C14 | do_later | low | medium | shared empty/loading/error states |
| r1122-C9 | do_later | low | medium | d-btn unification |
| r1122-S1 | do_later | low | medium | statechart for trip/recovery |
| r1128-02-smaller | do_later | low | medium | questspec rule 15, dead SM events |
| r1128-05-1.4b | do_later | low | medium |  |
| r1128-08-A4 | do_later | low | medium |  |
| r1128-08-B5 | do | low | medium | Caster()/ManaNeed() unknown class |
| r1128-08-C10 | do_later | low | medium |  |
| r1128-10-N8 | do_later | low | medium |  |
| r1128-12-low | do | low | medium | low findings 6.1-6.11 |
| r1128-15-M3 | do_later | low | medium |  |
| rother-act-F1 | do | low | medium | proxy player (lab proxy) not built (overturned by skeptic) |
| rother-act-F7 | do_later | low | medium |  |
| rother-arch-C2 | do | low | medium | container entrypoint.sh mode logic not moved to Go (overturned by skeptic) |
| rother-arch-measure | do | low | medium | 4-hour away run (TASK-246/248) never done (overturned by skeptic) |
| rother-bf-N6 | do_later | low | medium |  |
| rother-bf-T7 | do | low | medium | chicken/portal-source and failed-run assertions have no counterpart (overturned by skeptic) |
| rother-dir-X | do | low | medium | post-death 'what would you have done' held, not retired (TASK-2345) (overturned by skeptic) |
| rother-pa-8 | do_later | low | medium |  |
| r1119-R7b | do_later | low | large | planner ignores MeasuredDPS; data work low value now |
| r1128-05-2.2 | do | low | large | graduation evidence record has no superseding change (overturned by skeptic) |
| r1220-PT2 | keep_open_owner | low | large |  |
| r1220-PT3 | do_later | low | large |  |
| r1220-PT4 | do_later | low | large |  |
| r1220-PT5 | do_later | low | large |  |
| r1128-07-arch | do | - | - | arbiter-as-decider target: no decision or card retires it (overturned by skeptic) |
| r1128-10-owner | do | - | - | VaultDirectEquip stays 1; N6 second half, N8, live check open (overturned by skeptic) |
| rother-dir-D2 | do | - | - | fade removal still open (TASK-2350, 2345) (overturned by skeptic) |

## partial (268)

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1119-A4 | do_later | high | small |  |
| rother-lab-snapkeep | keep_open_owner | high | small |  |
| rother-ss-F17 | do | high | small | socket dir checks written but never called |
| r1119-R1 | do | high | medium | Proving Ground gate: merge-gate scenario hook missing, L3 matrix not a tier |
| r1122-P5 | do_later | high | medium |  |
| r1220-C03 | do | high | medium |  |
| r1220-C05 | do | high | medium |  |
| rother-lab-segrows | do | high | medium |  |
| rother-ss-F8 | do | high | medium |  |
| r1119-R8 | do_later | high | large |  |
| r1119-I2 | do | medium | small |  |
| r1119-Q7 | do | medium | small |  |
| r1121-ce-aimpoint | do_later | medium | small |  |
| r1121-ce-q5visible | do_later | medium | small |  |
| r1121-ce-scenarios | do_later | medium | small |  |
| r1121-ce-upkeepstate | do_later | medium | small |  |
| r1121-pg-c04 | do_later | medium | small |  |
| r1121-pg-c12 | do | medium | small | drop -count=1 decision still open |
| r1121-pg-cat-matrix | do_later | medium | small |  |
| r1121-qb-c06 | do_later | medium | small |  |
| r1121-qb-c07 | do | medium | small | 'Then:' queue line and cascade toasts missing |
| r1121-qb-invariants | do | medium | small | Check only called from tests |
| r1121-tp-c01 | do_later | medium | small |  |
| r1121-tp-stageknob | do_later | medium | small |  |
| r1122-MDET | do_later | medium | small |  |
| r1128-01-F2 | do | medium | small |  |
| r1128-03-5 | keep_open_owner | medium | small |  |
| r1128-04-2 | do_later | medium | small |  |
| r1128-04-3 | do | medium | small |  |
| r1128-04-4 | do_later | medium | small |  |
| r1128-04-5 | do_later | medium | small |  |
| r1128-05-1.6 | do | medium | small |  |
| r1128-05-2.4 | do | medium | small |  |
| r1128-09-su4 | do | medium | small |  |
| r1128-10-N3 | do | medium | small |  |
| r1128-10-N4 | do | medium | small |  |
| r1128-12-D1 | do | medium | small |  |
| r1128-12-E3 | do | medium | small | flip suites in no gate |
| r1220-A2 | do_later | medium | small |  |
| r1220-ACT1 | keep_open_owner | medium | small |  |
| r1220-C01 | do | medium | small |  |
| r1220-C07 | do_later | medium | small |  |
| r1220-C08 | do_later | medium | small |  |
| r1220-E10-6 | do_later | medium | small |  |
| r1220-F2 | do | medium | small |  |
| r1220-H2 | keep_open_owner | medium | small |  |
| r1220-LINES-ONE | do_later | medium | small |  |
| r1220-M1 | do | medium | small |  |
| r1220-M3 | do | medium | small |  |
| r1220-PT0 | do | medium | small |  |
| r1220-X4 | do | medium | small |  |
| rother-act-F3 | do | medium | small |  |
| rother-arch-C7 | do_later | medium | small |  |
| rother-bf-G4 | do | medium | small |  |
| rother-bf-G6 | do | medium | small |  |
| rother-bf-N8 | do | medium | small |  |
| rother-dir-B5 | do_later | medium | small |  |
| rother-lab-0.1 | do | medium | small |  |
| rother-lab-0.8 | do_later | medium | small |  |
| rother-lab-gatehost | keep_open_owner | medium | small |  |
| rother-lab-labscope | keep_open_owner | medium | small |  |
| rother-lab-stopdo | do | medium | small |  |
| rother-pr18-Q32 | do | medium | small |  |
| rother-sf-4 | do_later | medium | small |  |
| rother-sr-F4 | do | medium | small | public PR body correction still to post (go exists) |
| rother-ss-F19 | do | medium | small |  |
| rother-ss-F4 | do | medium | small |  |
| r1119-A10 | do_later | medium | medium |  |
| r1119-A2 | do_later | medium | medium |  |
| r1119-A3 | do_later | medium | medium |  |
| r1119-B9 | do_later | medium | medium |  |
| r1119-I1 | do | medium | medium |  |
| r1119-I4 | do | medium | medium |  |
| r1119-R12 | do_later | medium | medium |  |
| r1119-R14 | do | medium | medium |  |
| r1119-R1b | do_later | medium | medium | whole-bot determinism: 0 of 36 same-seed pairs identical |
| r1119-T1 | do_later | medium | medium |  |
| r1121-ce-arbiter | do_later | medium | medium |  |
| r1121-ce-assertkinds | do_later | medium | medium |  |
| r1121-ce-castverbs | do_later | medium | medium |  |
| r1121-ce-dlvrotation | do_later | medium | medium |  |
| r1121-ce-mark | do_later | medium | medium |  |
| r1121-ce-movetele | do_later | medium | medium |  |
| r1121-ce-stancepack | do_later | medium | medium |  |
| r1121-pg-c06 | do_later | medium | medium |  |
| r1121-pg-c07 | do_later | medium | medium |  |
| r1121-pg-c16 | do_later | medium | medium |  |
| r1121-pg-cat-5run | do_later | medium | medium |  |
| r1121-pg-cat-recovery | do_later | medium | medium |  |
| r1121-qb-c10 | do | medium | medium | remove legacy arm and dual-write |
| r1121-sme-03 | keep_open_owner | medium | medium |  |
| r1121-tp-buildsupply | do_later | medium | medium |  |
| r1121-tp-c10 | do_later | medium | medium |  |
| r1121-tp-invariants | do_later | medium | medium |  |
| r1121-tp-wealth | do_later | medium | medium |  |
| r1122-E11-3 | do | medium | medium |  |
| r1122-P12 | keep_open_owner | medium | medium |  |
| r1122-P2 | do_later | medium | medium |  |
| r1122-P4 | do_later | medium | medium |  |
| r1122-P8 | do | medium | medium |  |
| r1122-T6 | do_later | medium | medium |  |
| r1128-01-F1 | keep_open_owner | medium | medium |  |
| r1128-01-F3 | do | medium | medium |  |
| r1128-04-1b | do | medium | medium |  |
| r1128-05-2.3 | do | medium | medium |  |
| r1128-06-fix10 | keep_open_owner | medium | medium |  |
| r1128-06-fix3 | do_later | medium | medium |  |
| r1128-08-check | do_later | medium | medium |  |
| r1128-09-intake | do_later | medium | medium |  |
| r1128-09-net | do_later | medium | medium |  |
| r1128-09-su8 | do_later | medium | medium |  |
| r1128-09-verify | do_later | medium | medium |  |
| r1128-10-gaps | do | medium | medium |  |
| r1128-12-A3 | do_later | medium | medium |  |
| r1128-12-A4 | do_later | medium | medium |  |
| r1128-12-fix4rest | do | medium | medium |  |
| r1128-13-L3 | do_later | medium | medium |  |
| r1128-14-H3 | do_later | medium | medium |  |
| r1220-C11 | do | medium | medium |  |
| r1220-E10-7 | do_later | medium | medium |  |
| r1220-E6-1 | do_later | medium | medium |  |
| r1220-E6-6 | do_later | medium | medium |  |
| r1220-F6 | do_later | medium | medium |  |
| r1220-P3 | do_later | medium | medium |  |
| rother-act-F9 | do | medium | medium |  |
| rother-act-arrive | do_later | medium | medium |  |
| rother-act-s5 | do_later | medium | medium |  |
| rother-lab-0.3 | keep_open_owner | medium | medium |  |
| rother-lab-milestone-read | do | medium | medium |  |
| rother-lab-units | do_later | medium | medium |  |
| rother-pr1-E2 | do_later | medium | medium |  |
| rother-pr1-sme1 | do_later | medium | medium |  |
| rother-rs-ci | do_later | medium | medium |  |
| rother-rs-vault | do | medium | medium |  |
| r1119-B14 | do_later | medium | large |  |
| r1119-D1 | do_later | medium | large |  |
| r1119-I5 | do_later | medium | large |  |
| r1119-I6 | do_later | medium | large |  |
| r1119-I7 | do_later | medium | large |  |
| r1119-R10 | do_later | medium | large |  |
| r1119-R9 | do_later | medium | large |  |
| r1121-ce-literalcheck | do_later | medium | large |  |
| r1122-P6 | do_later | medium | large |  |
| r1122-P9 | do_later | medium | large |  |
| r1128-08-C11 | do | medium | large | 42 B10 allowlist entries |
| r1128-09-5c | do_later | medium | large |  |
| rother-bf-G10 | do_later | medium | large |  |
| rother-pr18-Q12 | do | medium | large |  |
| r1119-A9 | do | low | small |  |
| r1119-B8 | do_later | low | small |  |
| r1119-I3 | do_later | low | small |  |
| r1119-R2b | do_later | low | small | Token of Absolution recipe unchecked; stale ledger note on skill cap |
| r1119-R7c | do_later | low | small |  |
| r1119-R7d | do_later | low | small |  |
| r1121-ce-aimcorpse | do_later | low | small |  |
| r1121-ce-dlvreads | do_later | low | small |  |
| r1121-ce-movemelee | do_later | low | small |  |
| r1121-ce-press | do_later | low | small |  |
| r1121-ce-q4adr22 | do_later | low | small |  |
| r1121-ce-q7share | do_later | low | small |  |
| r1121-pg-c10 | do_later | low | small |  |
| r1121-pg-c14 | do_later | low | small |  |
| r1121-pg-decisiontext | do_later | low | small |  |
| r1121-qb-c01 | do_later | low | small |  |
| r1121-qb-c03 | close_as_done | low | small |  |
| r1121-qb-minor | do_later | low | small |  |
| r1121-qb-prereqfollow | do_later | low | small |  |
| r1121-qb-undefined | do_later | low | small |  |
| r1121-sme-01 | close_as_done | low | small |  |
| r1121-sme-05 | do_later | low | small |  |
| r1121-tp-c02 | do_later | low | small |  |
| r1121-tp-c06 | do_later | low | small |  |
| r1121-tp-feasibility | do_later | low | small |  |
| r1122-B2c | do_later | low | small |  |
| r1122-E11 | do | low | small |  |
| r1122-E11-1 | do | low | small |  |
| r1122-E11-2 | do_later | low | small |  |
| r1122-E2 | do_later | low | small |  |
| r1128-01-F11 | do_later | low | small |  |
| r1128-01-F7 | do_later | low | small |  |
| r1128-01-F8 | do_later | low | small |  |
| r1128-02-8 | do_later | low | small |  |
| r1128-04-8 | do_later | low | small |  |
| r1128-05-3.4 | do_later | low | small |  |
| r1128-05-C | do_later | low | small |  |
| r1128-06-gatescope | do_later | low | small |  |
| r1128-06-left | do_later | low | small |  |
| r1128-07-A8 | do_later | low | small |  |
| r1128-07-adm2 | do | low | small |  |
| r1128-08-B3 | do_later | low | small |  |
| r1128-08-C3 | do_later | low | small |  |
| r1128-08-C6 | do_later | low | small |  |
| r1128-09-open | do_later | low | small |  |
| r1128-10-B2 | do_later | low | small |  |
| r1128-10-B3 | do | low | small |  |
| r1128-10-N6 | do_later | low | small |  |
| r1128-11-N4 | do_later | low | small |  |
| r1128-11-N8 | do_later | low | small |  |
| r1128-11-R35 | keep_open_owner | low | small |  |
| r1128-12-B3 | do_later | low | small |  |
| r1128-12-C1 | do_later | low | small |  |
| r1128-12-C3 | do_later | low | small |  |
| r1128-12-order | do_later | low | small |  |
| r1128-13-L9 | do_later | low | small |  |
| r1128-14-H2 | do_later | low | small |  |
| r1128-14-M4 | do_later | low | small |  |
| r1128-14-M6 | keep_open_owner | low | small |  |
| r1128-15-L | do_later | low | small |  |
| r1220-C10 | do_later | low | small |  |
| r1220-C15 | do | low | small |  |
| r1220-C16 | do_later | low | small |  |
| r1220-F3 | do_later | low | small |  |
| r1220-H4 | do_later | low | small |  |
| r1220-H7 | do_later | low | small |  |
| rother-act-ledger | do_later | low | small |  |
| rother-act-read | do_later | low | small |  |
| rother-arch-C9 | keep_open_owner | low | small |  |
| rother-arch-H2 | do_later | low | small |  |
| rother-bf-G7 | do_later | low | small |  |
| rother-bf-N1 | do | low | small |  |
| rother-dir-B6 | do_later | low | small |  |
| rother-dir-P1 | do_later | low | small |  |
| rother-dir-P2 | do_later | low | small |  |
| rother-fg-new | do_later | low | small |  |
| rother-lab-expmanifest | do_later | low | small |  |
| rother-pa-6 | do_later | low | small |  |
| rother-pr1-E3 | do_later | low | small |  |
| rother-pr1-close | close_as_done | low | small |  |
| rother-pr1-dw | do_later | low | small |  |
| rother-pr1-sme2 | close_as_done | low | small |  |
| rother-pr18-Q13 | do_later | low | small |  |
| rother-pr18-Q15 | do_later | low | small |  |
| rother-pr18-Q17 | do | low | small |  |
| rother-sr-F6 | do | low | small |  |
| rother-ss-F1 | do_later | low | small |  |
| rother-ss-F14 | do_later | low | small |  |
| rother-ss-F18 | do_later | low | small |  |
| rother-ss-F20 | do_later | low | small |  |
| rother-ss-F7 | do_later | low | small |  |
| r1119-A5 | do_later | low | medium |  |
| r1119-F1 | do_later | low | medium |  |
| r1119-F4 | do_later | low | medium |  |
| r1119-R7e | do_later | low | medium |  |
| r1119-R7f | do_later | low | medium |  |
| r1119-R7g | do_later | low | medium |  |
| r1121-ce-dlvdata | do_later | low | medium |  |
| r1121-sme-04 | do_later | low | medium |  |
| r1121-sme-08 | do_later | low | medium |  |
| r1121-sme-gaps | do_later | low | medium |  |
| r1121-tp-belowfloor | do_later | low | medium |  |
| r1121-tp-knobs | do_later | low | medium |  |
| r1122-CV | do_later | low | medium |  |
| r1122-P10 | do_later | low | medium |  |
| r1128-05-F | do_later | low | medium |  |
| r1128-08-A2 | do_later | low | medium |  |
| r1128-08-C1 | do_later | low | medium |  |
| r1128-08-C9 | do_later | low | medium |  |
| rother-bf-G5 | do_later | low | medium |  |
| rother-bf-T | do_later | low | medium |  |
| rother-dir-D5 | do_later | low | medium |  |
| rother-pr1-ds | do_later | low | medium |  |
| rother-pr1-sme3 | do_later | low | medium |  |
| rother-rs-quest | do_later | low | medium |  |
| r1119-C1 | do_later | low | large |  |
| r1119-R15 | do_later | low | large |  |
| r1122-E13 | do_later | low | large |  |
| r1128-05-E | do_later | low | large |  |
| r1128-08-B7 | do_later | low | large |  |

## owner_decision (45)

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| rother-lab-F1 | keep_open_owner | high | small |  |
| rother-lab-cfgpin | keep_open_owner | high | medium |  |
| r1119-A12 | keep_open_owner | high | large | Acts 2-5 stuck-state hunting vs freeze |
| r1122-MQ2 | do | medium | small | Q2 scope never written into decisions.md |
| r1128-10-B1 | keep_open_owner | medium | small |  |
| r1128-14-M3 | keep_open_owner | medium | small |  |
| r1220-F1 | keep_open_owner | medium | small |  |
| r1220-H5 | keep_open_owner | medium | small |  |
| r1220-R2-PERF | keep_open_owner | medium | small |  |
| rother-act-D | keep_open_owner | medium | small |  |
| rother-bf-N7 | keep_open_owner | medium | small |  |
| rother-lab-0.7 | keep_open_owner | medium | small |  |
| rother-pr1-Q | keep_open_owner | medium | small |  |
| r1119-U2 | keep_open_owner | medium | medium | scenario tier in merge queue is owner call |
| r1121-ce-cleanup | keep_open_owner | medium | medium |  |
| r1121-pg-stages | keep_open_owner | medium | medium | owner decision after 7 clean days on T2 blocking |
| r1128-01-Q | keep_open_owner | medium | medium |  |
| r1128-06-fix8 | keep_open_owner | medium | medium |  |
| rother-act-F2 | keep_open_owner | medium | medium |  |
| rother-pr1-ret | keep_open_owner | medium | medium |  |
| r1119-R4b | keep_open_owner | medium | large | arbiter control default 0; owner decision on repeat A/B or retire |
| r1121-ce-differentials | keep_open_owner | medium | large |  |
| rother-dir-legal | keep_open_owner | medium | large |  |
| rother-rs-owner | keep_open_owner | medium | unknown |  |
| r1119-N2 | keep_open_owner | low | small | guardrail list; 'no auto-equip' line outdated |
| r1122-E12 | keep_open_owner | low | small |  |
| r1128-04-order | keep_open_owner | low | small |  |
| r1128-14-M2 | keep_open_owner | low | small |  |
| r1220-CAP | keep_open_owner | low | small |  |
| r1220-E10-2 | keep_open_owner | low | small |  |
| r1220-E5-HOT | do_later | low | small |  |
| r1220-X3 | keep_open_owner | low | small |  |
| rother-bf-N5 | keep_open_owner | low | small |  |
| rother-pr18-Q26 | keep_open_owner | low | small |  |
| rother-pr18-Q37 | keep_open_owner | low | small |  |
| rother-sb-3 | keep_open_owner | low | small |  |
| rother-ss-F10 | keep_open_owner | low | small |  |
| r1121-ce-whirl | keep_open_owner | low | medium |  |
| r1121-tp-model | keep_open_owner | low | medium |  |
| r1128-07-step4 | keep_open_owner | low | medium |  |
| r1128-11-N7 | keep_open_owner | low | medium |  |
| rother-sr-outline | keep_open_owner | low | medium |  |
| r1122-E11-5 | keep_open_owner | low | large |  |
| r1220-A4 | keep_open_owner | low | unknown |  |
| r1220-PT6 | keep_open_owner | unknown | large |  |

## implemented (235)

Nearly all are close_as_done; the live-verification debt stays on their cards.

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1121-qb-adr | close_as_done | high | small |  |
| r1121-qb-c02 | close_as_done | high | small |  |
| r1121-qb-c04 | close_as_done | high | small |  |
| r1121-qb-c05 | close_as_done | high | small |  |
| r1121-qb-c08 | close_as_done | high | small |  |
| r1121-qb-deps | close_as_done | high | small |  |
| r1122-B3 | close_as_done | high | small |  |
| r1122-F4 | close_as_done | high | small |  |
| r1128-03-1 | close_as_done | high | small |  |
| r1128-03-2 | close_as_done | high | small |  |
| r1128-03-3 | close_as_done | high | small |  |
| r1128-04-1 | close_as_done | high | small |  |
| r1128-06-fix1 | close_as_done | high | small |  |
| r1128-06-fix2 | close_as_done | high | small |  |
| r1128-14-H1 | close_as_done | high | small |  |
| r1128-15-H1 | close_as_done | high | small |  |
| rother-arch-C | close_as_done | high | small |  |
| rother-dir-B3 | close_as_done | high | small |  |
| rother-lab-labpool | close_as_done | high | small |  |
| rother-sf-1 | close_as_done | high | small |  |
| rother-ss-F2 | close_as_done | high | small |  |
| rother-ss-F3 | close_as_done | high | small |  |
| r1121-tp-c05 | close_as_done | medium | small |  |
| r1122-A4 | close_as_done | medium | small |  |
| r1122-B2t | close_as_done | medium | small |  |
| r1122-E7 | close_as_done | medium | small |  |
| r1122-E8 | close_as_done | medium | small |  |
| r1128-09-su2 | close_as_done | medium | small |  |
| r1128-09-su3 | close_as_done | medium | small |  |
| r1128-10-N5 | close_as_done | medium | small |  |
| r1128-13-L1 | close_as_done | medium | small |  |
| r1128-13-L5 | close_as_done | medium | small |  |
| r1128-14-M5 | close_as_done | medium | small |  |
| r1220-C12 | close_as_done | medium | small |  |
| r1220-C13 | close_as_done | medium | small |  |
| r1220-C2-RANK | close_as_done | medium | small |  |
| r1220-F7 | do | medium | small |  |
| r1220-R2-PPROF | close_as_done | medium | small |  |
| rother-lab-attempts | close_as_done | medium | small |  |
| rother-lab-stallstop | close_as_done | medium | small |  |
| r1128-06-fix5 | close_as_done | medium | medium |  |
| r1119-A1 | close_as_done | low | small |  |
| r1119-B10 | close_as_done | low | small |  |
| r1119-G1 | close_as_done | low | small |  |
| r1119-K1 | close_as_done | low | small |  |
| r1119-Q12 | close_as_done | low | small |  |
| r1119-Q13 | close_as_done | low | small |  |
| r1119-Q2 | close_as_done | low | small |  |
| r1119-Q4 | close_as_done | low | small |  |
| r1119-Q5b | close_as_done | low | small |  |
| r1119-Q8 | close_as_done | low | small |  |
| r1119-R11 | close_as_done | low | small |  |
| r1119-R2 | close_as_done | low | small |  |
| r1119-R3 | close_as_done | low | small |  |
| r1119-R3b | close_as_done | low | small |  |
| r1119-R3d | close_as_done | low | small |  |
| r1119-R4c | close_as_done | low | small |  |
| r1119-R5 | close_as_done | low | small |  |
| r1121-ce-q10pixel | close_as_done | low | small |  |
| r1121-ce-q11golden | close_as_done | low | small |  |
| r1121-ce-q2tiers | close_as_done | low | small |  |
| r1121-ce-q3fused | close_as_done | low | small |  |
| r1121-ce-stancearmy | close_as_done | low | small |  |
| r1121-pg-c01 | close_as_done | low | small |  |
| r1121-pg-c02 | close_as_done | low | small |  |
| r1121-pg-c03 | close_as_done | low | small |  |
| r1121-pg-c05 | close_as_done | low | small |  |
| r1121-pg-c09 | close_as_done | low | small |  |
| r1121-pg-c13 | close_as_done | low | small |  |
| r1121-pg-cat-actrule | close_as_done | low | small |  |
| r1121-pg-cat-combat | close_as_done | low | small |  |
| r1121-pg-cat-generated | close_as_done | low | small |  |
| r1121-pg-setuptags | close_as_done | low | small |  |
| r1121-pg-tiers | close_as_done | low | small |  |
| r1121-qb-latch | close_as_done | low | small |  |
| r1121-qb-q11cards | close_as_done | low | small |  |
| r1121-qb-q8priority | close_as_done | low | small |  |
| r1121-qb-q9q10 | close_as_done | low | small |  |
| r1121-qb-reasons | close_as_done | low | small |  |
| r1121-sme-02 | close_as_done | low | small |  |
| r1121-sme-06 | close_as_done | low | small |  |
| r1121-tp-adr | close_as_done | low | small |  |
| r1121-tp-beltpack | close_as_done | low | small |  |
| r1121-tp-c03 | close_as_done | low | small |  |
| r1121-tp-c04 | close_as_done | low | small |  |
| r1121-tp-c07 | close_as_done | low | small |  |
| r1121-tp-c08 | close_as_done | low | small |  |
| r1121-tp-c09 | close_as_done | low | small |  |
| r1121-tp-contract | close_as_done | low | small |  |
| r1121-tp-smeowner | close_as_done | low | small |  |
| r1121-tp-vault | close_as_done | low | small |  |
| r1122-C17 | close_as_done | low | small |  |
| r1122-C3 | close_as_done | low | small |  |
| r1122-D1 | close_as_done | low | small |  |
| r1122-D1inv | close_as_done | low | small |  |
| r1122-D5 | close_as_done | low | small |  |
| r1122-D7 | close_as_done | low | small |  |
| r1122-E10 | close_as_done | low | small |  |
| r1122-E11-4 | close_as_done | low | small |  |
| r1122-E11-6 | close_as_done | low | small |  |
| r1122-E3 | close_as_done | low | small |  |
| r1122-E5 | close_as_done | low | small |  |
| r1122-E6 | close_as_done | low | small |  |
| r1122-E9 | close_as_done | low | small |  |
| r1122-M1 | close_as_done | low | small |  |
| r1122-M2 | close_as_done | low | small |  |
| r1122-M3 | close_as_done | low | small |  |
| r1122-M4 | close_as_done | low | small |  |
| r1122-MQ5 | close_as_done | low | small |  |
| r1122-MQ6 | close_as_done | low | small |  |
| r1122-MQ7 | close_as_done | low | small |  |
| r1122-NOT | close_as_done | low | small |  |
| r1122-P1 | close_as_done | low | small |  |
| r1122-P11 | close_as_done | low | small |  |
| r1122-P3 | close_as_done | low | small |  |
| r1122-P7 | close_as_done | low | small |  |
| r1122-T3 | close_as_done | low | small |  |
| r1122-T4 | close_as_done | low | small |  |
| r1128-01-F12 | close_as_done | low | small |  |
| r1128-01-F4 | close_as_done | low | small |  |
| r1128-01-F5 | close_as_done | low | small |  |
| r1128-01-F6 | close_as_done | low | small |  |
| r1128-02-1 | close_as_done | low | small |  |
| r1128-02-10 | close_as_done | low | small |  |
| r1128-02-2 | close_as_done | low | small |  |
| r1128-02-3 | close_as_done | low | small |  |
| r1128-02-4 | close_as_done | low | small |  |
| r1128-02-6 | close_as_done | low | small |  |
| r1128-02-7 | close_as_done | low | small |  |
| r1128-02-flipgate | close_as_done | low | small |  |
| r1128-03-6 | close_as_done | low | small |  |
| r1128-04-7 | close_as_done | low | small |  |
| r1128-05-A | close_as_done | low | small |  |
| r1128-05-B | close_as_done | low | small |  |
| r1128-07-adm1 | close_as_done | low | small |  |
| r1128-08-A1 | close_as_done | low | small |  |
| r1128-08-A3 | close_as_done | low | small |  |
| r1128-08-B1 | close_as_done | low | small |  |
| r1128-08-B2 | close_as_done | low | small |  |
| r1128-08-B6 | close_as_done | low | small |  |
| r1128-08-C12 | close_as_done | low | small |  |
| r1128-08-C2 | close_as_done | low | small |  |
| r1128-08-C4 | close_as_done | low | small |  |
| r1128-08-C5 | close_as_done | low | small |  |
| r1128-08-C8 | close_as_done | low | small |  |
| r1128-09-bomb | close_as_done | low | small |  |
| r1128-09-farmreset | close_as_done | low | small |  |
| r1128-09-su1 | close_as_done | low | small |  |
| r1128-09-su5 | close_as_done | low | small |  |
| r1128-09-su6 | close_as_done | low | small |  |
| r1128-09-su7 | close_as_done | low | small |  |
| r1128-10-N1 | close_as_done | low | small |  |
| r1128-10-N2 | close_as_done | low | small |  |
| r1128-11-N1 | close_as_done | low | small |  |
| r1128-11-N2 | close_as_done | low | small |  |
| r1128-11-N3 | close_as_done | low | small |  |
| r1128-11-N5 | close_as_done | low | small |  |
| r1128-11-N6 | close_as_done | low | small |  |
| r1128-12-A1 | close_as_done | low | small |  |
| r1128-12-B1 | close_as_done | low | small |  |
| r1128-12-B2 | close_as_done | low | small |  |
| r1128-12-C4 | close_as_done | low | small |  |
| r1128-12-E1 | close_as_done | low | small |  |
| r1128-12-E2 | close_as_done | low | small |  |
| r1128-13-L4 | close_as_done | low | small |  |
| r1128-13-L6 | close_as_done | low | small |  |
| r1128-14-M1 | close_as_done | low | small |  |
| r1220-A1 | close_as_done | low | small |  |
| r1220-A3 | close_as_done | low | small |  |
| r1220-A5 | close_as_done | low | small |  |
| r1220-C04 | close_as_done | low | small |  |
| r1220-C06 | close_as_done | low | small |  |
| r1220-F4 | close_as_done | low | small |  |
| r1220-F5 | close_as_done | low | small |  |
| r1220-LANE1 | close_as_done | low | small |  |
| r1220-LANE2 | close_as_done | low | small |  |
| r1220-REJ | close_as_done | low | small |  |
| rother-act-F10 | close_as_done | low | small |  |
| rother-act-F5 | close_as_done | low | small |  |
| rother-arch-C1 | close_as_done | low | small |  |
| rother-arch-legal | close_as_done | low | small |  |
| rother-bf-G1 | close_as_done | low | small |  |
| rother-bf-G2 | close_as_done | low | small |  |
| rother-dir-B1 | close_as_done | low | small |  |
| rother-dir-D1 | close_as_done | low | small |  |
| rother-dir-D4 | close_as_done | low | small |  |
| rother-dir-P4 | close_as_done | low | small |  |
| rother-fg-census3 | close_as_done | low | small |  |
| rother-fg-owner | close_as_done | low | small |  |
| rother-fg-s46 | close_as_done | low | small |  |
| rother-fg-stopread | close_as_done | low | small |  |
| rother-lab-0.6 | close_as_done | low | small |  |
| rother-lab-outcomecap | close_as_done | low | small |  |
| rother-lab-prereg | close_as_done | low | small |  |
| rother-lab-verifysweep | close_as_done | low | small |  |
| rother-pa-1 | close_as_done | low | small |  |
| rother-pa-2 | close_as_done | low | small |  |
| rother-pa-3 | close_as_done | low | small |  |
| rother-pa-4 | close_as_done | low | small |  |
| rother-pa-9 | close_as_done | low | small |  |
| rother-pr1-A | do | low | small |  |
| rother-pr1-E1 | close_as_done | low | small |  |
| rother-pr1-R3 | close_as_done | low | small |  |
| rother-pr1-R4 | close_as_done | low | small |  |
| rother-pr1-R8 | close_as_done | low | small |  |
| rother-pr1-cards | close_as_done | low | small |  |
| rother-pr1-sme5 | close_as_done | low | small |  |
| rother-pr1-sz | close_as_done | low | small |  |
| rother-pr18-Q11 | close_as_done | low | small |  |
| rother-pr18-Q14 | close_as_done | low | small |  |
| rother-pr18-Q21 | close_as_done | low | small |  |
| rother-pr18-Q22 | close_as_done | low | small |  |
| rother-pr18-Q23 | close_as_done | low | small |  |
| rother-pr18-Q24 | close_as_done | low | small |  |
| rother-pr18-Q25 | close_as_done | low | small |  |
| rother-pr18-Q31 | close_as_done | low | small |  |
| rother-pr18-Q33 | close_as_done | low | small |  |
| rother-pr18-Q34 | close_as_done | low | small |  |
| rother-pr18-Q35 | close_as_done | low | small |  |
| rother-pr18-Q36 | close_as_done | low | small |  |
| rother-rf-enable | close_as_done | low | small |  |
| rother-sb-1 | close_as_done | low | small |  |
| rother-sb-2 | close_as_done | low | small |  |
| rother-sf-2 | close_as_done | low | small |  |
| rother-sf-3 | close_as_done | low | small |  |
| rother-sf-6 | close_as_done | low | small |  |
| rother-sf-no | close_as_done | low | small |  |
| rother-sr-F1 | close_as_done | low | small |  |
| rother-sr-F2 | close_as_done | low | small |  |
| rother-sr-F3 | close_as_done | low | small |  |
| rother-sr-F8 | close_as_done | low | small |  |
| rother-ss-F6 | close_as_done | low | small |  |
| r1122-MQ4 | close_as_done | low | unknown |  |
| r1220-X1 | close_as_done | low | unknown |  |
| r1220-X2 | close_as_done | low | unknown |  |

## superseded (37)

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1122-E1 | close_as_done | medium | small |  |
| r1119-A13 | close_as_done | low | small |  |
| r1119-G2 | close_as_done | low | small |  |
| r1119-R7 | close_as_done | low | small |  |
| r1119-U1 | retire | low | small |  |
| r1121-ce-knobrule | retire | low | small |  |
| r1121-ce-q6experimental | retire | low | small |  |
| r1122-F7 | retire | low | small |  |
| r1122-F8 | retire | low | small |  |
| r1122-MINT | retire | low | small |  |
| r1128-02-5 | close_as_done | low | small |  |
| r1128-03-4 | retire | low | small |  |
| r1128-05-1.5 | close_as_done | low | small |  |
| r1128-12-A2 | close_as_done | low | small |  |
| r1128-13-L8 | do_later | low | small |  |
| r1128-14-H4 | retire | low | small |  |
| r1128-15-H2 | retire | low | small |  |
| r1220-E10-10 | retire | low | small |  |
| r1220-M4 | retire | low | small |  |
| r1220-R1-DESK | close_as_done | low | small |  |
| rother-arch-C4 | close_as_done | low | small |  |
| rother-arch-C8 | close_as_done | low | small |  |
| rother-arch-Q | retire | low | small |  |
| rother-arch-adr | retire | low | small |  |
| rother-bf-G3 | close_as_done | low | small |  |
| rother-dir-seq | retire | low | small |  |
| rother-dir-stop | retire | low | small |  |
| rother-lab-0.2 | retire | low | small |  |
| rother-pr1-R2 | retire | low | small |  |
| rother-pr1-sme4 | retire | low | small |  |
| rother-rf-next | retire | low | small |  |
| rother-sf-stop | retire | low | small |  |
| r1128-07-A4 | retire | low | large |  |
| rother-sr-F10 | retire | low | unknown |  |
| rother-sr-F9 | retire | low | unknown |  |
| rother-sr-claim | retire | low | unknown |  |
| rother-pr1-R5 | retire | unknown | unknown |  |

## direction_obsolete (27)

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1119-R3c | retire | low | small |  |
| r1119-T2 | retire | low | small |  |
| r1122-D6a | retire | low | small |  |
| r1122-F10 | retire | low | small |  |
| r1128-07-A1 | retire | low | small |  |
| r1128-07-A3 | retire | low | small |  |
| r1128-13-L7 | retire | low | small |  |
| rother-arch-D1 | retire | low | small |  |
| rother-arch-H1 | retire | low | small |  |
| rother-bf-Q | retire | low | small |  |
| rother-dir-B4 | retire | low | small |  |
| rother-dir-H1 | retire | low | small |  |
| rother-dir-H3 | retire | low | small |  |
| rother-dir-H4 | retire | low | small |  |
| rother-sr-F7 | retire | low | small |  |
| r1128-07-A2 | retire | low | medium |  |
| r1128-07-A5 | retire | low | medium |  |
| rother-dir-B2 | retire | low | medium |  |
| r1119-R4 | retire | low | large |  |
| r1128-07-A6 | retire | low | large |  |
| r1121-ce-dlvexpect | retire | low | unknown |  |
| r1122-D3 | retire | low | unknown |  |
| r1119-R13 | keep_open_owner | unknown | large |  |
| r1119-R6 | retire | unknown | unknown |  |
| rother-pr1-R6 | retire | unknown | unknown |  |
| rother-pr1-R7 | retire | unknown | unknown |  |
| rother-dir-D3 | retire | - | - |  |

## moot_by_evidence (5)

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1122-MQ1 | close_as_done | low | small |  |
| r1220-C02 | retire | low | small |  |
| r1220-DROP | close_as_done | low | small |  |
| rother-pr1-R1 | retire | low | small |  |
| r1220-DIR1 | retire | low | unknown |  |

## Needs the owner

Verdict owner_decision or recommendation keep_open_owner (64):

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1119-A12 | keep_open_owner | high | large | Acts 2-5 stuck-state hunting vs freeze |
| r1119-N2 | keep_open_owner | low | small | guardrail list; 'no auto-equip' line outdated |
| r1119-R13 | keep_open_owner | unknown | large |  |
| r1119-R4b | keep_open_owner | medium | large | arbiter control default 0; owner decision on repeat A/B or retire |
| r1119-U2 | keep_open_owner | medium | medium | scenario tier in merge queue is owner call |
| r1121-ce-cleanup | keep_open_owner | medium | medium |  |
| r1121-ce-differentials | keep_open_owner | medium | large |  |
| r1121-ce-whirl | keep_open_owner | low | medium |  |
| r1121-pg-stages | keep_open_owner | medium | medium | owner decision after 7 clean days on T2 blocking |
| r1121-sme-03 | keep_open_owner | medium | medium |  |
| r1121-tp-model | keep_open_owner | low | medium |  |
| r1122-E11-5 | keep_open_owner | low | large |  |
| r1122-E12 | keep_open_owner | low | small |  |
| r1122-MQ2 | do | medium | small | Q2 scope never written into decisions.md |
| r1122-P12 | keep_open_owner | medium | medium |  |
| r1128-01-F1 | keep_open_owner | medium | medium |  |
| r1128-01-Q | keep_open_owner | medium | medium |  |
| r1128-03-5 | keep_open_owner | medium | small |  |
| r1128-04-order | keep_open_owner | low | small |  |
| r1128-06-fix10 | keep_open_owner | medium | medium |  |
| r1128-06-fix8 | keep_open_owner | medium | medium |  |
| r1128-07-step4 | keep_open_owner | low | medium |  |
| r1128-10-B1 | keep_open_owner | medium | small |  |
| r1128-11-N7 | keep_open_owner | low | medium |  |
| r1128-11-R35 | keep_open_owner | low | small |  |
| r1128-14-M2 | keep_open_owner | low | small |  |
| r1128-14-M3 | keep_open_owner | medium | small |  |
| r1128-14-M6 | keep_open_owner | low | small |  |
| r1220-A4 | keep_open_owner | low | unknown |  |
| r1220-ACT1 | keep_open_owner | medium | small |  |
| r1220-C09 | keep_open_owner | high | medium | portal refusals 8.5-18.5/vh vs gate under 2; owner call |
| r1220-CAP | keep_open_owner | low | small |  |
| r1220-E10-2 | keep_open_owner | low | small |  |
| r1220-E5-HOT | do_later | low | small |  |
| r1220-F1 | keep_open_owner | medium | small |  |
| r1220-H2 | keep_open_owner | medium | small |  |
| r1220-H5 | keep_open_owner | medium | small |  |
| r1220-PT2 | keep_open_owner | low | large |  |
| r1220-PT6 | keep_open_owner | unknown | large |  |
| r1220-R2-PERF | keep_open_owner | medium | small |  |
| r1220-X3 | keep_open_owner | low | small |  |
| rother-act-D | keep_open_owner | medium | small |  |
| rother-act-F2 | keep_open_owner | medium | medium |  |
| rother-act-F6 | keep_open_owner | medium | large |  |
| rother-arch-C9 | keep_open_owner | low | small |  |
| rother-bf-N5 | keep_open_owner | low | small |  |
| rother-bf-N7 | keep_open_owner | medium | small |  |
| rother-dir-legal | keep_open_owner | medium | large |  |
| rother-lab-0.3 | keep_open_owner | medium | medium |  |
| rother-lab-0.7 | keep_open_owner | medium | small |  |
| rother-lab-F1 | keep_open_owner | high | small |  |
| rother-lab-cfgpin | keep_open_owner | high | medium |  |
| rother-lab-gatehost | keep_open_owner | medium | small |  |
| rother-lab-labscope | keep_open_owner | medium | small |  |
| rother-lab-snapkeep | keep_open_owner | high | small |  |
| rother-pr1-Q | keep_open_owner | medium | small |  |
| rother-pr1-ret | keep_open_owner | medium | medium |  |
| rother-pr18-Q26 | keep_open_owner | low | small |  |
| rother-pr18-Q37 | keep_open_owner | low | small |  |
| rother-rf-op | keep_open_owner | low | small |  |
| rother-rs-owner | keep_open_owner | medium | unknown |  |
| rother-sb-3 | keep_open_owner | low | small |  |
| rother-sr-outline | keep_open_owner | low | medium |  |
| rother-ss-F10 | keep_open_owner | low | small |  |

Retire recommendations that would collide with the rule "every accepted item is implemented, never half" unless the owner or a decision record names the item as dropped (54). Each has a cited owner decision or ADR in the assessment, but the retirement itself should be recorded in the tracker card fabletrack (TASK-75278) before the item is dropped:

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1119-R3c | retire | low | small |  |
| r1119-R4 | retire | low | large |  |
| r1119-R6 | retire | unknown | unknown |  |
| r1119-T2 | retire | low | small |  |
| r1119-U1 | retire | low | small |  |
| r1121-ce-dlvexpect | retire | low | unknown |  |
| r1121-ce-knobrule | retire | low | small |  |
| r1121-ce-q6experimental | retire | low | small |  |
| r1122-D3 | retire | low | unknown |  |
| r1122-D6a | retire | low | small |  |
| r1122-F10 | retire | low | small |  |
| r1122-F7 | retire | low | small |  |
| r1122-F8 | retire | low | small |  |
| r1122-MINT | retire | low | small |  |
| r1128-03-4 | retire | low | small |  |
| r1128-07-A1 | retire | low | small |  |
| r1128-07-A2 | retire | low | medium |  |
| r1128-07-A3 | retire | low | small |  |
| r1128-07-A4 | retire | low | large |  |
| r1128-07-A5 | retire | low | medium |  |
| r1128-07-A6 | retire | low | large |  |
| r1128-13-L7 | retire | low | small |  |
| r1128-14-H4 | retire | low | small |  |
| r1128-15-H2 | retire | low | small |  |
| r1220-C02 | retire | low | small |  |
| r1220-DIR1 | retire | low | unknown |  |
| r1220-E10-10 | retire | low | small |  |
| r1220-M4 | retire | low | small |  |
| rother-arch-D1 | retire | low | small |  |
| rother-arch-H1 | retire | low | small |  |
| rother-arch-Q | retire | low | small |  |
| rother-arch-adr | retire | low | small |  |
| rother-bf-Q | retire | low | small |  |
| rother-dir-B2 | retire | low | medium |  |
| rother-dir-B4 | retire | low | small |  |
| rother-dir-D3 | retire | - | - |  |
| rother-dir-H1 | retire | low | small |  |
| rother-dir-H3 | retire | low | small |  |
| rother-dir-H4 | retire | low | small |  |
| rother-dir-seq | retire | low | small |  |
| rother-dir-stop | retire | low | small |  |
| rother-lab-0.2 | retire | low | small |  |
| rother-pr1-R1 | retire | low | small |  |
| rother-pr1-R2 | retire | low | small |  |
| rother-pr1-R5 | retire | unknown | unknown |  |
| rother-pr1-R6 | retire | unknown | unknown |  |
| rother-pr1-R7 | retire | unknown | unknown |  |
| rother-pr1-sme4 | retire | low | small |  |
| rother-rf-next | retire | low | small |  |
| rother-sf-stop | retire | low | small |  |
| rother-sr-F10 | retire | low | unknown |  |
| rother-sr-F7 | retire | low | small |  |
| rother-sr-F9 | retire | low | unknown |  |
| rother-sr-claim | retire | low | unknown |  |

## Items the skeptic overturned

25 items; the first pass said retire or close, the skeptic found the cited change did not cover the item. All stay open:

| id | recommendation | value | effort | note |
|---|---|---|---|---|
| r1119-R1d | do | low | small | release-check not called by any release tool; L2 gate on sandbox uncited (overturned by skeptic) |
| r1119-R3e | do | low | small | resist order right, but whether dump stat includes penalty (TASK-216) unverified (overturned by skeptic) |
| r1119-R16 | do | medium | medium | shapeshift/martial arts not marked unsupported; Amazon pace and fidelity gates (overturned by skeptic) |
| r1121-pg-hosts | do | low | small | nightly.json and proving-ground.md still carry pre-ADR-0037 window and one-slot rule (overturned by skeptic) |
| r1121-ce-q9park | do | low | small | Whirlwind built despite A6 park; tail (arrow qty, prebuff) has no card (overturned by skeptic) |
| r1122-M5 | do | low | small | watch.map.fog-travel scenario and live look never built (overturned by skeptic) |
| r1128-05-2.2 | do | low | large | graduation evidence record has no superseding change (overturned by skeptic) |
| r1128-07-A7 | do | low | small | wantAura with named reason and dwell, two-build test (overturned by skeptic) |
| r1128-07-state | do | medium | small | arbiterControl/Families ledger rows still 'enabled', dates lapsed (overturned by skeptic) |
| r1128-07-arch | do | - | - | arbiter-as-decider target: no decision or card retires it (overturned by skeptic) |
| r1128-10-owner | do | - | - | VaultDirectEquip stays 1; N6 second half, N8, live check open (overturned by skeptic) |
| r1128-13-L2 | do | low | small | no live consumer of Decision.Hold after zoneretire (overturned by skeptic) |
| r1220-PT9 | do | low | small | owner decision lives only in mirror-card lane_note, not decisions.md (overturned by skeptic) |
| rother-arch-C2 | do | low | medium | container entrypoint.sh mode logic not moved to Go (overturned by skeptic) |
| rother-arch-C3 | do | medium | small | second-distro Linux run and uninstall path missing (overturned by skeptic) |
| rother-arch-C5 | do | low | small | Windows control channel only tagged U (overturned by skeptic) |
| rother-arch-C6 | do | low | small | licence/Bink-only check of Windows DLL set (overturned by skeptic) |
| rother-arch-measure | do | low | medium | 4-hour away run (TASK-246/248) never done (overturned by skeptic) |
| rother-dir-H2 | do | low | small | earned unattended return-screen read not covered (overturned by skeptic) |
| rother-dir-X | do | low | medium | post-death 'what would you have done' held, not retired (TASK-2345) (overturned by skeptic) |
| rother-dir-D2 | do | - | - | fade removal still open (TASK-2350, 2345) (overturned by skeptic) |
| rother-lab-0.4 | do | low | small | bare andyrecert.sh still uncapped; capenforce in Verify (overturned by skeptic) |
| rother-act-F1 | do | low | medium | proxy player (lab proxy) not built (overturned by skeptic) |
| rother-act-corpse | do | low | small | corpse retrieval only Andariel row; other acts' bosses written off (overturned by skeptic) |
| rother-bf-T7 | do | low | medium | chicken/portal-source and failed-run assertions have no counterpart (overturned by skeptic) |
