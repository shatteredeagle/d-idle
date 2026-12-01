# Fork CI diagnosis, round 2 (2026-11-30)

Card: forkci2. Run: the fork's CI run on branch `didle/line-ci`, tip `aa6aeed0c` (V: job logs read through `gh api .../jobs/<id>/logs`, run still in progress when the three failures were read; the rest in the table below). Source cross-checked in the line-ci checkout and against the upstream CI run on its main (V: `gh run view`, upstream D2Vita and Android jobs green on `b6671c0e3`).

## Result per job

| Job | Result |
|---|---|
| Flatpak x86_64, Flatpak aarch64, Nintendo Switch | pass |
| Linux (GCC), macOS (Clang), macOS Intel (Clang) | pass |
| Android | FAIL, ours: `std::atomic_ref` (NDK libc++) |
| D2Vita (PS Vita), D2Vita (Win32) | FAIL, ours: `-Werror=conversion` narrowing |
| Windows (MSVC), Windows ARM64 (MSVC) | still in the Build step after about 55 minutes when polling stopped; result U (not seen) |
| AppImage, Names and includes | skipped (not triggered) |

## Failures

All three failures are compile errors in code that exists only on the fork line, not inherited from upstream CI (V: upstream main at `b6671c0e3` has neither `apps/d2d/devctl/debug_skills.cpp` nor `components/screenshot/framefeed.cpp`, and its Android and both D2Vita jobs pass). Class: ours.

### 1. D2Vita (PS Vita) and D2Vita (Win32): `-Werror=conversion` in `debug_skills.cpp:77`

```
apps/d2d/devctl/debug_skills.cpp:77:86: error: conversion from
'std::array<long long int, 30>::value_type' {aka 'long long int'} to 'long int'
may change value [-Werror=conversion]
   77 |   const long mana = world.fight.actor->character.stats.values[d2d::d2s::kMana] >> 8;
```

Stat values are `long long`; `long` is 32 bit on Vita (arm-vita-eabi) and on MinGW Win32 (LLP64/ILP32), so the narrowing warns, and the port builds use `-Werror`. Linux, macOS and Switch (LP64) do not see it. Added by the lab debug-verb commit (ours). Patch: use `auto` (V: the same file already uses `>> 8` into the format call at line 89 without a variable).

### 2. Android: `std::atomic_ref` missing in the NDK libc++ (`framefeed.cpp:120`)

```
components/screenshot/framefeed.cpp:120:14: error: no member named 'atomic_ref' in namespace 'std'
```

The NDK's libc++ has no `std::atomic_ref` (C++20 library feature not yet shipped there; V: the compiler says so, in the file the CMake line `screenshot STATIC screenshot.cpp framefeed.cpp` builds on every target). Class: ours (framefeed is a fork feature). Same risk on Apple Clang with older libc++, which is why the patch uses the compiler builtin on all targets; the file is guarded by `__unix__ || __APPLE__`, so it is Windows-safe (V: source). Android defines `__unix__`, so the code compiles there.

## Recommended patch (against `aa6aeed0c`; not applied, read-only job)

```diff
--- a/apps/d2d/devctl/debug_skills.cpp
+++ b/apps/d2d/devctl/debug_skills.cpp
@@ -77 +77 @@
-        const long mana = world.fight.actor->character.stats.values[d2d::d2s::kMana] >> 8;
+        const auto mana = world.fight.actor->character.stats.values[d2d::d2s::kMana] >> 8;
--- a/components/screenshot/framefeed.cpp
+++ b/components/screenshot/framefeed.cpp
@@ -118,3 +118,3 @@
     if constexpr (std::endian::native == std::endian::little) {
-        std::atomic_ref<std::uint64_t>(*reinterpret_cast<std::uint64_t*>(base_ + 24)).store(next, std::memory_order_release);
+        __atomic_store_n(reinterpret_cast<std::uint64_t*>(base_ + 24), next, __ATOMIC_RELEASE);
     } else {
```

`__atomic_store_n` is a GCC and Clang builtin and the file is already POSIX-only. If strict C++ is wanted instead, the existing big-endian branch (`std::atomic_thread_fence(release)` then plain `put64`) is the portable fallback; use it for all endians. U: neither variant was compiled here (read-only job; no push). Check: re-run the three jobs once pushed. (`sed -n 100,125p` of framefeed.cpp shows the context; the 64-bit store needs an 8-byte aligned `base_ + 24`, true for a page-aligned mmap base.)

## Jobs to consider disabling for the public line

- D2Vita (PS Vita) and D2Vita (Win32): not needed for a public D2d line unless the line ships those ports; they only build `d2d` with `-Werror` on 32-bit `long`. Keep after the one-line patch if the ports are wanted; otherwise drop the two matrix rows.
- Android: same, a port job; keep only if an APK is published.
- Windows MSVC and ARM64: slowest jobs (over 55 minutes cold); ARM64 is the first to drop if time or cost matters.
- AppImage and Names and includes are skipped here; leave as is.
