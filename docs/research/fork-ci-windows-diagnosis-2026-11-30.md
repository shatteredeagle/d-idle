# Fork CI Windows diagnosis (2026-11-30)

Card: forkciwin (TASK-1426). Run 46539314970 (branch didle/line-ci, tip aa6aeed0c), read with `gh run view --log-failed`; sources read in the fork checkout at tip 46e28cb26 (round 2). Tags: V = read in the log or source, U = not seen.

## Result

- V: both Windows jobs (x64 MSVC and ARM64 MSVC) fail in the Build step on ONE error, the same file and lines on both:
  `tests/test_save_file.cpp(37)` `getpid` not found (C2039/C3861), `(42)(69)` `unsetenv`, `(62)(67)` `setenv`. No other FAILED line on either Windows job.
- V: the file is fork-only (header "didle lab patch (atomic save)"); it uses POSIX calls (`::getpid`, `::setenv`, `::unsetenv`) outside its `#ifndef _WIN32` block. Classification: OURS, not inherited, not environment.
- V: upstream psi29a/d2decomped `CI` on main, last push run 46540741556, is green in 57 min (this includes its Windows jobs; U which exact job names). So Windows MSVC itself builds; only our new test breaks it.
- V: round 2 (tip 46e28cb26) did not touch this file, so run 46547194077 will fail the same way (its Windows jobs were still running when this was written; U final result, re-check when done).
- V: the same pattern is already solved in the fork's `tests/test_userdir.cpp` (`_putenv_s` under `_WIN32`) and `tests/test_devctl.cpp` (`_getpid`). `tests/test_framefeed.cpp` uses `::getpid` too but returns D2D_TEST_SKIPPED before it on non-unix, so it is fine.

## Time (the 3 h cost)

- V: Windows (MSVC) Build step started 23:48:22 and ended 00:52:09 (about 64 min, 1596 ninja steps, `-k 0` so the whole tree compiled); the first FAILED line is at 00:47:26, so the failing object came at the very end. ARM64 failed at 00:36.
- V: the Test (Windows) step (`ctest --test-dir build -C RelWithDebInfo`, ci.yml line 401) never ran: Build failed. So the ctest suite is wired for Windows but its duration is unknown (U).
- V: ccache is configured (Set up ccache step, launcher on the compile line), so a green run warms the cache; the one-hour build is a cold cache. Cost is the build, not tests, as far as seen.

## Recommended patch (tests/test_save_file.cpp)

```diff
--- a/tests/test_save_file.cpp
+++ b/tests/test_save_file.cpp
@@
 #ifndef _WIN32
 #include <csignal>
 #include <sys/resource.h>
+#include <unistd.h>
+#else
+#include <process.h>
 #endif
@@
 namespace fs = std::filesystem;
 
+// POSIX setenv/unsetenv/getpid do not exist on MSVC (same shim as test_userdir.cpp).
+static void set_env(const char* name, const char* value) {
+#ifdef _WIN32
+    (void)::_putenv_s(name, value);   // empty value removes the variable
+#else
+    if (*value) (void)::setenv(name, value, 1);
+    else (void)::unsetenv(name);
+#endif
+}
+static int process_id() {
+#ifdef _WIN32
+    return ::_getpid();
+#else
+    return ::getpid();
+#endif
+}
+
@@
-    const auto dir = fs::temp_directory_path() / ("d2d_save_file_" + std::to_string(::getpid()));
+    const auto dir = fs::temp_directory_path() / ("d2d_save_file_" + std::to_string(process_id()));
@@
-    ::unsetenv("D2D_SAVE_FAIL_AFTER");
+    set_env("D2D_SAVE_FAIL_AFTER", "");
@@
-        ::setenv("D2D_SAVE_FAIL_AFTER", limit, 1);
+        set_env("D2D_SAVE_FAIL_AFTER", limit);
@@
-    ::setenv("D2D_SAVE_FAIL_AFTER", "junk", 1);   // not a number: off
+    set_env("D2D_SAVE_FAIL_AFTER", "junk");   // not a number: off
@@
-    ::unsetenv("D2D_SAVE_FAIL_AFTER");
+    set_env("D2D_SAVE_FAIL_AFTER", "");
```

Caveat (U): the library's getenv of D2D_SAVE_FAIL_AFTER must read the same CRT environment as `_putenv_s` writes; `std::getenv` does. Also check `write_file_atomic` itself on Windows (rename over an existing file, errno 28 text from the hook): it compiled, but the test asserts `errno 28` and file replacement semantics (U until a Windows run reaches ctest). If rename-over fails on Windows, the test will fail after this fix; the fix then belongs in save_file.cpp (use `std::filesystem::rename`, which replaces on Windows).

## Next

1. Apply the patch on the fork line branch, push, let the Windows jobs run (about 1 h cold).
2. Expect a possible second round at ctest: unknown until Build passes.
3. Do not rerun the old run; round 2 will fail identically.
