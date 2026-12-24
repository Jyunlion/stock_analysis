@AGENTS.md

## Claude Code

- `AGENTS.md` (imported above) is the source of truth. Put shared rules there, not here.
- Only Claude-specific notes belong in this file (e.g. hooks, MCP servers, subagent usage).
- Skills live in `.agents/skills/` and are linked (copied on Windows) into `.claude/skills/`; edit them only under `.agents/skills/`. The kit owns `wf-*` and `frontend-design` and overwrites them on update, so put project-specific skills under other names.
