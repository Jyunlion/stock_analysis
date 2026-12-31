# What to check, by area

Each point is a question to answer from the code. Skip areas the project does not have.

## Access and security

- **Ownership:** for every route or query that takes an ID, is the row limited to the signed-in user or tenant on the server? Try user A's session with user B's ID, on read, update, delete, export and file download. Does the owner or tenant in the filter come from the session, never from the body, query or a header, and what does the query return if it is missing? On create and in bulk, check the IDs in the body too: a parent or linked row that is someone else's, every item of a list, each channel a socket joins.
- **Roles:** is every admin or paid action checked on the server, not only hidden in the UI? Are new routes closed by default?
- **Fields:** can a client set fields it should not (role, price, owner, status) by sending extra ones? Does a response return more than the screen needs?
- **Injection:** is input ever built into SQL, shell commands, HTML, file paths or templates? Sorting and column names count. Can a URL from a user make the server call internal addresses?
- **Sessions:** expiry, logout, password reset and invitation links used once, cookie flags, CSRF where cookies are used, limits on login and other costly public endpoints.
- **Webhooks and uploads:** signature checked, repeated events harmless, an older event that arrives late not overwriting a newer state, file type and size limited.
- **Personal data:** in logs, URLs, error reports or analytics? Is there a way to delete it?
- **Settings:** debug mode, open CORS, internal error details or admin pages reachable in production config. A secret that falls back to a value in the code when its variable is missing, or an admin account seeded with a fixed password, is a finding even if the value looks like a placeholder.
- **Risky calls** (search all files, then read each hit): raw SQL helpers, shell and `eval`, unsafe parsers (`pickle`, `yaml.load`, `unserialize`, XML with external entities), raw HTML, tokens decoded without being verified, request objects passed whole into a query filter, certificate checks turned off.

## Secrets

- Scan the files and the whole history: `gitleaks git --redact .` and `gitleaks dir --redact .`. Pass `--redact` every time. With Go it installs by `GOBIN=<temp dir> go install github.com/zricethezav/gitleaks/v8@latest`; otherwise use its release file or package.
- gitleaks misses some real keys, so also search for the patterns below, with or without it. Print only names, never lines: `git grep -lE --untracked --no-exclude-standard -e '<pattern>' -- . ':(exclude,glob)**/node_modules/**'` for files, ignored ones included (exclude other installed or built folders the same way), and `git log --all --format=%h --name-only -G'<pattern>'` for history, which also lists the commit that removed the secret. Patterns: `-----BEGIN [A-Z ]*PRIVATE KEY`, `A(KIA|SIA)[0-9A-Z]{16}`, `gh[pousr]_[A-Za-z0-9]{36}`, `github_pat_[A-Za-z0-9_]{20,}`, `glpat-[A-Za-z0-9_-]{20,}`, `AIza[0-9A-Za-z_-]{35}`, `xox[abprs]-[A-Za-z0-9-]{10,}`, `(^|[^A-Za-z0-9_-])[rs]k[-_][A-Za-z0-9_-]{20,}`, `://[^/:@ ]*:[^@ ]+@`, and long quoted strings assigned to names such as `secret`, `token`, `password` or `api_key`.
- Tracked `.env*` files, key files and database dumps, now or in the past. Ignore examples and test values that open nothing. A key only in an ignored local file is not a leak.
- Secrets sent to the browser: public environment variables (`NEXT_PUBLIC_`, `VITE_`) and built files.

## Data

- Do the migrations, models and queries agree? Are required, unique and reference rules enforced by the database, not only in code?
- Do writes that belong together share one transaction? What happens when two requests change the same row, such as the last item in stock or a balance? Does the code notice when a conditional update or delete matched no row, or report success?
- Emails, calls, charges and queued jobs next to a database write: sent before the commit, so they stand when it rolls back, or lost if the process stops right after it?
- Money as floats, times without a time zone, IDs that seeds or imports regenerate.
- Migrations that lock, drop or rename something the running version uses.

