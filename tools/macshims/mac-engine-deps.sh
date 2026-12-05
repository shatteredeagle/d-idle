# Card macfleet. User-level toolchain download for a native macOS arm64 build of the lab engine (no Homebrew, no sudo):
# cmake (sha256 verified against the vendor file), ninja, SDL3 and OpenAL Soft sources (sha256 printed, not checked: no vendor checksum).
# Run on the mini; everything lands in ~/lab-trial. See docs/research/mac-lab-fleet-2026-12-04.md.
set -eu
L=$HOME/lab-trial; D=$L/deps; mkdir -p $D $L/prefix; cd $D
dl() { [ -s "$2" ] || curl -fsSL -o "$2" "$1"; }
dl https://github.com/Kitware/CMake/releases/download/v4.5.1/cmake-4.5.1-macos-universal.tar.gz cmake.tgz
dl https://github.com/Kitware/CMake/releases/download/v4.5.1/cmake-4.5.1-SHA-256.txt cmake.sha
grep "cmake-4.5.1-macos-universal.tar.gz" cmake.sha | awk '{print $1"  cmake.tgz"}' | shasum -a 256 -c -
dl https://github.com/ninja-build/ninja/releases/download/v1.13.2/ninja-mac.zip ninja.zip
dl https://github.com/libsdl-org/SDL/releases/download/release-3.4.20/SDL3-3.4.20.tar.gz sdl3.tgz
dl https://github.com/kcat/openal-soft/archive/refs/tags/1.25.2.tar.gz openal.tgz
[ -d cmake ] || { mkdir cmake; tar xzf cmake.tgz -C cmake --strip-components=1; }
[ -x ninja ] || unzip -oq ninja.zip
ls -la; shasum -a 256 sdl3.tgz openal.tgz ninja.zip
file ninja | cut -c1-60; ./cmake/CMake.app/Contents/bin/cmake --version | head -1
