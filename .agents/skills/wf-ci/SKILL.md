---
name: wf-ci
description: Create or change GitHub Actions CI/CD - full checks on every PR, scans and Docker build only on release PRs, nothing for docs-only changes, staging and production deploys. Use in wf-init and for any workflow, CI or deploy change.
---

# CI/CD

Goal: CI runs the full checks on every PR, so agents only run the checks related to their change locally; the heavier scans and Docker build run only on release PRs, keeping Actions usage low.

## Rules

| Trigger | Workflow | Runs |
|---------|----------|------|
| PR into `develop` | `ci.yml` | tests, lint, typecheck, build |
| PR into `main` (release) | `ci.yml` | the above plus vulnerability scans, and a Docker build if a `Dockerfile` exists |
| push to `develop` | `deploy-staging.yml` | deploy staging |
| push to `main` | `deploy-production.yml` | deploy production |
| docs-only change (`**/*.md`, `docs/**`) | none | `paths-ignore` on every workflow |

Every workflow starts from read-only `permissions` (`contents: read`); a job that needs more, such as `id-token: write` for a cloud login, gets only that, in its own `permissions`, together with `contents: read`, because a job's block replaces the workflow's. Every job sets `timeout-minutes`, about three times its normal duration, so a hung test does not run for GitHub's default of 6 hours.

Every workflow sets `concurrency` with `cancel-in-progress: true`, per the owner's rule. If the deploy tool cannot be interrupted safely, use `cancel-in-progress: false` for that deploy workflow and record it as a major decision.

## Steps

1. Read the existing workflows in `.github/workflows/` and the Commands table in `AGENTS.md`.
2. Write or adjust `ci.yml` from the template below, with one job per part the project has, in that part's folder and language. Use the latest major version of each action.
3. Write the deploy workflows for the project's hosting. Deploy credentials are an always-ask item: write the workflow referencing `secrets.<NAME>`, and list each secret the owner must add (name, where to get it) under 「需要你執行或核准」.
4. Validate the YAML (`actionlint` if available) and ship with `wf-ship`. Workflows only run on GitHub, so say which parts could not be run locally.

## Keep the test suite fast

Agents and CI run the tests many times per change, so a slow suite slows everything. When a suite takes more than about a minute, measure where the time goes before changing anything.

- **Vitest with jsdom:** by default every test file builds its own environment. Sharing it (`isolate: false`) can remove most of that time, but tests then see what earlier files left behind. In the setup file, reset modules before each file, clear leftover timers, storage and mocks after each test, and restore faked clocks, dates and stubbed globals after each file (`afterAll`); never rely on each test file to do it. Fix the tests that leak; keep a file isolated if it cannot share.
- **Prove it is stable** before merging: several full runs in random order (`--sequence.shuffle`), all green, with the same number of tests. A leak only shows when two files happen to meet in one worker, so also run once with a temporary check at the start of each file that the date and globals such as `fetch` are the real ones. If it stays flaky, keep the isolation. Never gain speed by skipping tests, deleting them or adding retries.

## `ci.yml` template

```yaml
name: ci
on:
  pull_request:
    branches: [develop, main]
    paths-ignore: ['**/*.md', 'docs/**']
permissions:
  contents: read
concurrency:
  group: ${{ github.workflow }}-${{ github.ref }}
  cancel-in-progress: true
jobs:
  backend-go:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    defaults:
      run:
        working-directory: backend
    steps:
      - uses: actions/checkout@v5
      - uses: actions/setup-go@v5
        with:
          go-version-file: backend/go.mod
      - run: go vet ./...
      - run: go test ./...
      - uses: golangci/golangci-lint-action@v8
        with:
          working-directory: backend
      - if: github.base_ref == 'main'
        run: go run golang.org/x/vuln/cmd/govulncheck@latest ./...
  backend-rust:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    defaults:
      run:
        working-directory: backend
    steps:
      - uses: actions/checkout@v5
      - uses: dtolnay/rust-toolchain@stable
        with:
          components: clippy, rustfmt
      - run: cargo fmt --check
      - run: cargo clippy --all-targets -- -D warnings
      - run: cargo test
      - if: github.base_ref == 'main'
        run: cargo install cargo-audit --locked && cargo audit
  frontend:
    runs-on: ubuntu-latest
    timeout-minutes: 15
    defaults:
      run:
        working-directory: frontend
    steps:
      - uses: actions/checkout@v5
      - uses: actions/setup-node@v4
        with:
          node-version: lts/*
          cache: npm
          cache-dependency-path: frontend/package-lock.json
      - run: npm ci
      - run: npm run lint
      - run: npx tsc -b --noEmit
      - run: npm test -- --run
      - run: npm run build
      - if: github.base_ref == 'main'
        run: npm audit --audit-level=high
  docker:
    if: github.base_ref == 'main'
    runs-on: ubuntu-latest
    timeout-minutes: 15
    steps:
      - uses: actions/checkout@v5
      - uses: docker/setup-buildx-action@v3
      - uses: docker/build-push-action@v6
        with:
          push: false
```

Keep `-b` in the typecheck: Vite's root `tsconfig.json` only references other configs, so plain `tsc --noEmit` checks nothing and always passes. Drop the jobs the project does not need, and `docker` when there is no `Dockerfile`.

For a language without a job above, write one with the same parts: its official setup action with caching, install from the lockfile, lint, typecheck where the language has one, tests, build, and a dependency audit only on PRs into `main`. A TypeScript backend copies the `frontend` job; Python uses `astral-sh/setup-uv`, `uv sync --locked`, `uv run ruff check`, the type checker, `uv run pytest` and `uv run --with pip-audit pip-audit` (plain `uvx pip-audit` checks its own environment, not the project, and always passes).

## Deploy workflow shape

```yaml
name: deploy-staging
on:
  push:
    branches: [develop]
    paths-ignore: ['**/*.md', 'docs/**']
permissions:
  contents: read
concurrency:
  group: ${{ github.workflow }}-${{ github.ref }}
  cancel-in-progress: true
jobs:
  deploy:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    environment: staging
    steps:
      - uses: actions/checkout@v5
      - run: <build and deploy commands for the hosting provider>
        env:
          DEPLOY_TOKEN: ${{ secrets.STAGING_DEPLOY_TOKEN }}
```

`deploy-production.yml` is the same with `branches: [main]`, `environment: production` and production secrets.
