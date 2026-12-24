---
name: wf-init
description: Set up a new project or a newly adopted repository - stack, skeleton, AGENTS.md Project section, develop branch, docs and CI/CD. Use when the owner describes a new project (「這是一個…的專案」「開始新專案」) or asks to fill the Project section.
---

# Init

Goal: a runnable skeleton that follows the Tech stack in `AGENTS.md`, with commands, branches, docs and CI in place, so feature work can start right after.

## Steps

1. **Understand** — From the owner's description and the repo, write down in a few lines: what the product is, who uses it, and which parts it needs (web, API, desktop, mobile, TUI, CLI, workers). If the repo already has code, follow its existing stack and skip step 4 for those parts.
2. **Choose the stack** per `AGENTS.md`, and record the pick with a one-line reason as a major decision:

   | Need | Stack | Layout |
   |------|-------|--------|
   | API / services / CLI / workers | Go by default; Rust for performance-critical, low-level, embedded or WASM work | `backend/` (or the repo root for a single CLI) |
   | Web UI | React + TypeScript + Vite + Tailwind CSS + shadcn/ui, calling the backend over HTTP/JSON | `frontend/` |
   | Desktop or mobile GUI | Tauri (Rust; default; also iOS/Android) or Wails (Go; desktop only; pin the latest stable major version) with the React UI above | `frontend/` + native side |
   | Terminal UI | Bubble Tea + Lip Gloss (Go) or Ratatui (Rust) | `backend/` or root |

   Tauri mobile lacks some desktop plugins; if the app depends heavily on native mobile features, record that risk.
3. **Architecture** — run `wf-architecture` to write `docs/architecture.md`: folder tree, modules and dependency direction, database and API conventions. The scaffold follows it.
4. **Scaffold** with each ecosystem's official generator, latest stable versions:
   - Go: `go mod init <module>`, `cmd/<app>/main.go`, packages under `internal/`.
   - Rust: `cargo new` (workspace if several crates).
   - Web: `npm create vite@latest frontend -- --template react-ts`, then Tailwind CSS and `npx shadcn@latest init`; the API base URL comes from an env variable (`VITE_API_URL`); typecheck with `npx tsc -b --noEmit`.
   - Tauri: `npm create tauri-app@latest`; Wails: `wails init -t react-ts`.
   - Add a health endpoint or a minimal screen and one test per part so every command in the next step has something to run.
5. **Fill the `AGENTS.md` Project section** — what it is, stack, layout, and every row of the Commands table (install, dev/run, test, lint, typecheck, build, audit). Add project rules only for what an agent cannot infer from the code. Keep `Involvement default` as it is.
6. **Branches** — make sure `develop` exists (create it from `main` and push it).
7. **CI/CD** — run `wf-ci`.
8. **Docs** — a zh-TW `README.md` (what it is, how to run, how to test), and entries in `docs/README.md` for any new doc. If the project has a UI, run `wf-design` to create `docs/design.md`.
9. **Verify and ship** — `wf-verify` in full mode, then `wf-ship` from a branch such as `chore/initial-project-setup`. Report what was set up and anything under 「需要你執行或核准」 (e.g. deploy secrets).

## Rules

- Stay within the Tech stack; React UIs are the only non-Rust/Go code. If a need has no compliant option, follow the rule-conflict line in `AGENTS.md` (proceed and record it as a major decision).
- Commit lockfiles; do not commit generated build output.
- No sample business features: the skeleton only proves that every command works.
