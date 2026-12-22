# dx-fkjournal: the combat journal sits on upstream's event sites

> status: written 2026-12-22 (card fkjournal, TASK-75133; plan item 20 of [../research/devctl-exit-plan-2026-12-19.md](../research/devctl-exit-plan-2026-12-19.md), card text in [../research/devctl-exit-cards-2026-12-19.md](../research/devctl-exit-cards-2026-12-19.md)). Tags: V verified by the command named, S shown by an existing record, U unverified. Fork code is not in this repo (GPL, docs/decisions.md); this file is the record. Follows dx-fkverbfiles (card TASK-75130, branch `dx-verbfiles`).

## The commit (V)

Private fork remote, branch `dx-journal`, tip `eaf4dd564f98a3fcd89030c58cca27cb7d51a97d` on `b4e94518a` (the `dx-verbfiles` tip). V: `git ls-remote` of the private remote printed `eaf4dd564f98a3fcd89030c58cca27cb7d51a97d refs/heads/dx-journal` after the push of 2026-12-22 (no GitHub remote touched). Diffstat: 5 files, 45 insertions, 15 deletions.

## What "upstream's event sites" are (V, read)

Upstream's `World` `Event` variant (`components/game/world.hpp`, 15 kinds) carries no combat kind, so there is no upstream attack or kill event to hang a note on. Its own event sites are the item-event raises of the fight code: `raise_attack_event` in `Fight::land` (event 7, skill on attack), `Fight::killed` (kill), the hit stats in the strike code, `hurt_side` (get hit), `Fight::burst` (missile ends). The hooks sit at those places, each one call.

| Event kind | Site (upstream function) | Hook (one call, body in `combat_journal.hpp`) |
|---|---|---|
| cast | `Fight::pay` (`fight/tick.cpp`), after the mana is paid | `journal_cast` |
| refuse | `Fight::start_swing` (`fight/strike.cpp`), the `asked < 0` refusal | `journal_refuse` |
| block | `Fight::land`, the line that calls `raise_attack_event()` for a block | `journal_swing(..., block, ...)` |
| miss | `Fight::land`, the line that calls `raise_attack_event()` for a miss | `journal_swing(..., miss, ...)` |
| hit | `Fight::land`, wraps the result of `blow_hurt` (`if (journal_hit(blow_hurt(...), ...))`, passes the result on, notes after the life is taken as before) | `journal_hit` |
| kill | `Fight::killed` (`fight/deaths.cpp`), first line | `journal_kill` |
| hurt | `Fight::hurt_side` (`fight/tick.cpp`), after the life is taken | `journal_hurt` |
| missile_hit | `Fight::burst` (`fight/missiles.cpp`) | `journal_missile_hit` |

Besides the eight, one fork line stays: `fight.journal.clock = now_ms;` in `World::tick_level` (the cast site `pay` has no clock in reach), and `CombatJournal journal;` plus an include in `fight.hpp`. Ring: `components/game/combat_journal.hpp` (fork-only, now also holding the hook bodies as templates on the Fight type, so no include of `fight.hpp`). Verbs: `apps/d2d/devctl/debug_combat.cpp` (fork-only, unchanged). Off-switch: `--read-combat` absent (and `--lab-verbs` absent): `note` returns after one relaxed atomic load; `journal_refuse` and `journal_missile_hit` also return before touching anything.

What changed against the parent (V by `git diff -U0 564b44792`, over the six upstream-owned files above): hunks 13 to 12, added lines 27 to 20, removed lines 4 to 4. The count is nearly the same because each site was already one line; the gain is that no upstream line is restructured any more (the old `land` hit site had split `if (blow_hurt(...))` into a `died` local, the old refuse site had grown braces and a guard, and two locals `note_source`, `note_skill` sat in `land`).

## AC3: which kinds upstream's Event variant already has (V, read)

`std::variant<LevelChanged, Reassigned, Lightning, QuestQuake, OpenUI, Speech, QuestNews, MusicCue, TradeResult, AmbientDip, ServiceResult, Message, StoneOrder, UniqueEvent, UseCursor>` at `components/game/world.hpp:133`, V read on upstream main at `564b44792` and again on the day's fetch of upstream main (`acc0a953c`): the same 15.

| Journal kind | In upstream's Event? |
|---|---|
| cast | no |
| hit | no |
| miss | no |
| block | no |
| refuse | no |
| hurt | no |
| kill (not in the card's six) | no; the nearest is `Message::slain` (a chat line, kind `slain`), which carries a name and text, not ids |
| missile_hit | no |

So none of the six exists; an upstream offer would add new kinds (input for card upoffers: `up-event-kinds.md`). The `static_assert` in `scenario/runner.cpp` (15 kinds) would need a line per new kind there.

## Tests (AC2)

Build: `cmake -S wt-journal -B build-journal -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TESTS=ON -DD2D_BUILD_TOOLS=ON -DD2D_BUNDLED_FFMPEG=ON -DD2D_BUNDLED_STORMLIB=OFF -DD2D_CCACHE=ON -DD2D_CHECK_HEADERS=OFF -DD2D_TESTS_DEBUG_INFO=ON -DD2D_TESTS_SHARED=ON -DD2D_WERROR=OFF`, then `ninja -j4 d2d scenario-run test_combat test_sr_p2_runner test_sr_p3_statehash test_world_determinism`, nice 19, through `tools/agentrun.sh`. NOT built: the other 2000 test targets (the full tree build was started and stopped for time); `D2D_CHECK_HEADERS` was OFF (the header check of the fkline build was not repeated, U).

- V: `ctest -R "combat_reads_d2d|^test_combat$|test_sr_p2_runner|test_sr_p3_statehash|test_world_determinism|lab_verbs_d2d"`: 6 of 6 passed. `combat_reads_d2d` is the one that runs `debug minions`, `skillstate` and `combatlog` on a real engine. U: `test_combat` passed in 0.00 s, probably a stub with no cases of its own; it is no evidence for the journal.
- V, the golden reads: `tools/d2ddet/wirecheck.sh` on the new binary and on the `dx-verbfiles` binary (`build-verbfiles`): both exit 1 with `17 block(s) differ`, the same 17 as in dx-fkline's record, and the two outputs differ in one text line only (the `menu choose` probe, `menu: no line "wirecheck-probe"` against `menu: no NPC menu is open`, a verb the journal does not touch; U why it varies). The three combat blocks answer in both. So the golden reads are no worse than at the parent; they are not green, for the old reasons (U: the golden files are older than the fork's other verbs, see dx-wirelive.md).
- V, events output: `scenario-run FILE --events OUT` on the parent binary and the new binary, five scenarios (`p5a`, `p5b`, `p5a_seed4` of the sr-p5 proof, `mb-missile`, `x-dc-andariel`): `cmp` of the events files is equal for all five; the event digests of p5a and p5b equal the recorded ones in dx-fkline (`6e638655...`, `e49b1e9e...`). The combat lines in them are 15, 52, 13, 152 and 4. Five same-seed repeats of `mb-missile` on the new binary: one sha256 for all five (V).
- Not covered (U): the kinds miss, block, refuse and missile_hit do not occur in those five event files (the lines present are cast, hit, hurt, kill). Their hooks compile and the call is mechanically the old one, but no run shows their output. To close: a scenario with a hero hitting a blocking monster and a refused skill (not enough mana), run on both binaries, `cmp` the events.
- Not live: no game was run.

## Unmet or open

- AC2 is met on the evidence above with the two U caveats (kinds not exercised; golden reads at "no worse than parent", not green).
- No placement failure: the `strike.cpp` hooks compiled and ran at the first attempt, so no Opus consult is needed.
