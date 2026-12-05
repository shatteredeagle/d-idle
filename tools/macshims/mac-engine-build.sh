# Card macfleet. Builds SDL3, OpenAL Soft and the lab engine (d2d, GAME_ONLY, Release) from a git-archive tarball ~/lab-trial/mf-labsrc.tgz.
# FindOpenAL.cmake prefers a Homebrew prefix, so HOMEBREW_PREFIX points it at our own prefix. OpenAL 1.25.2 needs its -Werror=function-effects dropped for Xcode 27 clang.
# Measured on the M4 under load: engine build 114 s (-j4, nice 19).
set -eu
L=$HOME/lab-trial; D=$L/deps; P=$L/prefix; B=$L/build; mkdir -p $B
export PATH=$D/cmake/CMake.app/Contents/bin:$D:$PATH
export HOMEBREW_PREFIX=$P; J=${J:-4}; N="nice -n 19"
t() { echo "== $1 $(date +%H:%M:%S)"; }
cd $B
if [ ! -f $P/lib/cmake/SDL3/SDL3Config.cmake ]; then t sdl3; rm -rf sdl3-src; mkdir sdl3-src; tar xzf $D/sdl3.tgz -C sdl3-src --strip-components=1
 $N cmake -S sdl3-src -B sdl3-b -G Ninja -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX=$P -DSDL_TESTS=OFF -DSDL_EXAMPLES=OFF >sdl3-cfg.log 2>&1
 $N cmake --build sdl3-b -j$J >sdl3-build.log 2>&1; cmake --install sdl3-b >/dev/null; fi
if [ ! -f $P/lib/cmake/OpenAL/OpenALConfig.cmake ]; then t openal; rm -rf al-src; mkdir al-src; tar xzf $D/openal.tgz -C al-src --strip-components=1; grep -rl "Werror=function-effects" al-src --include=CMakeLists.txt --include=*.cmake | xargs sed -i "" "s/-Werror=function-effects//"
 $N cmake -S al-src -B al-b -G Ninja -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX=$P -DALSOFT_EXAMPLES=OFF -DALSOFT_UTILS=OFF -DALSOFT_TESTS=OFF -DCMAKE_CXX_FLAGS=-Wno-function-effects >al-cfg.log 2>&1
 $N cmake --build al-b -j$J >al-build.log 2>&1; cmake --install al-b >/dev/null; fi
t engine-src; rm -rf eng; mkdir eng; tar xzf $L/mf-labsrc.tgz -C eng
t engine-cfg
$N cmake -S eng -B eng-b -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_GAME_ONLY=ON -DD2D_BUILD_TESTS=OFF -DD2D_BUILD_TOOLS=OFF -DD2D_CCACHE=OFF -DCMAKE_PREFIX_PATH=$P >eng-cfg.log 2>&1 || { tail -25 eng-cfg.log; exit 3; }
t engine-build
s=$(date +%s); $N cmake --build eng-b -j$J --target d2d >eng-build.log 2>&1 || { tail -30 eng-build.log; exit 4; }
echo "engine build secs=$(( $(date +%s)-s ))"; ls -la eng-b/apps/d2d/d2d; file eng-b/apps/d2d/d2d | cut -c1-100; t done
