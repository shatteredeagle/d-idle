# Pairable scenario rows (decision-tree review, Phase 0, 2027-01-01)

> status: current, card dtpairrows (TASK-76335), docs only. Source: lab-lane measurements on the lab worker, copied in by the brief; nothing was re-run for this doc, no game. Tags: VL = VERIFIED LIVE (run dir named, journals compared with `tools/d2ddet/pair.sh --compare`); U = unverified. Run dirs are on the worker host under the cache and det directories named in "Evidence".

A row is **pairable** when same-binary runs of it are command-identical (commands-only compare of the d2dctl command journals). Rule: a row counts as pairable only after **5 identical same-binary runs**. Only pairable rows may gate later cards.

## Harness state the numbers were measured with

The compare depends on three harness fixes that are merged or queued (not all on main when measured):

- pairrace fix `73ab4442f0`: `labels:status` is a read verb (removes the index-6 start race: a labels status read at tick 0 versus after step 3).
- pair-finaltick `62a71cbd7c` (branch `agent/pair-finaltick`, on the pairrace fix): the final tick is dropped.
- pair-finaltick2 `496daba5c5` (branch `agent/pair-finaltick2`, on pair-finaltick): the final tick = the tick of the last COMMAND record is dropped (the bot quits mid-tick, so the last tick is partial).

Each number below says which tip it was measured with.

## 1. Rows

| row | class | seed | ticks / vmin | commands | same-binary identical | combat decision lines | notes |
|---|---|---|---|---|---|---|---|
| loadout.barbarian-dualswap (tree `agent/barbdualdrill` `ca1f93a27f`) | Barbarian | 11 | U | 44178 (44173 on the logging and base trees of the dtlog pairs) | **5/5 IDENTICAL** (VL) | 10 in the base build | 1 town trip. **PAIRABLE.** |
| merc.down-unaffordable-stays (tree `e51e2ebb87`, crowdN 3, 40 spawns) | Paladin | 11 | U | 23923 | **4/5** (VL); rep4 DIFFERENT at command index 256 (`step 2` vs `step 1` at ticks 260 / 259: startup stepper pacing) | 0 | one miss in five, so not yet pairable by the 5-identical rule. |
| d2bot.det-d4 (`tools/d2ddet/pair.sh`) | Sorceress ("Dety") | 23 | 5000 ticks | 10324 | 5/5 IDENTICAL with pair-finaltick (VL), plus 5/5 more with pair-finaltick2 (VL) | none | town and route only, no fight, so it is not a combat row. Before pair-finaltick: 2 of 3, the third differed at index 10577 on the last tick. Before the pairrace fix: the index-6 race. |
| d2bot.det-ds-dtl-base, 30000 ticks | Sorceress | 23 | 30000 ticks | 61571 vs 61569 (old rule); 61289 (finaltick2) | old rule: **NON-pairable**. With pair-finaltick2: **5/5 IDENTICAL** over 61289 commands (VL) | none | Old rule: the bot quits at tick 2179, the journal tick column is non-monotone (another clock reaches 14677), commands 61569 vs 61571, the only differences inside tick 2179 (280 vs 282 commands, `cmd use 11` vs `debug states`). With pair-finaltick2 the final tick 2179 is ignored (259 to 279 commands dropped per journal). |
| arena.andariel.sorceress-atk.l18-t10-merc (tree `647463b7f3`, base `373960820877`) | Sorceress | 11 | U | 57781 | 2 same-binary pairs (logging and base) IDENTICAL, plus 2 cross pairs IDENTICAL (VL); only 2 same-binary pairs, far below 5 runs | 27 | 0 `boss start` lines: the arena bypasses the quest-board seam. **Not counted** (2 same-binary pairs only), neutral on 2 pairs. |
| drill.andariel.clvl19 (board-driven) | Paladin | 11 | 45 vmin | differs | **NON-pairable** (VL) | U | see below. `boss start` lines: 3 per logging run, 0 base; `town trip` lines 6 to 7 per run. |

drill.andariel.clvl19 detail: same-binary pairs DIFFER at command index 417 (tick 208, `caps` vs `debug missiles` order inside the same tick; base1 vs base2 and the logging pairs alike); in the second set at indices 1034 and 1706; the journals have different lengths (for example 29096 vs 34972 ticks). The per-tick multiset compare (appendix) still finds hundreds to tens of thousands of ticks differing, so this is not an ordering artifact: the runs play different games.

## 2. Per-branch proof summary

