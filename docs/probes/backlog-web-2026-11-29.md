# Backlog.md web board on the NAS: back online (2026-11-29)

> status: current. Design and deploy steps: `docs/process/backlog-board-nas.md` (deployed 2026-11-05). Tags: V verified (how), S secondary, U unverified.

## Request
Make the Backlog.md web page (`backlog browser`: board, milestones, dashboard) reachable on the LAN, read-only, tracking main.

## Finding
The board already existed: the NAS template `backlog-board` (image `backlog-board:1.55.3`, built on the NAS from `deploy/backlog-board/`), its own br0 address, a DNS name for that address (the board hostname), and an NPM host behind Authelia. No new container was needed, and building a second one would have duplicated it.

It had been down since 2026-11-21: the NAS rebooted then, and `backlog-board` was not on the NAS's Docker autostart list, so it stayed stopped (V: `docker inspect` FinishedAt 2026-11-21, exit 0 after SIGTERM; `uptime -s` of the NAS a few minutes later; the autostart file had no `backlog-board` line).

## Done
- Checked the board's br0 address was still free (no running container on it; only the board's own template names it). V.
- `docker start backlog-board`; healthy within the first poll. V: `docker inspect` health status.
- Added `backlog-board` to the NAS Docker autostart list (`/var/lib/docker/unraid-autostart`, the file the Docker tab's autostart toggle writes), so it shows as autostart ON in the UI and survives the next reboot. V: the line is in the file. U: not yet seen through a real reboot.
- No other container was started, stopped or changed.

## Verification (from the dev box, 2026-11-29)
- `GET /` 200, `GET /api/tasks` 200 (1218 tasks: Done 1057, Proposed 77, Deferred 54, In Progress 30), `GET /api/milestones` 200, `GET /api/statuses` 200. V: curl against the board hostname on port 6420.
- Mirror head = main head (`b8433809f`). V: `git rev-parse` in the mirror and `git ls-remote` of the public repo.
- `POST /api/tasks` returns 403 (nginx edge). V.
- The HTTPS name answers 302 to the Authelia login. V. The page behind the login was not opened (needs the user's login; U).

## Known gap: one task card is skipped
main has 1219 task files; the board shows 1218. Backlog.md 1.55.3 rejects `TASK-393` (cut011) because its front matter has the key `result:` twice ("duplicated mapping key", V: board log). That card's owner should delete one of the two `result:` lines; `tools/backlog/check.py` does not catch duplicate keys today (S: it passed on main with this file). Earlier logs also named TASK-185, TASK-424 and TASK-597; those parse on current main (V: not in the log since the restart).

## Update the Backlog.md version
As in `docs/process/backlog-board-nas.md`: bump `BACKLOG_VERSION` and `BACKLOG_SHA256` in `deploy/backlog-board/Dockerfile` and the image tag in `my-backlog-board.xml` and `deploy.sh`, merge, run `deploy.sh` (builds on the NAS, then `tpl-apply.sh`). Keep the version equal to the `backlog --version` the repo uses (1.55.3 today).
