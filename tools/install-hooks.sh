#!/usr/bin/env bash
# Install the d2lod-bot git hooks into THIS worktree's repository (shared by all worktrees of the clone):
#   pre-commit  runs tools/precommit-cards.sh --staged (card checks, ownscheck, leakcheck on the index; about 5 s)
# Skip once: SKIP_CARD_CHECKS=1 git commit ... . Remove: tools/install-hooks.sh --remove. Idempotent; never overwrites a foreign hook.
set -eu
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
hooks=$(git rev-parse --git-common-dir)/hooks
mark="# d2lod-bot hook (tools/install-hooks.sh)"
h=$hooks/pre-commit
if [ "${1:-}" = "--remove" ]; then
	if [ -f "$h" ] && grep -q "$mark" "$h"; then rm "$h"; echo "removed $h"; else echo "no d2lod-bot pre-commit hook"; fi
	exit 0
fi
mkdir -p "$hooks"
if [ -f "$h" ] && ! grep -q "$mark" "$h"; then echo "$h exists and is not ours; not touching it" >&2; exit 1; fi
cat >"$h" <<HOOK
#!/usr/bin/env bash
$mark
root=\$(git rev-parse --show-toplevel)
[ -x "\$root/tools/precommit-cards.sh" ] || exit 0
exec "\$root/tools/precommit-cards.sh" --staged
HOOK
chmod +x "$h"
echo "installed $h"
