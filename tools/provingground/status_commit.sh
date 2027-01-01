#!/bin/bash
# Regenerate docs/process/proving-ground-status.md from the ledger (status_doc.sh) and commit it when it changed.
# Meant for a disposable checkout of origin/main (the ledger-pull job of the ops repo makes one); never hand-edit the page.
#   status_commit.sh LEDGER.jsonl [PAGE.json]
# Commits to the current branch of this checkout. Nothing is pushed unless PG_STATUS_PUSH names a refspec target, for
# example PG_STATUS_PUSH=origin:HEAD:refs/heads/bot/pg-status (remote:refspec); main itself is integrated by the merge queue.
# Idempotent: the page is deterministic (no clock), so an unchanged ledger makes no commit. Exit 0 both ways.
# Env: everything status_doc.sh takes, PG_STATUS_GIT_NAME/PG_STATUS_GIT_EMAIL (default "pg status bot").
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo"
[ $# -ge 1 ] || { echo "usage: status_commit.sh LEDGER.jsonl [PAGE.json]" >&2; exit 2; }
doc=docs/process/proving-ground-status.md
"$here/status_doc.sh" "$@"
if [ -z "$(git status --porcelain -- "$doc")" ]; then echo "status_commit: $doc unchanged, no commit"; exit 0; fi
newest=$(grep -m1 '^Newest run in this view: ' "$doc" | sed 's/^Newest run in this view: \([0-9-]*\).*/\1/')
git add -- "$doc"
git -c "user.name=${PG_STATUS_GIT_NAME:-pg status bot}" -c "user.email=${PG_STATUS_GIT_EMAIL:-noreply@invalid}" \
	commit -q -m "pgstatus: regenerate the Proving Ground status page (newest ledger run ${newest:-unknown})" -- "$doc"
echo "status_commit: committed $(git rev-parse --short HEAD)"
if [ -n "${PG_STATUS_PUSH:-}" ]; then git push -q "${PG_STATUS_PUSH%%:*}" "${PG_STATUS_PUSH#*:}"; echo "status_commit: pushed to ${PG_STATUS_PUSH}"; fi
