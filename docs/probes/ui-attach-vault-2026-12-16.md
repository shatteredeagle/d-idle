# Vault and Characters routes against a live d2bot (TASK-74628, run 2026-12-31)

Bot: managed d2bot with `--ladder --watch` on a d2d slot, hero Uiattach (Necromancer, throwaway, never a measured run, no memory writes). Viewer on loopback, token read from a 0600 file and never printed. Build `fa33565`, contract 1.7.

## What was checked (wire only)
| Check | Result | Tag |
|---|---|---|
| GET /api/config | 200, schema watch.config/1 | V (curl) |
| GET /api/vault | 200, schema watch.vault/1, mode on, exists false, total 0, capacity 0/400, equip and carry disabled with a reason sentence | V (curl) |
| GET /api/characters | 200, schema watch.characters/1, active Uiattach, 4 characters, caps.switch false ("needs the bot to run under its supervisor"), no engine block | V (curl) |
| GET /api/notify | 200, three events, all on (fresh store) | V (curl) |
| POST /api/notify needs-attention off, GET, POST on, GET | GET showed only needs-attention off; restored to all on | V (curl) |

The earlier 404 finding (ui-rc row 19) does not reproduce on a bot started with `--watch`: the first bot of this session had no watch server, and its answer port 404s on every watch route. The recorded 404 was probably the same cause (U: the old run's flags are not recorded).

## Not checked
- No UI window was opened: the lab Mac cannot reach the bot's loopback, and a private-display run on this box was not set up. The Vault and Characters sections rendering against this bot is U. The reply shapes above are the empty-vault and four-character cases, so what the UI shows for them stays covered by the fixture tests only.
- Bot restart persistence of the notify toggle (step 4 of the notifyui check): not run. U.
- Not an `--attach` bot (managed bot with a watch server), so the card's AC wording "attach-mode" is only partly met. U.
