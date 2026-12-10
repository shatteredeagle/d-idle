# Browser first-run setup (webwizard)

> status: current (card webwizard; user decision 2026-12-03, UX review I9 and I11). The terminal questions are the fallback, `didle --terminal`.

Code: `cmd/didlebundle/webwizard.go` (server), `webwizard.html` (the page, embedded), `main.go` (the hook), `wizard.go` (the terminal wizard). Tags: V verified offline by tests, U not run on a real machine.

## What happens
- A first run (no game folder or hero in `didle.json`) or `didle --setup` on a terminal starts a setup page on `127.0.0.1:<free port>` inside the launcher and opens the browser on it (V, `TestRunFirstRunWebSetup`). The dashboard cannot serve it: d2bot only starts after the settings exist.
- Steps: game folder (detected installs as a list, a typed path or .zip, skippable list; the common failure "not classic Diablo II" gets one plain sentence), hero name and class cards (names only), start. The answers are validated by the same helpers as the terminal wizard (`CheckGame`, `ValidName`, `LoadClasses`, `HasSave`) and saved with `SaveSettings`, so both ways write the same `didle.json` (V, same test reads it back).
- After saving, the launcher plans the start, tells the page the dashboard address (`Ready`), and the same tab follows to the dashboard once it answers (U live: the polling and redirect run in a browser only; the page was checked headless for layout).
- Access: not asked. It stays at its value (loopback on a first run). The page has a collapsed "advanced" section with the warning for tailscale or lan (V, `TestWebSetupAdvancedAccessIsKept`). The terminal wizard no longer asks it either; `--access` still sets it. A Settings entry inside the dashboard is not part of this card (web/ is another owner).
- `--terminal` asks in the console (the old path, `TestRunTerminalFlagKeepsTheConsoleQuestions`). A script or no terminal gets the old one-line "pass --game" sentence.

## Safety
Loopback listener only; the Host header must be the server's own address and an Origin, if sent, the same (DNS rebinding, cross-site posts); POST needs `application/json`; the page makes no outside request and the game folder is only read (a zip is unpacked into the data folder, as in the terminal). Not offered in the page: the vendor patch download (it stays `--offer-patch` in the terminal).
