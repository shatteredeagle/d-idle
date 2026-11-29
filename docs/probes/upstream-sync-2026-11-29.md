# d2d upstream sync and the item generator PR drafts (2026-11-29)

> status: current (card upstreamsync2, TASK-1241, 2026-11-29). Read-only on upstream: `git fetch` and `git merge-tree` in the private fork checkout on the worker host, `gh pr list` / `gh release list` (read). Nothing posted to GitHub, nothing pushed, the fork not changed. Supersedes the sync part of `docs/upstreamsync.md` (2026-11-01) for today. Tags: V = verified (how said), S = read in a doc or log, U = unverified. Not verified live (no game instance used).

The user asked two things on 2026-11-29: (A) are we in sync with the d2d upstream releases and main, and (B) did we open a PR upstream for the rare item fixes. Short answers:

- **(A) No, not in sync, but close in time.** Our newest line was cut on 2026-11-28 from upstream as of 2026-11-27 23:00 (CET); upstream has since merged 194 commits (166 without merges). The drift timer says "rebase due". The merge preview has 5 conflicted files, all small. Recommendation in section 1.5.
- **(B) No PR was opened** for any item generator work, by rule (nothing is posted without the user's go). Upstream ported its own rare roll on 2026-11-24 (#730, not ours), so "the rare fixes" are already upstream; what is still ours alone is the crafted roll, the cube's forced affixes, creation flags, output mods, base upgrades and a class-affix filter. Six draft PR bodies are in `docs/upstream/drafts/` (section 2.3).

## 1. Sync status (A)

### 1.1 Upstream (V, `git fetch upstream --tags` at 2026-11-29 about 09:35 EST)

| Ref | Commit | Date |
|---|---|---|
| upstream `main` | `10cc53438` (merge of #832; #834, ours, merged just before) | 2026-11-29 14:51 CET |
| newest tag / release | `v0.15.0` = `ec1418266`, GitHub release "D2: Decomped - v0.15.0", marked Latest | 2026-11-26 |
| earlier releases | v0.14.0 (11-22), v0.13.0 (11-18), v0.12.3 (11-17) | |

### 1.2 Our lines (V, private remote fetched the same minute)

| Branch (private remote) | Tip | Date | Role |
|---|---|---|---|
| `didle/integrate-20261129` | `1475e4828` | 2026-11-29 00:54 EST | newest line: rebase line + atomic save + item generator fixes + `cube make` (docs/probes/fork-integration-2026-11-29.md); not rolled out |
| `didle/rebase-20261128` | `df517276a` | 2026-11-28 00:20 EST | last rebase onto upstream (the drift timer's tip) |
| `didle/atomic-save-devp30-20261128` | `568900934` | 2026-11-28 | what the sandboxes run (S, fork-integration doc) |

- Merge base of both lines with upstream main: `28a6c6491` (merge of #806, 2026-11-27 23:00 CET). V `git merge-base`.
- Last rebase: 2026-11-28 (`didle/rebase-20261128`); the previous one was 2026-11-25. V branch dates.
- `v0.15.0` is contained in our line (V `git merge-base --is-ancestor`): we are past the newest release, behind main only.
- Counts (V `git rev-list --count --left-right`): integration 158 ahead / 194 behind; rebase line 136 ahead / 194 behind. Without merges upstream is 166 commits ahead of our base.
- 11 of our own commits that upstream merged after our base (#834 revive think, the guided-missile and Poison Explosion batch, search.py, the monster-foe refactor) are not in our line (V `git log --author ... upstream/main --not integrate`); a rebase picks them up and drops the fork copies where they exist.
- Upstream item generator commits since our base (V `git log -- components/rules/items components/rules/rules.cpp ...`): `134f4591b` / `b111ff329` start items made in the first game, `1b4536e8c` and `200f50330` imbue made as a drop and keeping ethereal by its record, `707c57a99` the no-sockets draw order, `f9e2cfbaa` a new weapon's base damage kept until loaded. The record-flags parameter of `roll_item` (`record_flags`: no ethereal 2, force ethereal 4, no sockets 8) came with these; it overlaps our `ItemRequest` (section 1.4).

### 1.3 The drift timer (V, read only on the board host)

`d2-fork-drift.timer` runs daily 05:30 EST on the board host; its last output (`fork-drift.json`, checked 2026-11-29 10:30 UTC):

| Field | Value |
|---|---|
| tip | `didle/rebase-20261128` (`df517276a`) |
| upstream then | `2e2c50942` |
| behind | 121 (limit 40) |
| conflicts forecast | `components/game/fight/strike.cpp` |
| our merged PRs missing | none (the 11 above merged after 05:30) |
| verdict | `rebase_due: true` ("behind 121 > 40; 1 conflict(s) forecast") |

The timer only looks at `didle/rebase-*` tips, so it does not see `didle/integrate-20261129` (whose extra conflicts are in the item generator, below). Proposal for the ops repo (not changed here): let `fork-drift.sh` pick the newest of `didle/rebase-*` and `didle/integrate-*`.

### 1.4 Merge-tree preview against upstream main `10cc53438` (V, `git merge-tree --write-tree`)

| Line | Result | Conflicted files (hunks, ours / theirs lines) |
|---|---|---|
| `didle/rebase-20261128` | 2 conflicts | `components/game/fight/strike.cpp` (1 hunk: our combat journal note vs upstream's soft-blow get-hit flag), `assets/icon/README.md` (1 hunk) |
| `didle/integrate-20261129` | 5 conflicts | the two above, `apps/d2d/session/controls.cpp` (1 hunk: include list, keep both), `components/rules/items/item_gen.hpp` (2 hunks: our `ItemRequest` vs upstream's `record_flags` int on `roll_item` / `generate_item`, our `game_affix_ids` declaration), `components/rules/rules.cpp` (5 hunks, 1 to 4 lines each: the same parameter, the socket and ethereal flag tests) |

Everything else auto-merges (32 files touched on both sides, mostly `apps/d2d/*`, `components/game/*`, `tests/*`). The item generator hunks are one decision, not five: upstream now reads creation flags 2 / 4 / 8 as an int; our `ItemRequest.flags` carries the same three plus 0x10 (sockets for sure) and the forced rows. Resolution: keep upstream's int constants and parameter, add 0x10 to it, and pass the forced rows as a separate parameter (or a request struct that holds upstream's int). That is also the shape the PR drafts propose, so the rebase and the PRs should agree on it.

### 1.5 Recommendation

Rebase now (today or the next night window), as one new line from upstream main, before the integration binary is rolled out:

1. `didle/rebase-20261130` from upstream main (the fork's rebase routine, docs/process/fork-sync-cadence.md), carrying the integration branch's commits; resolve the item generator conflict as in 1.4 (upstream's `record_flags` kept, 0x10 and the forced rows added).
2. Rerun the integration doc's 224-cell emulator equality (`drops.py igo` / `drops.py cube` against `drop-dump`) and the fork tests listed there; then roll that binary instead of `d2d.integrate-20261129-1475e4828`.
3. Reason to do it now rather than after the rollout: the integrate image would ship 194 commits behind with a hand-merged generator that upstream has since changed under it; rebasing after the rollout means resolving the same generator hunks twice and re-running the oracle twice.
4. Cadence after: the drift limit (40) is crossed in about a day at upstream's current pace (about 100 commits a day on 11-28); a rebase every two to three days, or when one of our PRs merges, keeps conflicts at this size.

## 2. Item generator: ours vs upstream (B)

Method: `git diff upstream/main...didle/integrate-20261129` over `components/rules/rules.cpp`, `components/rules/items/{item_gen.hpp,cube.hpp,cube.cpp}` (576 diff lines), plus upstream main's own `cube_make`, `roll_item` and `docs/research/re/cube.md` read in full at `10cc53438` (V source read). Game side: docs/research/itemgen-oracle.md and docs/probes/fork-integration-2026-11-29.md (V there by emulator runs; S here, not re-run).

### 2.1 Did we open a PR?

No (V `gh pr list -R <upstream> --author <our account>`: the only open PR of ours is #835, curse areas; no PR by anyone touches the cube or a crafted roll; `--search cube|crafted|affix|ethereal` finds only merged trace and port PRs). The rare port upstream is #730 by another contributor (merged 2026-11-24), not ours. Our item generator work lives only on private fork branches (`itemgen-rare`, `itemgen-cubemods`, `itemgen-upgrade`, `itemgen-fix3`, `forkcube`, `didle/integrate-20261129`), all on bases older than upstream main.

### 2.2 Per topic

| Topic | Upstream main `10cc53438` (V source read) | Ours (integration) | Verdict |
|---|---|---|---|
| Rare roll (count table, coin per pick, type-filtered names, class filter, inclusive weight draw, mods after the picks, staff mods, finishing tail, rare to magic to superior to normal fallback; gap doc R1..R9) | ported (#730, FUN_005c1bf0 path in `roll_item`); our integration kept upstream's rare code (the fork-integration doc's resolution) | upstream's plus the forced-row hook and the class-affix filter below | **upstream already fixed.** Not a PR. The integration's 140,000 / 140,000 rare cells ran on upstream's rare path plus our two hooks (V there) |
| Class (automagic) affix on rares and crafted (FUN_005c1940 via FUN_005c1560 with flag 0) | still asks `spawnable`, no class filter, does not exclude the groups the item's affixes already have | none of the three | **real gap** (small); draft `itemgen-class-affix.md` |
| Crafted roll (FUN_005c21d0: rare names, rand(5) count raised to an ilvl floor, coin per pick, redraw on a repeated row or group, no-names fallback to normal) | none: `cube_make` makes a rare and relabels it quality 8 (3 to 6 affixes); upstream's own cube.md "Gaps" lists it | ported, quality 8 end to end in `roll_item` | **real gap**; draft `itemgen-crafted.md` |
| Forced `pre=` / `suf=` in the cube (FUN_005c1560's preferred row: skips the level window, falls back when another filter refuses) | parsed into the output, never passed on; upstream's Gaps list names it | forced rows per slot for magic, rare and crafted | **real gap**; draft `itemgen-forced-affix.md` |
| Creation flags the cube passes (never ethereal unless `eth`, no drop sockets unless `sock` without a count, which means sockets for sure) | the flag machinery exists since 2026-11-28 (start items, imbue) but `cube_make` passes none: the 5 percent ethereal roll and the 33 percent drop socket roll run on cube outputs; `eth` sets the flag without the x1.5 defence and halved durability | the four flags passed; 0x10 added | **real gap** (partly closed upstream: the roll side); draft `itemgen-cube-flags.md` |
| Cube output mods (on the item: `sock` opens sockets, `ac%` lifts the defence; chance on the unit seed, values on the own seed; ethereal x1.5 again after each mod) | mods applied without the item, chance and value on the own seed (a constant seed 0 for `useitem` / `mod` outputs): the socket recipes give no sockets (V read: the `sock` property needs the item; U by run on upstream) | all of it | **real gap**; draft `itemgen-cube-mods.md` |
| Base upgrade (`useitem,mod,exc` / `eli`: the item takes the tier's base, the copy's seeds, defence and durability redrawn from the new base, ethereal kept without its bonus) | `useitem` with `mod` copies the input and keeps its code: an upgrade recipe returns the item unchanged (V read) | all of it | **real gap**; draft `itemgen-base-upgrade.md` |
| `cube make` verb, `cube_dry`, `cube_same_item`, the `--ladder-runewords` switch | n/a | devctl lab verb and d.idle mode switch | **fork-only**, never proposed (lab tooling and a deliberate deviation) |
| `game_affix_ids`, `drop-dump igo` / `cube`, `drops.py igo` / `cube` | upstream has `drops.py` (items, rare, remade) but not these modes | the twin and the oracle | goes upstream as the **oracle commit** of the first PR, reused by the rest |

### 2.3 The drafts and the order to submit

All six are drafts only (`docs/upstream/drafts/`); none has a branch on upstream's base yet. Each needs, before posting: a fork branch `fid/itemgen-<topic>-r1` cut from upstream main (after the rebase of 1.5), the oracle commit first, the claim second; the BEFORE count on upstream main (the cells below, run against the parent), presubmit / pr_guard / clang-tidy; an independent verifier pass; the user's go. The equality numbers in the drafts are the AFTER side on the integration binary (V there); every before count on upstream main is owed (U).

| Order | Draft | Why this order |
|---|---|---|
| 1 | [itemgen-cube-flags.md](../upstream/drafts/itemgen-cube-flags.md) | smallest; extends upstream's own `record_flags` by one bit and passes them from the cube; carries the oracle commit (`drops.py cube`, `drop-dump cube`) |
| 2 | [itemgen-cube-mods.md](../upstream/drafts/itemgen-cube-mods.md) | the most visible gap (socket recipes make no sockets); `cube.cpp` only |
| 3 | [itemgen-base-upgrade.md](../upstream/drafts/itemgen-base-upgrade.md) | stacks on 2 (the copy's unit seed feeds the mods' chance roll) |
| 4 | [itemgen-crafted.md](../upstream/drafts/itemgen-crafted.md) | `roll_item`; the biggest distribution change (crafted items lose 2 affixes on average at low item level) |
| 5 | [itemgen-forced-affix.md](../upstream/drafts/itemgen-forced-affix.md) | after 4 (crafted takes a forced row per slot too; same `choose` lambda) |
| 6 | [itemgen-class-affix.md](../upstream/drafts/itemgen-class-affix.md) | independent and small; last because its before count is the least known |

Open-PR limit: one of ours is open (#835). Post one at a time (each waits for the previous merge or the maintainer's word), which is also what the stacking of 2 and 3 needs.

### 2.4 What needs the maintainer's attention

- **API shape.** Upstream's `record_flags` int and our `ItemRequest` overlap. The drafts propose: keep the int, add bit 0x10 (sockets for sure), and add the forced rows as their own parameter in PR 5. Ask before PR 5 whether he prefers a request struct.
- **Their Gaps list.** Upstream's `docs/research/re/cube.md` "Gaps" already names crafted, forced `pre=` / `suf=`, `mod`'s new base stats and the copy's seed; each PR removes its line there.
- **Seed streams.** PRs 1 to 3 change which seed the cube draws on and how many draws it makes; any upstream test that pins a cube output's exact item changes. At `10cc53438` only `tests/test_cube.cpp` calls `cube_make` (the Horadric Staff, a fixed output) and `tests/quests_d2d.py` transmutes; neither pins a random output (V `git grep`; U whether they still pass: not run).
- **Ethereal weapons.** After each cube mod game.exe multiplies an ethereal weapon's base damage again; upstream now keeps a new weapon's base damage until loaded (`f9e2cfbaa`), ours does not apply the x1.5 to it. Say so as a limit in PR 2, or add it there if the maintainer wants it.
- **Elixir.** The elixir roll (FUN_0065e8e0) is stubbed in d2d; the `items` and `rare` oracle runs each keep their one known line apart. Not part of these PRs.

## 3. Reproduce (read only)

In the private fork checkout on the worker host:

```
git fetch upstream --tags && git fetch <private remote>
git rev-list --count --left-right <private remote>/didle/integrate-20261129...upstream/main
git merge-tree --write-tree --name-only <private remote>/didle/integrate-20261129 upstream/main
git diff upstream/main...<private remote>/didle/integrate-20261129 -- components/rules/rules.cpp components/rules/items
git log --author=<our account> --format='%h %s' upstream/main --not <private remote>/didle/integrate-20261129
```
