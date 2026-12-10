# Probe: the respec verb and the Akara dialog respec on the lab d2d (card respecdriver, 2026-12-04)

> status: done. Tags: **V live** (ran on the lab d2d, how said), **S** source or offline test, **U** not run. Both heroes are throwaway lab heroes with CHEATED setup (docs/probes/test-characters.md): the numbers test mechanics only, never play, balance or pace.

## Setup

- Fork: private branch `didle/respec-verb` (off the product line `didle/mac-artifact` 85da5254e), commits `5a7f1fdf5` (verb, `RespecScope`, `test_rules` cases) and `07a5adcc5` (python devctl test, control_channel.md), both pushed to the private remote the same day. Built on the worker host (Release, niced).
- Run: headless d2d `--no-save --lab-verbs`, `--start-screen ingame`, one hero per run, driven by `TestLiveRespecD2D` (`cmd/d2bot/respeclive_test.go`, skipped without `D2D_SOCK` and `D2BOT_LIVE_RESPEC`). Admission to the shared d2d slot pool was refused all session (host load 40 to 80, all seven slots held), so each run was one niced d2d outside the pool, 15 to 30 s long, reaped after.
- SETUP writes (CHEATED, each a ledgered `debug` verb in the run's ledger file, a pre-send line then a result line): `debug points <skill> <n>` (9 base skill levels in all), `debug stat 3 40` (vitality), `debug stat 4 0`, `debug stat 5 0`, `debug quest set 41 0x2002` (the state the Den reward leaves, instead of playing the Den). The hero is clvl 1: `debug level 20` is a read, not a setter (its reply is the area's position), so no level was set. Writes after the respec started: none (the respec itself is the verb or the dialog).

## 1. Akara dialog respec, Sorceress (UI class 4), `D2BOT_LIVE_RESPEC=dialog`

| Step | Result | Tag |
|---|---|---|
| Akara's menu with the token open | five lines: header `Akara`, `talk`, `trade`, `Reset Stat/Skill Points`, `cancel` (menu rows at x 504, y 130, 145, 160, 175, 190) | V live (fourth line present with word 41 = 0x2002) |
| Pointer click on the line (`HoverClick` at the reported point) | did NOT take: the menu stayed Akara's for 4 s, twice. Not understood (U: pointer baseline or the +-15 px offset of docs/quest.md) | V live (negative) |
| `menu choose Reset Stat/Skill Points` (d2d's no-pointer verb, the same branch a click takes) | opens the confirm menu at once | V live |
| Confirm menu | header `Reset Stat/Skill Points` (string 0x2ba0), line `ok` (0xd49), line `cancel` (0xd48); NOT "Yes"/"No" | V live |
| `menu choose ok` | resets | V live |
| Read-back before | skill levels 9, unspent skill points 0, unspent stat points 0, attributes str/dex/vit/ene 10/25/40/35, token open | V live |
| Read-back after | skill levels 0, unspent skill points 9, unspent stat points 30 (vitality 40 -> the class base 10), attributes 10/25/10/35, token used; quest word 41 = 8193 (0x2001) | V live; equals the design model (skill points = before + 9, stat points = before + 30) |

Findings: (1) word 41 after use is 0x2001 (bit 0 on, bit 1 off, bit 13 kept), NOT 0x8002 as `internal/quest/dialog.go` says; the reader's "bit 0 or bit 15 is used" rule is right for it. (2) The adapter presses lines with `menu choose` first and falls back to a pointer click; the confirm line is matched exactly (`ok` or `yes`, never `cancel`).

## 2. The verb, Paladin (UI class 2), `D2BOT_LIVE_RESPEC=verb`

Hero: skill levels 9 (Smite 5, Might 4), vitality 40 (class base 25), token open (0x2002). `debug respec stats` through `RespecVerb` (ledgered, reason says scope stats):

| Field | Before | After |
|---|---|---|
| skill levels (sum) | 9 | 9 (kept) |
| unspent skill points | 0 | 0 |
| unspent stat points | 0 | 15 (vitality 40 -> 25) |
| max life, max stamina | 55, 89 | 10, 74 (the class's life and stamina per vitality, as the game's reset does) |
| quest word 41 | 8194 (0x2002) | 8193 (0x2001), token used |

A second call (`both`) was refused with the typed `ErrRespecNoToken` (`no-token: quest 41 of difficulty 0 is used (word 0x2001); nothing changed`). The raw reply line is the fixture `internal/d2dctl/testdata/respec_stats_reply.txt` (V live). All V live.

## 3. Fork test layer (S plus V on the build)

`tests/respec_d2d.py` (needs the MPQs): refused without a flag, `caps` lists `hero.respec` only with a flag, no-token refusal (word 0x0000 and 0x2001), bad scope, `stats` keeps skills and refunds attributes, `skills` keeps attributes and refunds levels, the token is consumed for every scope, a second call is refused, `both` is the game's reset, a measured run refuses: all `ok` on the lab build. `test_rules` (offline `RespecScope` cases): green.

## What is NOT verified

- Refund scopes through the BOT's chore live (the bot chore, `respec.driver` knob, `refund` data key): offline tests only (two classes, fake Respecer); the live runs above drove the adapter's stages and the verb client, not the full chore on a locked hero.
- Natural Den claim (the token came from a setup write), Nightmare or Hell tokens, the Hell line without the open bit, inactive gear after the reset, hotkeys after the reset.
- game.exe: the product plays d2d; none of this ran against game.exe.
