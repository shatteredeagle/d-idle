One licence file per library the bundle ships, plus GPL-3.0.txt. Every file in this folder is copied into the bundle's licenses/ folder; this note is removed by the workflow. Tags: V verified, S secondary, U unverified. docs/standalone-licences.md has the source of each file.

GPL-3.0.txt               d2d, didle, d2bot, d2dview (V, whole repo)
SDL3.txt                  libSDL3 / SDL3.dll (zlib licence; V text from the sdl3 3.4.20 package)
zlib.txt                  libz.so.1 / libz.dll (V text; U which zlib build the Windows libz.dll is)
bzip2.txt                 libbz2.so.1.0 / bz2.dll (V text from the bzip2 1.0.8 package)
OpenAL-LGPL-2.0.txt       libopenal.so.1 / OpenAL32.dll (U: stock LGPL-2.0 text; no OpenAL Soft source or COPYING was available locally, replace with the shipped version's COPYING)
FFmpeg-LGPL-2.1.txt       avformat/avcodec/avutil/swscale/swresample DLLs (V text from the fetched source; U whether Linux d2d links FFmpeg statically)
StormLib-MIT.txt          StormLib.dll (V text; U whether the Linux d2d links it statically)
CLI11-BSD-3-Clause.txt    CLI11 2.6.2, header-only, built into d2d (V text; U that it is in the shipped binary)
Go-BSD-3-Clause.txt       Go runtime inside didle, d2bot, d2dview (V)
sentry-native-MIT.txt     U: only if the fork release build sets D2D_SENTRY=ON (default OFF)
crashpad-Apache-2.0.txt   U: same condition as sentry-native
(none)                    msvcp140/vcruntime140(_1).dll: Microsoft redistributable, no licence text available locally (U)
