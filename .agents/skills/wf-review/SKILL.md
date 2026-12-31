---
name: wf-review
description: Self-review the current diff for bugs, security issues, missing tests, UX gaps, architecture drift and scope creep before handing off or committing. Use after verify, or when the owner asks for a code review of a branch or PR.
---

# Review

Goal: catch what the author (you) missed. One pass over the final diff by the agent that wrote it, against what this project requires; no reviewer agent, and no second pass after small fixes.

## Steps

1. **Get the diff** — `git diff` (unstaged), `git diff --staged`, or `git diff <base>...HEAD` for a branch/PR.
2. **Check, in priority order:**
   1. **Correctness** — the acceptance criteria and business rules are met, and edge cases and failures are handled.
   2. **Security** — input validation, per-resource authorization, no secrets or personal data in code or logs.
   3. **Data safety** — migrations are backward compatible and safe on large tables, no accidental data loss, backward compatibility of APIs and stored data.
   4. **Tests** — behavior changes are covered; tests assert behavior, not implementation.
   5. **User experience** (UI changes only) — follows `docs/design.md` and the baseline UX rules in `wf-design`: flows match, every screen state is handled, destructive actions offer undo or a specific confirmation, forms keep input and explain errors. Each screen has one clear focal point, signifiers are clear, and controls follow natural mapping. Go through every subtitle, hint, note and description on the changed screens: delete it if users can do without it, or reveal it on hover if it is secondary (Guide with visual hierarchy and signifiers, On-screen text, Hover reveal).
   6. **Architecture** — follows `docs/architecture.md`: files in the right place, dependencies point the allowed way, modules stay encapsulated (no access to another's tables or internals), database and API conventions kept.
   7. **Scope** — no unrelated changes, debug leftovers, commented-out code, newly added code comments (see the no-comments rule in `AGENTS.md`), or stray files.
   8. **Consistency** — follows existing patterns and the rules in `AGENTS.md`.
   9. **Simplicity** — anything that could be deleted or simplified without losing behavior.
3. **Fix** clear issues in your own diff directly, then re-run `wf-verify` for the affected area.
4. **Report** remaining findings in zh-TW, most severe first:

```markdown
### 審查結果
- 🔴 必須修正：`path:line` — 問題與影響
- 🟡 建議：`path:line` — 說明
- ✅ 已修正：簡述
```

If nothing remains, say so in one line.
