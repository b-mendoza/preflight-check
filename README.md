# preflight-check

This repository holds reusable project tooling. It has no application code yet.

- Agent guides: [AGENTS.md](AGENTS.md) and [docs/agent/](docs/agent/).
- Go lint layer: [cli/](cli/). Run `go -C cli tool task lint` and `go -C cli tool task test`.
- TypeScript lint layer: [frontend/](frontend/). Run `pnpm --dir frontend lint` and `pnpm --dir frontend test`.
- Git hooks: run `bash scripts/setup-worktree.sh` one time.
