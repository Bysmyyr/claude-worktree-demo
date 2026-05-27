# playground

A tiny Go package used to demo an agentic worktree-driven development workflow.

## Run tests

```bash
go test ./...
```

## Workflow

This repo is paired with a Claude Code workflow that:

1. Reads a GitHub Issue from this repo.
2. Creates a fresh git worktree off `origin/main`.
3. Implements the change, running tests after every edit.
4. Self-reviews in a loop using a sub-agent until the diff is clean.
5. Pushes the branch and opens a draft PR with `Closes #N`.
6. Watches CI until it goes green.

The workflow lives one level up, in `../CLAUDE.md` and `../.claude/skills/`.

The package is deliberately small and has at least one seeded bug — see the open issues for details.
