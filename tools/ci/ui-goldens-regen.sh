#!/bin/bash
# Regenerate (or just check) the Linux UI goldens inside the CI image. Box-made Linux goldens are not valid:
# docs/ui-linux-build.md. Needs docker on the host (run it on a worker host: `labrun <worker host> -- tools/ci/ui-goldens-regen.sh ...`).
#   tools/ci/ui-goldens-regen.sh [--check] [test/foo_golden_test.dart ...]   (default: every ui/test/*golden*_test.dart)
# --check runs GOLDEN_STRICT=1 flutter test without --update-goldens (what the CI ui job does) and writes nothing.
# Otherwise it runs --update-goldens and copies back only ui/test/goldens/linux (the repo is mounted read-only).
# UI_GOLDENS_IMAGE overrides the image (default debian:13, the image the committed goldens were made in, card goldenslinux).
set -eu
cd "$(dirname "$0")/../.."
image=${UI_GOLDENS_IMAGE:-debian:13}
mode=update
[ "${1:-}" = --check ] && { mode=check; shift; }
tests=("$@")
if [ ${#tests[@]} -eq 0 ]; then
	for f in ui/test/*golden*_test.dart; do tests+=("test/$(basename "$f")"); done
fi
command -v docker >/dev/null || { echo "no docker on this host; run through labrun on a worker host" >&2; exit 2; }
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
# Flutter pin from ui/.flutter-version, exactly as the ui job clones it; packages as in the didle-release ui-linux job.
docker run --rm -e MODE=$mode -e GOLDEN_STRICT=1 -e TESTS="${tests[*]}" -v "$PWD":/src:ro -v "$out":/out "$image" bash -ec '
	apt-get update -qq
	DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends ca-certificates git curl unzip xz-utils python3 build-essential clang cmake ninja-build pkg-config libgtk-3-dev libmpv-dev >/dev/null
	git config --global --add safe.directory "*"
	git clone -q --depth 1 -b "$(tr -d "[:space:]" < /src/ui/.flutter-version)" https://github.com/flutter/flutter /opt/flutter
	export PATH=/opt/flutter/bin:$PATH CI=true
	cp -a /src/ui /work && cd /work
	flutter config --no-analytics >/dev/null
	flutter pub get --enforce-lockfile >/dev/null
	if [ "$MODE" = check ]; then flutter test $TESTS; exit; fi
	flutter test --update-goldens $TESTS
	flutter test $TESTS
	mkdir -p /out && cp -a test/goldens/linux/. /out/
'
[ $mode = check ] && exit 0
cp -a "$out"/. ui/test/goldens/linux/
git status --short ui/test/goldens/linux