| branch | tip (base) | verdict | what the pairs showed |
|---|---|---|---|
| dtlog-safety | `c3234784da` (`79e292651c`) | PASS on the barbdual row | same-binary x2 + cross x2 IDENTICAL, 44173 commands; decision lines carry the new input field 20/20 (base 10 lines, 0 input). |
| dtlog-bossstart | `647463b7f3` (`373960820877`) | PARTIAL | arena row neutral (57781 commands) but no `boss start` line there; the board row shows 3 `boss start` lines per logging run but is non-pairable; neutrality on a pairable board row not obtained. The unit round-trip test is the proof of the line. |
| dtlog-trip | `42ef2111fd` (`66749fbc40`) | PASS on the barbdual row | IDENTICAL 44173; 1 town trip line per run with input and tune in the logging build (0 in base). 2 in-town "heal below the resume line" trip lines on the drill row lacked input and tune (hero informed). |
| dtlogtrip | `08cd06768f` (`66749fbc40`) | PASS | same row, IDENTICAL 44173; input and tune on the 1 trip line; the repair-trip line input is covered by the unit test only (no repair trip in the row). |

## 3. How to run a pair

1. Two runs of the same scenario row, tree, class and seed, each into its own dir:
   `tools/provingground/run.sh -id ROW -class C -seed N -parallel 1 -out DIR` (twice, DIR differs).
2. Journals are at `DIR/<row>-<Class>-<seed>/out/*.jnl`.
3. `tools/d2ddet/pair.sh --compare A.jnl B.jnl`. Exit 0 identical, 1 different (prints the first differing command index), 3 refused.
4. Cross-binary pair: the same with two trees (one per run).
5. Per-row rule: pairable only after 5 identical same-binary runs. The card text asks for six per class; the data has 5 per row, so this doc says 5, not 6.

Runs through the Orrery queue equaled direct runs: one pair via lab job `lg-01MB9TX2ANZNXB4WBS45YW5KHS` was IDENTICAL, 10324 commands, in 44 s (VL, det row).

## 4. Stop condition (card AC3)

If no combat-heavy row is pairable, P-pair is dropped as a gate and the chain-level merges (M6 level-slice tails, route choosers) move behind P-arms. That condition is **not met**: the barbdual row (Barbarian, seed 11, combat, 5/5 identical) is pairable, while the arena Sorceress row is not counted (2 same-binary pairs only, neutral on 2 pairs). The gate stays. Only the rows marked PAIRABLE above may gate cards; the Paladin merc row (4/5) and the board-driven drill row do not yet.

## 5. Known limits

- Board-seam neutrality on a pairable board row was not obtained (the only board row is non-pairable).
- Merc row: 1 startup pacing miss in 5 (index 256).
- Class coverage: Barbarian = barbdual row (5/5, combat); Sorceress = the det row (5/5 and 5/5 more, town and route only, no fight) and the arena row (not counted, combat); Paladin = the merc row (4/5) and the board drill row (non-pairable). The card asks six same-binary runs per class; the data has 5 per row, so AC1 was accepted at five per row by the coordinator (2027-01-04).
- Possible later card: a pairable board-driven row.
- The tips above are a merged-or-queued harness stack; numbers measured before pair-finaltick2 use the old last-tick rule and are labeled so.

## Evidence

Run dirs on the worker host: `exp-pgpair-2027-01-01` (andyrecert cache), `exp-pgds-2027-01-01`, `exp-pgdb-2027-01-01`, `exp-pgdb2-2027-01-01`, `exp-pgtrip-2027-01-01`, `exp-pgtrip2-2027-01-01`, `exp-pgtrip3-2027-01-01`; the lab det dir entries `pfx*`, `pft*`, `q3k*`, `q5k*`, `dsb3-*`. Not re-run for this doc.

## Appendix: per-tick multiset compare (`pair-tickset.py`)

```python
#!/usr/bin/env python3
# order-insensitive-within-a-tick commands-only compare of two d2dctl journals (same read-verb filter as pair.sh)
import sys,collections
READS=set("state dump monsters ground hash npcs items info ping clock screenshot debug:players debug:portals labels:status".split())
def load(p):
    out=collections.defaultdict(list); last=0
    for line in open(p,errors='replace'):
        q=line.rstrip("\n").split("\t")
        if not q or q[0]!=">" or len(q)<3: continue
        w=q[2].split(); v=w[0] if w else ""
        t=int(q[1]); last=max(last,t)
        if (v+":"+w[1] if len(w)>1 else v) in READS or v in READS: continue
        out[t].append(q[2])
    return out,last
a,la=load(sys.argv[1]); b,lb=load(sys.argv[2])
fin=max(la,lb)
ts=sorted(set(a)|set(b))
ndiff=0; first=None; nset=0
for t in ts:
    if t==fin: continue
    if sorted(a.get(t,[]))!=sorted(b.get(t,[])):
        ndiff+=1
        if first is None: first=(t,sorted(set(a.get(t,[]))^set(b.get(t,[])))[:4])
    if a.get(t,[])!=b.get(t,[]): nset+=1
print("ticks compared %d, ticks whose commands differ as a multiset: %d, ticks differing only in order: %d%s"%(len(ts),ndiff,nset-ndiff,(" ; first multiset diff at tick %d: %s"%first) if first else ""))
```
