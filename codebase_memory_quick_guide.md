# Codebase Memory MCP Quick Guide

## What This Does

`codebase-memory-mcp` indexes a repo into a shared SQLite knowledge graph.

In your setup:

- All `ripm` worktrees share one DB
- All `pu` worktrees share one DB
- The current worktree is still used for reading files and snippets

Shared DBs:

- `~/.cache/codebase-memory-mcp/Users-joseph-hss_docker-ripm.db`
- `~/.cache/codebase-memory-mcp/Users-joseph-hss_docker-pu.db`

## One-Time Major Index

You only need one major index per repo family.

`ripm`:

```bash
cd /Users/joseph/hss_docker/ripm/develop && /Users/joseph/MCP/codebase-memory-mcp/bin/codebase-memory-mcp cli index_repository '{"repo_path":"/Users/joseph/hss_docker/ripm/develop","mode":"fast"}'
```

`pu`:

```bash
cd /Users/joseph/hss_docker/pu/develop && /Users/joseph/MCP/codebase-memory-mcp/bin/codebase-memory-mcp cli index_repository '{"repo_path":"/Users/joseph/hss_docker/pu/develop","mode":"fast"}'
```

After that, all worktrees for that repo share the same DB.

## Normal Claude Use

1. Open Claude inside a worktree, for example:

```bash
cd /Users/joseph/hss_docker/ripm/feature-sal-8725
```

2. Ask:

```text
Use codebase-memory to run index_status for the current project, then summarize the architecture with get_architecture using aspects ["languages","packages"].
```

Expected:

- `project` is the canonical shared name, like `Users-joseph-hss_docker-ripm`
- `db_path` is the shared DB
- `root_path` matches the worktree you opened Claude in
- Architecture output is real, not `1 node / 0 edges`

## Fast Sanity Check

From any worktree:

```bash
codebase-memory-mcp cli index_status
```

Or:

```bash
codebase-memory-mcp cli list_projects
```

## If `database is locked`

This usually means another Claude/editor session is already indexing the same repo.

Do this:

1. Stop opening multiple fresh full-index requests for the same repo.
2. Wait for the other indexing run to finish.
3. If needed, close the other Claude/editor session using `codebase-memory-mcp`.
4. Retry `index_status` first.

Expected behavior now:

- Read-style calls like `index_status` should usually still work
- A second concurrent index should fail with a clear "index already in progress" style message instead of a raw SQLite lock error

## If You Want To Rebuild From Scratch

Only do this when the shared DB is obviously bad or stale.

For `ripm`, close other Claude/editor sessions first, then rerun:

```bash
cd /Users/joseph/hss_docker/ripm/develop && /Users/joseph/MCP/codebase-memory-mcp/bin/codebase-memory-mcp cli index_repository '{"repo_path":"/Users/joseph/hss_docker/ripm/develop","mode":"fast"}'
```

For `pu`:

```bash
cd /Users/joseph/hss_docker/pu/develop && /Users/joseph/MCP/codebase-memory-mcp/bin/codebase-memory-mcp cli index_repository '{"repo_path":"/Users/joseph/hss_docker/pu/develop","mode":"fast"}'
```

## Current Known Good State

- RIPM shared DB exists and is populated
- PU shared DB exists and is populated
- Worktrees resolve to one canonical DB per repo
- Snippet/search file reads use the current worktree

## Handy Prompt

```text
Use codebase-memory to run index_status for the current project. Then use get_architecture with aspects ["languages","packages"]. Confirm the project name, db_path, and root_path before summarizing.
```
