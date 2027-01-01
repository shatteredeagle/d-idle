# GUI drill isolation

(Owner rule 2026-12-10, repeated in the private lab rules.) Real GUI windows on the worker host (a KDE Wayland desktop that belongs to the owner) must never open or be captured on the owner's session. An agent shell inherits `WAYLAND_DISPLAY`, so a toolkit started from it opens its window on the real desktop (happened once, about 3 minutes).

## Rules
- Run every GUI program through `tools/guirun.sh`. It starts its own Xvfb on a display number of at least 90 (through `tools/agentrun.sh`, so `tools/agentreap.sh` can stop it, TTL default 3600) and runs the command with a scrubbed environment: only `DISPLAY=:N`, a fresh private `XDG_RUNTIME_DIR`, no `WAYLAND_DISPLAY`, `XAUTHORITY` or session bus.
- Never screenshot the owner's desktop (no `spectacle`, `grim`, `import -window root` on `:0`, portal capture). Screenshots come from `tools/guirun.sh shot :N out.png`, which refuses any display it did not start (registry `~/.cache/guirun/displays`) and any number below 90.
- guirun refuses (exit 2) a display below :90 and any command line that names `:0`..`:89`, `wayland-*` or `WAYLAND_DISPLAY`.
- No `pkill`: guirun stops its Xvfb and command by process group on exit; check `tools/agentreap.sh --list`.

## Usage
    tools/guirun.sh [--display :N] [--size WxH] [--ttl SECS] -- cmd args...
    tools/guirun.sh -- sh -c 'cmd & sleep 3; tools/guirun.sh shot "$DISPLAY" /tmp/a.png'   # run, then shot from inside
    tools/guirun.sh shot :N out.png

The command's `DISPLAY` is visible inside, so a command can call `guirun.sh shot "$DISPLAY" out.png` itself (the env is scrubbed, the registry is not).

## Toolkit switches set by guirun
- GTK/Flutter-GTK/Gio-on-GTK: `GDK_BACKEND=x11`. Qt: `QT_QPA_PLATFORM=xcb`. SDL: `SDL_VIDEODRIVER=x11`. winit and Slint: `WINIT_UNIX_BACKEND=x11`, `SLINT_BACKEND=winit-software`. Also `LIBGL_ALWAYS_SOFTWARE=1`.
- Gio (Go): has no env switch; it picks Wayland when `WAYLAND_DISPLAY` is set and X11 otherwise, so the scrub is what makes it work (U: build with `-tags nowayland` if it still tries Wayland). Status of each toolkit: S/U, only the scrub and the test with fakes are verified (`tools/guirun_test.sh`); no real Xvfb run was made for this change.

## The lab Mac differs
ssh sessions on the Mac have no GUI session (no window server for them): do not use guirun there. Render headless to PNG (offscreen renderer or the toolkit's own screenshot call) and read the file.

## Rule snippet for the coordinator (AGENTS.private.md, not edited here)
> GUI programs on the worker host run ONLY through `tools/guirun.sh -- cmd...` (own Xvfb :90+, scrubbed env). Never start a GUI binary from a bare shell (it inherits `WAYLAND_DISPLAY` and opens on the owner's desktop), never screenshot the owner's desktop; use `tools/guirun.sh shot :N out.png`. See docs/process/gui-drill-isolation.md.