## Reliability

- **External calls:** does each have a timeout? Are retries limited, spaced out, and only on calls that are safe to repeat?
- **Jobs, queues, schedules:** if one runs twice or stops halfway, is the result still right? Does a failure stay visible and get retried, or vanish? Is the message confirmed only after the work is done?
- **Errors:** caught and ignored, reported to the user as success, or missing the context to trace them.
- **Start and stop:** settings checked at startup, a health endpoint, work finished before shutdown.
- **Backups:** does the repo or its docs say how data is backed up and when a restore was last tried? If not, ask; do not claim there is none.

## Performance

- Queries inside loops, lists with no limit, filters and joins on large tables without an index, whole objects loaded for a list.
- Slow work inside a request that could run in the background; the same external call repeated; independent calls or queries awaited one after another.
- Caches without expiry or a rule for clearing them; caches or global variables that can carry one user's data into another's request.
- Measure or show the query plan where you can; otherwise say it was read from code.

## Frontend code

Web, mobile and desktop screens. How they look and feel belongs to `wf-ui-check`.

- **State:** the same data kept in two places that can disagree; screens that stay stale after a save; server data copied into local state and never refreshed.
- **Requests:** a slow earlier response overwriting a newer one; a second click sending the form twice; failures the user never hears about; input lost after an error.
- **Trust:** prices, permissions or limits decided only in the browser; text from users inserted as raw HTML; long-lived tokens where any script can read them.
- **Leaks:** timers, listeners, subscriptions and requests that go on after the screen closes.
- **Contract:** types and fields that differ from what the API really returns; empty and missing values not handled; data an older version saved on the device that the new one cannot load.
- **Structure:** components that fetch, apply business rules and draw all at once; near-identical components that should be one.
- **Speed:** large bundles loaded everywhere, full-size images, heavy work on every render, long lists drawn whole.

## Structure

- Does the code follow `docs/architecture.md`: files in place, dependencies in the allowed direction, no access to another module's tables or internals? If that file is out of date rather than the code, say so.
- Business rules in handlers, components or raw SQL; the same rule written in two places that can disagree.
- Modules that do unrelated things, circular dependencies, wrappers and options nobody needs.
- Duplicated, dead code and unused dependencies. Tools: JavaScript and TypeScript `knip` (if it calls nearly every file unused it found no entry point: pass the real ones with `-c <temp dir>/knip.json`); Go `deadcode` (golang.org/x/tools); Rust `cargo machete`; Python `vulture` and `deptry`; any language `jscpd` for copies. Copies matter when they must change together, not because they look alike. These tools miss the same rule written in two different ways, so a clean result is not proof: look for that yourself.
- API: one error format, consistent names, status codes that match the result, changes that break existing clients.

## Tests

- Do the critical paths have a test that would fail if they broke: sign-in, permissions, money, data changes, the main task in `docs/product.md`? Check by reading the assertion, not the coverage number.
- Skipped, flaky, order-dependent or assertion-free tests; mocks that replace the very thing at risk; tests that reach real services.
- Is every test run by CI?

## Dependencies and delivery

- Known vulnerabilities that the project's code can actually reach (without a lockfile, create one in the copy to run the audit), abandoned packages, licenses that conflict with how the product is distributed.
- Lockfiles committed and used; CI running tests, lint, types and build; third-party actions and images pinned; no text from outsiders (PR or issue titles, bodies, branch names) placed directly in a `run:` step, and no `pull_request_target` job that runs the PR's own code; a way back from a bad release.
- Setup steps in the README that no longer work.

## AI features

- Text from users, web pages or files treated as instructions; tools the model may call without a check on whose data they touch.
- Personal data or secrets sent in prompts, no limit on cost or repeated calls, model output used as HTML, SQL or commands, nothing to fall back on when the call fails.
