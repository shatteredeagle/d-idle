# Optional code-graph helper

> status: optional read-only helper for lane sessions on the worker host (card codegraphdeploy). Numbers and tests: docs/research/codegraph-deploy-2026-12-21.md.

It answers "who calls X", "what implements Y", "who imports Z" and "what does this symbol touch" in one call (`codegraph_explore`, `codegraph_callers`, `codegraph_impact`). It misses string keys (knob names), struct-field reads, lane and layer edges (`tools/lanes` stays the authority) and calls inside test closures, so check a count with grep before you rely on it. Run `codegraph-d2 init -y --local-only` once per worktree (about 45 s, 330 MB, a few GB of RAM while it runs, nice 19; copying `.codegraph/` from another worktree and running `codegraph-d2 sync` is cheaper); never commit `.codegraph/` (it is gitignored). The `codegraph` entry in `.mcp.json` starts at the next session restart; credit-runner agents have no MCP and use grep.
