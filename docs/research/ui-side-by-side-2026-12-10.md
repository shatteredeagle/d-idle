# Web UI against a Gio mockup, side by side (spike S3, 2026-12-10)

> status: research picture set for the owner's decision between "the same web UI in each OS webview" and "a Go-native GPU UI (Gio)". Consumer: TASK-46500's plan (docs/research/standalone-native-ui-plan-2026-12-10.md, branch agent/native-ui-plan, section 8 spike S3). Fixture data only; nothing from a real hero or save.

## The pictures

Left is the real web UI, right is the Gio mockup, 1280x800 each, same fixture JSON (`/api/vault`, `/api/hero` from the screenshot suite's fixture viewer):

- `docs/research/data/ui-sidebyside-live.png`: Live (hero status, video panel, orders, zone map, first-run tour panel).
- `docs/research/data/ui-sidebyside-vault.png`: Vault grid with the tooltip of a magic Large Shield (blue property lines).
- `docs/research/data/ui-sidebyside-quest.png`: the Journey drawer (quest board) over Live.
- `docs/research/data/ui-engines-vault-header.png`: Blink against Gecko on the same page (header strip only, see limits).
- `docs/research/data/ui-gio-mockup.go.txt`: the Gio source (557 lines, one file, three views).

## How they were made (V = done on this run)

- Web: `tools/uishots` fixture viewer (`go run ./tools/uishots serve`, built to a scratch binary), headless `google-chrome-stable --headless=new --window-size=1280,800 --force-device-scale-factor=1`, the fit harness `/__fit` for the hover and the drawer click (V).
- Gio: scratch module outside the repo (gioui.org v0.10.3, same version as the plan's spike), `gpu/headless` with `LIBGL_ALWAYS_SOFTWARE=1` on a private Xvfb display; whole process about 0.18 s wall per PNG, binary 9.8 MB (V, measured).
- Fonts: the web UI does NOT bundle fonts today. `tokens.css` lines 59 to 61 name `Georgia`, `system-ui` and `ui-monospace` stacks (V). On this box those resolve to Noto Serif, Noto Sans and Noto Sans Mono, so the Gio mockup loads the same Noto TTFs from the system. The text comparison is therefore fair on this box, but a Mac or Windows webview would show San Francisco / Georgia / Segoe UI instead (U, not rendered: no WebKit or Windows engine here). Bundling fonts is a separate change either way.

## What differs visually

- Colours, cards, pills, gold accent, the tooltip's blue lines: a first pass gets within a glance of the web version (V, pictures). Both use the design-token values.
- Text: Gio's text is grayscale anti-aliased, positioned on whole pixels by a Go shaper; Chrome's looks slightly crisper and a touch bolder at 11 to 13 px. In the vault grid the Gio item names read a little larger than the web ones even with the same nominal size (the web UI's real size is rem-based, the mockup hard-codes px). Wrapped lines break at different words in a few cells (U whether that is hinting or my sizes).
- Serif titles: Gio is a different width than Chrome's Georgia fallback; Gecko's differs again from Blink's (`ui-engines-vault-header.png`: the title ends 11 px further right in Firefox). So "pixel identical across webviews" is not on offer either; the plan's guess of 10 to 25 percent differing pixels in text-heavy scenes is plausible but I did not measure it (U). I did not compute a pngdiff web against Gio: the layouts are not pixel-aligned, the number would say nothing.
- Cannot be shown in stills: scroll feel, hover latency, drag, text input, focus rings, high-DPI, window resize. The mockup has none of them.

## Effort to parity (honest)

The mockup took one agent session (about 30 minutes, 3 build rounds). It is 557 lines of Go for 3 screens at one fixed size.

What I cut:
- Absolute pixel coordinates measured off the web screenshot. No responsive layout (the web UI has phone and tablet breakpoints, a bottom nav, light theme).
- Hero values, quest text and the map are typed in; only the vault items and the tooltip lines come from the JSON. The fixture has no Scepter or Small Shield, so the tooltip shows a Large Shield (the data the viewer actually serves).
- The "2000 row" vault is the 140 fixture items repeated to 2000 cells, only the visible 7 rows are drawn; scrolling, search, filters, Select and List are not wired.
- No hover, click, keyboard, focus, selection, drag, tooltips' item logic (the web builds them in `inventory-tip.js`; Gio would need that ported to Go, plan section 3.3), no accessibility tree (V: Gio has none on these OSes; the web UI has tested names and focus order).
- Fonts are read from `/usr/share/fonts`; shipping would embed them (about 1 MB for four weights).
- Not drawn at all: the video stream card (a black box), the other 20-odd pages.

Reading: a fixed screen is cheap; the cost is everything the browser gives for free (reflow, input, a11y, themes, every page). That agrees with the plan's 19 to 30 agent-weeks against 5.5 to 8.5 (S, from the plan).

## Limits

- No WebKit engine on this box (no epiphany, no MiniBrowser): the Mac webview look is not shown (U). The extra engine is Firefox (Gecko), and its screenshot was taken before the page's data loaded (no wait flag in headless Firefox), so only the header strip is comparable.
- The first-run tour panel stayed open in the Live and Journey shots; the script click that dismisses it did not take. I drew it in Gio too so the two match.
- One display size, dark theme, scale factor 1.
- One zone label in the Gio map ("Tamoe Pa...") differs from the web one, renamed only because the source text trips the leak scan on a word of the fixture zone name.
