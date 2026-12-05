# Prior art sweep: monthly checklist and row rules

> status: current (card `priorartaudit`, TASK-2000; the recurring run is card `priorartprocess`, TASK-2001). Origin: owner request 2026-12-05 after Kolbot's predecessor SoloLeveling sat in two surveys as a metadata row and nobody read its scripts.

The source of truth is `docs/research/priorart/REGISTER.md`. A bot, tool, guide or write-up that is not in it does not count as known; a row that is in it counts as known only to the depth its read column says.

## Row rules

1. Every external bot, tool, library, decompilation, guide, wiki, forum thread or write-up the project notes gets a register row the same day (survey authors add their rows through the sweep card).
2. Read status: V deep read of source or guide with file and line (or URL fetched); S skimmed README or snippet; M metadata only; N only named. Only V closes a row.
3. A row is not closed until the real scripts were read. A README, a star count or a table row is not a read. A High relevance row at M or N is flagged MISSED; at S it is "thin".
4. A survey (a doc whose table lists rows it did not read) must say in its own text which rows are M or N, and the owner of the sweep card adds them to the register with the right status. No survey may call a row "reviewed" for a metadata line.
5. Relevance is High for anything on leveling, combat, gating, town, items, respec or boss logic of a 1.14d offline hero. When a bot repo is High, its per-class scripts, boss scripts, build files and gear scoring are separate sub rows so a partial read stays visible.
6. Each deep read produces one note under `docs/research/priorart/<slug>.md` with the V, S, U tags, the questions answered, the questions left, and the register row changes it proposes. Reading cards never edit the register; the sweep card does, once per sweep.
7. Licence handling: kolbot family without a licence is all rights reserved; GPL material stays out of the Go tree; decompiled game code stays out of notes (`docs/process/gamecode-guard.md`). Paraphrase, cite file and line.
8. Online play: nothing here touches Battle.net, and bot evasion code is not read for reuse.

## Monthly sweep (first week of each month)

Time box: one agent, about 60 to 90 minutes, one note `docs/research/priorart/sweep-YYYY-MM.md`.

### 1. Refresh the register

- `gh api repos/<owner>/<repo> --jq '.pushed_at,.archived,.stargazers_count'` for every GitHub row that is High or Medium. Update last activity. Flag rows with a push since the last sweep: a changed repo is re-read only for the files the reading note names.
- Check rows that were 404 or archived for a mirror.

### 2. Search for new rows

Search terms (GitHub `gh search repos`, topic pages, and the web):
- diablo 2, diablo2, d2lod, "lord of destruction", 1.14d, 1.14, kolbot, d2bs, d2bsng, d2nt, d2gs, pvpgn, "diablo 2 bot", "diablo 2 leveling", "diablo 2 autoplay", "diablo 2 ai", "diablo ii agent", "d2 solo leveling", "d2 clientless", "d2 map api", "d2 save editor", "d2 drop simulator", "d2 damage calculator".
- GitHub topics: `diablo2`, `diablo-2`, `diablo-ii`, `d2bs`, `kolbot`, `d2r`.
- Org and user pages of authors already in the register (blizzhackers, theBGuy, jaenster, ResurrectedTrader, ThePhrozenKeep, psi29a).

Sources:
- GitHub (repos, issues, discussions, releases of the register's High rows).
- Reddit through the Arctic Shift API only (owner rule: Reddit is blocked everywhere else; read threads with curl to the Arctic Shift API, never Redlib, a browser or an MCP). Subreddits r/diablo2, r/D2R, r/diablo; queries on bots, leveling, Andariel, build guides, "1.14d", "single player".
- Phrozen Keep (forum and knowledge base; headless browser on the worker host if curl is blocked).
- Maxroll D2 guides and resources (headless browser on the worker host).
- Blizzard Arreat Summit archive (Wayback and the hiveworkshop mirror).
- Blizzhackers forum.
- YouTube video descriptions only (no transcripts as a source of facts): look for linked repos and guides.

### 3. Classify and read

- Add every new item as a row with the five fields: kind, licence, last activity, relevance, the one question it could answer.
- Take the High rows still at M, N or S and write a To Do card for each (hand-written from the template of TASK-1623; the id range is the coordinator's; check collisions with `grep -rl` on origin/main and agent branches).
- Read the top three High rows from the queue yourself only if the sweep note has time left; the rest go to cards.

### 4. Close the sweep

- Update the read, owner and card columns of the register; regenerate the counts line.
- Rewrite `reading-queue-YYYY-MM-DD.md` for the open High and Medium rows, ordered by the current problems named in `docs/plan/STATUS.md` and the owner's latest brief.
- Say in the note: what was searched, what was not reachable (login walls, blocked hosts), counts by read status before and after, and the number of High rows at M or N (target 0).

## Gaps to keep visible

- Reddit and Phrozen Keep are the two big unread community sources; until the first sweep reads them the register rows P003 and P026 stay N.
- Median XL and Project Diablo 2 are mods with other rules: rows only when a source documents a mechanic that is also in 1.14d.
- Chinese-language and Gitee sources, d2jsp and MPGH: login or language walls; list them as N with a reason.
