# macOS notifications as d.idle (2026-12-05)

> status: current. Card `macnotify`. Follows [mac-menubar-2026-12-05.md](mac-menubar-2026-12-05.md). Probe: [../probes/mac-notify-2026-12-05.md](../probes/mac-notify-2026-12-05.md).

## Cause

V (read, and seen in the Mac's `usernoted` log): `didle` showed macOS notices with `osascript -e 'display notification ...'`. macOS files those under `com.apple.ScriptEditor2`, so the banner carries Script Editor's icon and a click opens Script Editor.

## Design

- **Who posts.** The menu bar helper `d.idle-menubar` lives inside `d.idle.app`, so its bundle identifier is `app.didle.app` and the banner carries the app icon. It posts with `UNUserNotificationCenter`.
- **How a notice reaches it.** A spool folder: `didle` writes one small JSON file per notice (`{"title","body","time"}`, mode 0600, folder 0700) to `<data>/notices/`, through a temp name and a rename. The helper polls the folder once a second, deletes the file, and posts. Why not a socket or a distributed notification: a file needs no protocol, survives a helper that is not up yet, and is a temp folder in a test. The cost is up to one second of delay, which does not matter for a notice. The helper drops files older than 10 minutes; the writer removes files older than an hour.
- **Why no `--notify` command on the helper.** `didle` can write the file itself, so a second program that only does that adds nothing.
- **Which path `didle` takes** (`notice_spool.go`). The helper path comes from `<support>/menubar-path`, which the app's launcher already writes at every start (the same file the tray start uses; `DIDLE_MENUBAR` overrides it). The spool path is used when that helper exists and the tray is on (setting and `DIDLE_NO_TRAY`); a helper that is not running is started. Otherwise the old osascript call runs unchanged, with the text as argv and never inside the script. Switches, dedupe (6 h) and the burst limit are applied before either path.
- **Permission (updated after the first drills).** The helper activates itself, waits half a second, then asks; macOS shows the question as a banner with Allow and Don't Allow. The result is one line in `<data>/logs/didle.log` (`notifications: allowed`, `denied ...`, `not available (code N) ...`). Rule: a refusal while the stored state is still undecided (macOS said no before any question could be answered) falls back to osascript so alerts are not lost; a stored `denied` is respected silently. Limit found live: macOS 27 reports `denied` after the question was dismissed unanswered, so those two cases cannot be told apart then. The old text follows.
- **Permission (first design).** The helper asks macOS on the first notice. Allowed: it is posted. Denied: dropped silently, no osascript fallback. Not yet decided (the prompt could not show): the notice is dropped and the next one asks again.
- **Click.** The delegate runs `didle open`, which waits for the dashboard to answer before opening the page.
- **Files that change in the app:** `d.idle-menubar` (new code) and `didle` in the bundle. The launcher is unchanged. No Info.plist or entitlement change (notifications need none for a signed app).
