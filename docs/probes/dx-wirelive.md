# dx-wirelive: the golden wire files against a real headless d2d

> status: first run 2026-12-21 (card dxwirelive, TASK-75127). Tags: V verified by the run below, S secondary, U unverified.

Command (worker host, one headless engine at a time, private socket and HOME, `--no-save`, no window, nice 19):

    labrun <worker host> -- tools/agentrun.sh dxwirelive --ttl 900 -- tools/d2ddet/wirecheck.sh

Binary (V, `sha256sum`): the lab default link `fork/bin/d2d.current` of the lab dir, build `d2d.line20261209-e882f88b-linuxbuild`,
sha256 `a176430d25274ac4c25e217487b42dc084632654c10d268bfd80c5e6947d294a` (line `didle/rebase-20261208`). Game data: the lab data dir.
Hero: a fresh Sorceress, seed 1, `--start-screen ingame`. Exit code read from the script itself: `1` (18 blocks differ).

## How blocks are judged
Grammar, not bytes: same status class (an `err` is compared by its first word), same line count for fixed-shape verbs, and every key of
the golden line present in the reply line (k=v tokens, JSON keys). A tab-separated row with no k=v token is compared by field count only.
A write verb is not sent (no file is marked `safe-on-fresh-hero`: 0 of 4). A block whose name says it documents another engine
configuration (`-old`, `-off`, `-unknown`, `no-scene`, `-laboff`) is skipped. A block the fresh hero cannot answer for lack of the
golden's state (`err no ...`/`err not ...` where the golden says ok) is `state`, not a failure. An empty list on the fresh hero is a `note`.

## Per file (V, one run)
| file | flags | pass | FAIL | note | state | skipped |
|---|---|---|---|---|---|---|
| lockstep.txt | `--lockstep` (+ a second engine without it for `step-free-running`) | 7 | 4 | 0 | 0 | 1 |
| reads.txt | `--lab-verbs --read-combat` | 34 | 8 | 9 | 1 | 7 |
| input.txt | `--lab-verbs --item-verbs` | 14 | 3 | 1 | 1 | 59 |
| vault.txt | `--lab-verbs --vault-verbs --item-verbs` | 6 | 3 | 2 | 0 | 49 |

## Differing blocks (first difference each)
lockstep.txt (tags U or S in the file):
- `lockstep-on`: golden is a bare `ok`, the binary sends one payload line first (line count 0 vs 1). The `lockstep-off` block was skipped by the name rule `-off`
  (it is a write, and no file is safe-on-fresh-hero); treat both as U.
- `hash`: `err unknown verb 'hash'`. `events-since-0`: `err unknown verb 'events'`. This binary has neither verb.
- `step-free-running`: golden `err step ...`, binary `err not in lockstep mode (lockstep on)` (class differs).

