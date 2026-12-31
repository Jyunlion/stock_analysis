---
name: wf-init
description: Set up a new project or a newly adopted repository - stack, skeleton, AGENTS.md Project section, develop branch, docs and CI/CD. Use when the owner describes a new project (「這是一個…的專案」「開始新專案」) or asks to fill the Project section.
---

# Init

Goal: a runnable skeleton in the languages that fit this project, with commands, branches, docs and CI in place, so feature work can start right after.

## Steps

1. **Understand** — If the repo has no application code and no `docs/product.md` yet, run `wf-kickoff` first and wait for the owner's answers. From `docs/product.md`, or the code and docs of an existing repo, write down in a few lines which parts the product needs (web, API, desktop, mobile, TUI, CLI, workers). If the repo already has code, follow its existing stack and skip step 4 for those parts. Open source the owner adopted under 「現成資源」 comes first: choose the stack around it.
2. **Choose the stack:**

   - **Choose for efficiency.** For each kind of work (API, background jobs, data or AI, UI, CLI, scripts), weigh the speed and resource use it really needs, how much mature libraries already solve, how quickly it can be built, tested and fixed, and what it costs to run. Pick the best overall fit, not a habit or a benchmark winner.
   - **Mix languages when it pays.** One project may combine several: write a hot path, a data or AI step, or a helper tool in the language that does it best and connect it to the rest, whenever that improves performance or saves work. Count the glue, toolchain and CI as part of the cost. A new language in the product is a major decision; a helper tool only needs its command in the Commands table.

   For each kind of work compare two or three realistic options in one line each, pick one, and record it with its reason as a major decision and in 決策紀錄 of `docs/architecture.md`. An owner's choice always wins. These are starting points, not limits:

   | Work | Usually efficient | When, and what else |
   |------|-------------------|----------------|
   | API, services, workers | Go | many concurrent requests, small and cheap deployments |
   | | TypeScript | the web UI is TypeScript too and the backend is mostly I/O: one language, shared types |
   | | Python | the core of the service is AI, data or scientific libraries |
   | | Rust | CPU-heavy work, tight memory or latency limits |
   | Data processing, AI, automation | Python | almost always, for its libraries |
   | Low-level, embedded, WASM | Rust | default; C or C++ if the platform requires it |
   | CLI | Go or Rust | one binary to hand to other people; internal tools may use the project's main language; follow clig.dev |
   | Web UI | React + TypeScript + Vite + Tailwind CSS + shadcn/ui | default; a server-rendered framework (e.g. Next.js, Astro) when search ranking or mostly static content matters |
   | Desktop | Tauri or Wails with the React UI above | default; native toolkits for deep system integration |
   | Mobile | React Native, Flutter or Tauri | default; Swift or Kotlin when the app depends heavily on native features |
   | Terminal UI | Bubble Tea (Go), Ratatui (Rust), Textual (Python) | match the language of the code behind it |

   If speed decides between two options and you cannot tell from published facts, time a small prototype of the critical path instead of guessing.
3. **Architecture** — run `wf-architecture` to write `docs/architecture.md`: folder tree, modules and dependency direction, how parts in different languages connect, database and API conventions. The scaffold follows it.
4. **Scaffold** with each ecosystem's official generator, latest stable versions:
   - Go: `go mod init <module>`, `cmd/<app>/main.go`, packages under `internal/`.
   - Rust: `cargo new` (workspace if several crates).
   - Python: `uv init --package`, code under `src/<package>/`, with `ruff`, a type checker and `pytest`.
   - Web: `npm create vite@latest frontend -- --template react-ts`, then Tailwind CSS and `npx shadcn@latest init`; the API base URL comes from an env variable (`VITE_API_URL`); typecheck with `npx tsc -b --noEmit`.
   - Every npm project: add `min-release-age=7` to its `.npmrc` and use npm 11.10 or later; older versions, such as the npm 10 bundled with Node 22, ignore it.
   - Tauri: `npm create tauri-app@latest`; Wails: `wails init -t react-ts`; anything else: its official generator or standard layout.
   - Add a health endpoint or a minimal screen and one test per part so every command in the next step has something to run.
5. **Set up the adopted resources** from 「現成資源」 in `docs/product.md`:
   - Skill: read it again at the commit you will copy. Copy its folder to `.agents/skills/<name>/` with its license file, named like the `name` in its frontmatter and never `wf-*` or `frontend-design`; link it into `.claude/skills/`; `.agents/doctor.sh` must pass. If parts conflict with `AGENTS.md`, `AGENTS.md` wins: say so in the Project rules.
   - Open source: follow its official setup at a pinned release and keep its license notice.
   - Write the version into the table.
6. **Fill the `AGENTS.md` Project section** — what it is, stack (which language does which work), layout, and every row of the Commands table (install, dev/run, test, lint, typecheck, build, audit). Add project rules only for what an agent cannot infer from the code. Keep `Involvement default` as it is.
7. **Branches** — make sure `develop` exists (create it from `main` and push it).
8. **CI/CD** — run `wf-ci`.
9. **Docs** — a zh-TW `README.md` (what it is, how to run, how to test), and entries in `docs/README.md` for any new doc. If the project has a UI, run `wf-design` to create `docs/design.md`.
10. **Verify and ship** — `wf-verify` in full mode, then `wf-ship` from a branch such as `chore/initial-project-setup`. Report what was set up and anything under 「需要你執行或核准」 (e.g. deploy secrets).

## Rules

- Commit lockfiles; do not commit generated build output.
- No sample business features: the skeleton only proves that every command works.
