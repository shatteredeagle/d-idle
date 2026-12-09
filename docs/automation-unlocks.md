# Earned automation (ADR 0036, 0.1.6)

> status: current. Decision record: [ADR 0036](adr/0036-idle-vs-play-balance.md) item 5.

The packaged app starts every hero with the player's choices manual. Two automations are earned; both ship in the build and wait behind an unlock (owner decision 2026-12-09).

| Automation (id) | Knobs it lays | Hero unlock | Account unlock |
|---|---|---|---|
| Auto-equip (`auto_equip`) | `resource.gearDecisions` (1), `leveler.gearScore` (1) | Baal killed on Nightmare | the same feat on 3 heroes |
| Quest auto-start (`auto_quests`) | `quests.autoAll` (1), `quests.autoGapMin` (10), `quests.autoDayCap` (24) | Baal killed on Normal | the same feat on 3 heroes |

Points from the plan or the class default plan (`resource.pointsDecisions`), vault gold and the other "always automatic" items of ADR 0036 item 1 stay in the app preset. Once unlocked, each automation is a per-hero switch in Settings, Automation, default On.

## Where things live
- Catalog (data): `data/unlocks/automations.json`; engine `internal/automation`. N (3) is `account_heroes` there.
- Account ledger: `<data dir>/account-feats.jsonl`, one JSON line per hero and feat, append-only, written by the bot the first time it sees the feat (live quest words, and a scan of every `.d2s` in the save dir every 30 s). A deleted hero stays in the ledger. Hardcore heroes count like softcore ones (recorded with `hardcore: true` so the rule can change later).
- Per-hero switches: `<instance state dir>/automation.json` (the list of switched-off ids).
- Feat detection: `quest.BaalDead` (the Eve of Destruction word per difficulty) on save or memory evidence, never a proxy. U: not checked against a character that really killed Baal (docs/diffready.md names the same live check).
- Lab, Proving Ground and measured runs (`D2BOT_RUN`, `D2BOT_GEAR=bot`) never use the gate; they keep their own stand-in knobs (row `app.preset-fresh-andariel` lays the preset plus every unlock).
- `DIDLE_DEV=1` unlocks every automation for the process and writes nothing to the ledger.
- `release/features.json` marks the two features `unlock`; `effcfg --app` lists them as locked by default.