reads.txt: `items` (line 5 lacks `loc,slot,q,panel,id,size,at`, a row of another shape than the golden's); `debug players` (8 fields, golden 7);
`debug presets` (5 fields vs 6); `debug objectlist` (8 vs 9); `debug grid 5` (line 106 is not a `#` row); `debug itemat 9` (class `not` vs `no`);
`debug states` (status rest lacks `absorb,maxlife,maxmana,def,buffs`); `debug passives` (rest lacks `16,79`, a state-dependent id list).
input.txt: `item reward-state` (answers the item usage line: this binary has no such sub-verb); `quest status` and `quest text`: `unknown verb 'quest'`.
vault.txt: `item decode` and `item price` (`err parse d2s items: missing JM`: the invented `aabbccdd11` is not an item the binary accepts);
`item price ... Akara` (`npc Akara is not in npc.txt (lower case ids: akara, gheed, ...)`).

## Verb-map probe (V)
Probe engine flags: `--lab-verbs --read-combat --item-verbs --vault-verbs`; the binary does not list `--respec-verb` (it refuses to start with it).
Every verb of `data/d2dverbs/verbs.json` was sent with one bogus argument. 114 answer, 10 are not probed (quit, save, screenshot, framefeed,
`lockstep on/off`, `cursor off`, `debug die/kill/mana full`), and 7 answer `unknown verb`: `hash`, and `quest talk|hear|close|service|status|text`.
`info` answered `w=800 h=600 frame=3 overlay=off`. `caps` listed 43 tokens, among them `state.caps`, `ground.full`, `item.full`, `item.create`,
`item.vault`, `item.decode`, `item.price`, `vault.stats`, `item.equipdirect`, `item.unequipdirect`, `item.wearset`, `cube.make`, `read.minions`,
`read.skillstate`, `read.combat-events`; the quest and respec families are absent from it (V, the line in the run log).

## Consequences
- The pinned lab binary has no `hash`, `events` or `quest` verb: any bot path or lockstep journal rule that needs them fails on it (S: the journal's
  `hash` checkpoint is optional by its own comment). Card dxlabcut (item 16) must say what the candidate binary answers to the same run.
- Blocks to replace by recorded ones (patch in the card report, not applied here: the files belong to dxwirepin1 to 4): the 18 blocks above, plus the
  U blocks the run could not reach (every write verb: 59 and 49 blocks of input.txt and vault.txt skipped; a follow-up needs files marked `safe-on-fresh-hero` and a
  prepared state).
- Not verified: write verbs, any state-dependent reply (monsters, ground, menu, portals, warps, doors, corpses came back empty on a fresh hero), the
  `--lockstep` write refusals, the sandbox image's binary (this run is the lab default only).

## Second run: card wirefix (TASK-75385, 2026-12-22)
Same binary and hash (V). Command: `labrun <worker host> -- tools/agentrun.sh wirefix --ttl 900 -- tools/d2ddet/wirecheck.sh`; exit code 0 (V, the script's own line
`exit code: 0`). `d2ddet wirecheck` is now a real subcommand in `cmd/d2ddet/main.go` (the init hook is gone).

How the 18 differing blocks were settled (the d2dctl tests pin the old replies and the card may not edit them, so a block is replaced in place only where a test stays green):
| class | blocks | what changed |
|---|---|---|
| replaced in place by the recorded reply, tag V | `lockstep-on`, `step-free-running` | recorded text of this binary |
| `[superseded]` (a client test pins the old reply; the recorded block lives in the new `recorded.txt`, V) | `items`, `debug players`, `debug presets`, `debug objectlist`, `debug itemat 9`, `debug states`, `debug passives`, `debug grid 5`, `item decode`, `item price`, `item price ... Akara` | the old block is skipped by wirecheck and keeps its tag |
| `[verb-absent]` (this binary lacks the verb; not faked: wirecheck passes it as a note only while the binary refuses it) | `item reward-state`, `quest status`, `quest text` | marker in the source= text |
| `[verb-absent-on-shipped]` (goldenmark, 2026-12-22: the verb exists only on the runner line; passes as a note when the binary refuses it and when it answers ok, values not compared) | `hash`, `events-since-0` | marker in the source= text |
| `[line-reply]` (goldenmark: the payload carries free-text tooltip lines that differ between builds; `[` header lines compared by grammar and count, indented lines ignored) | `items-recorded` | marker in the source= text |

`recorded.txt` (19 blocks, header `safe-on-fresh-hero`, one private engine with all four lab flags) also holds the first recorded replies of the write verbs
`item create` (stash, pack, duplicate key, short hex), `vault stats`, `item decode` and `item price` on a real item (the `hp1` bytes of the fresh hero's own
`item full` line, so the binary accepts them; `item price` needs the lower case npc id `akara`). All V, same run.
Differences the recorded blocks show against the old goldens (V): `debug players` has an 8th field (level); `debug presets` and `debug objectlist` rows have an
empty name for plain objects and the hero's town, not the Act 1 wilderness; `debug states` answers a payload line then `ok`, not `ok k=v`; `debug passives`
answers a bare `ok` on a fresh hero; `debug itemat 9` says `not in the inventory panel`; `debug grid` is 206 rows of `#` and `.`.
Still unreached (U): every other write verb of input.txt and vault.txt (52 and 59 blocks skipped: they need a prepared state: monsters, a corpse, a shop, a quest),
and state-dependent reads that stay `note` on a fresh hero (monsters, ground, menu, portals, warps, doors, missiles, corpses).
