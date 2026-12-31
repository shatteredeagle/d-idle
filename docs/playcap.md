# Play-time cap and the quest Start tap (ADR 0036 items 2 and 6)

> status: current (card playcap, 0.1.6). Decision: [ADR 0036](adr/0036-idle-vs-play-balance.md).

## What it does
- One clock, `internal/playcap`, counted from the player's last action. Value in data: `data/playcap/playcap.json` (`minutes`, shipped 30 since 2026-12-27 (owner; was 60), raised by feat steps, below; 0 turns the cap off). Runs ON in the packaged app (no dark knob).
- A player action is any answer-listener POST, PUT or DELETE the server accepted (status under 400): a quest Start, an equip, a vault tap, an order, the Resume route. Not counted: the onboarding checklist, the policy preview and a reveal acknowledgement (`internal/watch/playcapapi.go`, `playCapQuiet`). A quest the board starts by itself never calls the clock, so it does not reset it.
- Time under the player's own Pause is not counted; a gap between two ticks over 2 minutes (a suspended machine) adds only 2 minutes. The used time is stored in `<state>/playcap.json`, so a restart keeps it and closed time does not count.
- At the cap the runner (`internal/bot/playcap.go`, right after the player's pause step) waits for a safe moment, goes to town and idles like the board's Idle mode (town chores, no field work, stall watchdog quiet). A running quest is not touched: its record stays accepted and the board continues it after the next player action. The next action also clears the park.
- Dashboard: `GET /api/playcap` (`watch.playcap/1`: enabled, minutes, remainingSec, parked, parkedSince), `POST /api/playcap/resume` (the Resume button, counts as an action). Needs-you rows: `playcap:soon` (info, the last 10 minutes) and `playcap:parked` ("Parked: waiting for you", warn). The launcher's monitor pings a new warn row once (`needs-attention`); no new network. The Needs-you panel draws statements only (ADR 0034), so the row's Resume verb is carried in the API for a later button.
- A measured run (`D2BOT_RUN`) wires no cap and never parks.

## Quest Start tap default
`quests.autoAll` defaults to 0 (`internal/env/tuning_quests.go`, V by reading): the board starts a quest only on the player's Start tap or for a quest the player marked auto. The 0.1.6 app preset still laid `quests.autoAll` 1 (`internal/apppreset`); removing it is card appprog's.

## Not in this card
- "Grind zone X" as a free Order and between-quest "stay in the current safe zone": between quests the hero is in the board's Train mode (best zone for its level toward the pinned next quest). U: a stay-put mode is a follow-up.
- Raising the cap by unlocks or currency, the options switch, a Resume button in the Needs-you panel, farm routes.

## Feat steps (ADR 0046 item 4, card ladderplaycap)
- `data/playcap/playcap.json` `steps`: `{id, feat {kind, boss, difficulty}, minutes}`. Shipped: Andariel Normal 60, Duriel Normal 90, Mephisto Normal 120, Diablo Normal 150, Baal Normal 180, Baal Nightmare 360 (6 h), Baal Hell 480 (8 h, the ceiling). `playcap.Steps()` validates: ids unique, each step above the one before and above the base, at most 480, feats on difficulty 0 to 2.
- The cap of the hero in play is the highest step whose feat the hero holds, or the account holds (the same feat counting 3 heroes, hardcore 2; the grant rule of `docs/automation-unlocks.md`), else `minutes`. `cmd/d2bot` reads it from the account ledger (`account-feats.jsonl`) through `automation.Gate.HasFeat`; the clock rereads it at most every 30 s (`Cap.SetMinutesFn`), so a feat earned in play raises the limit within the minute. A raise never releases a parked hero; the player's action does. `minutes` 0 keeps the cap off whatever the steps say.
- The ledger keeps the step feats beside the automation catalog's (`Gate.ExtraFeats`). V: Baal on Hell has a kill word (the quest word per difficulty). U: Duriel, Mephisto and Diablo have no kill word read yet (`quest.BossQuest` knows only Andariel and Baal), so those three steps cannot be earned until a card adds the words; the data rows are there so the step table is complete.
- Lab and measured runs wire no cap (`D2BOT_RUN`), so no step applies to them.

