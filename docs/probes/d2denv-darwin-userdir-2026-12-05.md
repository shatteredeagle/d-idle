# d2denv darwin D2D_USER_DIR regression (2026-12-05)

Cause (V, read from the code): card maclab made `d2denv.Proc.Start` and `d2dinput` lifecycle append
`D2D_USER_DIR=<home>/config/d2d` on darwin after `os.Environ()`. Go keeps the last duplicate, so it overrode the
`D2D_USER_DIR=<data>` that `cmd/didlebundle` (plan.go) passes via d2bot. The bundled d2d then looked in the wrong dir:
`Characters: 0`, d2bot exits every 90 s (probe docs/probes/mac-app-build4-2026-12-05.md, agent macbuild4; U here, branch not read).

Fix: `d2dinput.UserDirEnv(goos, configDir, env)` returns nil when env already has `D2D_USER_DIR=`; lab slots with none keep the
per-instance dir. Tests: `internal/d2dinput/userdir_test.go`, `internal/d2denv/userdir_test.go` (caller wins on every GOOS).
Other `D2D_USER_DIR` setters: only `cmd/didlebundle/plan.go` (the intended caller).
Not verified live: re-run the macbuild4 drill with a fresh bot.
