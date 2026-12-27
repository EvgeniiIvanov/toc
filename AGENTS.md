# AGENTS.md

## Language Policy
- User prompts and discussion may be in Russian or English, but **all repository content** (code, comments, documentation, plans, agent definitions, tests, commit messages, and identifiers) **must be written strictly in English**.

## Project Overview
- Go learning repository on Theory of Computation (`toc`): formal languages and automata theory applied to real software development through an incremental **Mini-Language Pipeline & Automata CLI**.
- `PLAN.md` is the source of truth for module order, target package layout, engineering takeaways, and completion status.
- Verify current files (`go.mod`, `Makefile`) before assuming packages or build targets already exist.

## OpenCode Agent Orchestration
- Agent orchestration lives in OpenCode (`opencode.json`, `.opencode/agents/`, `.opencode/skills/`, `.opencode/commands/`). Repository CI and dependency automation live in GitHub Actions and Dependabot (`.github/workflows/`, `.github/dependabot.yml`).
- **Primary agents** (user-facing):
  - `orchestrator` (default): coordinates module framing, checkpoints, branch lifecycle, subagents, `docs/learn/` artifacts, and `PLAN.md` updates. Never writes Go source code or tests directly (edits only process/docs/config files).
  - `planner`: read-only analysis and design session for turning formal concepts into concrete Go interfaces, invariants, and step breakdowns.
- **Subagents** (spawned only by `orchestrator`, natively enforced via `subagent` permissions):
  - `implementor`: implements scoped Go packages, tests, and benchmarks on `topic/...` branches; commits locally after checks pass; never pushes or switches to `main`.
  - `reviewer`: read-only independent reviewer checking both formal/algorithmic soundness and Go engineering quality on `main...HEAD` (or fix deltas).
  - `tester`: optional read-only risk assessor that runs the test suite and identifies missing formal-language edge cases ($\emptyset$ vs $\{\varepsilon\}$, $\varepsilon$-cycles, partial-$\delta$ sink states, blowup, non-termination); does not edit test files.
- **Skills & Commands**:
  - `teach` (`/teach` or `@teach`): stateful visual HTML lessons, quick-reference cheat sheets, and verified learning records stored strictly in English under `docs/learn/` (`lessons/`, `reference/`, `records/`, `assets/`, `RESOURCES.md`).
  - `grill-me` (`/grill` or `@grill-me`): Socratic stress-test for User Draft designs and real-world engineering transfer (storage strength check before recording mastery in `docs/learn/records/`).
  - `code-review` (`/review` or `@code-review`): spawns two parallel fresh `reviewer` subagents (`Formal & Spec Soundness` + `Go Standards & Code Smells`) on `main...HEAD`.

## Flexible Learning Contract & Git Flow
- **Checkpoint 1 (Framing & Learning Mode)**: Before implementation starts on any topic, `orchestrator` frames the formal model + practical dev use case and asks the user to choose:
  - **User Draft Mode**: user writes the core automaton/algorithm draft first; `implementor` adds tests, wiring, CLI/DOT output, and approved review fixes without silently rewriting the draft.
  - **Delegated Mode**: `implementor` implements the agreed design and tests directly.
- **README maintenance**: Every module must update the root `README.md` to describe the newly delivered capabilities and keep applicable usage examples accurate. Keep the README concise; `PLAN.md` remains the detailed theory and roadmap source of truth.
- **Lightweight Branches**: One branch per topic/milestone (`topic/NN-<slug>`) off fresh `main`; no git worktrees unless explicitly requested by the user.
- **Checkpoint 2 (Review)**: `reviewer` (and optionally `tester`) inspects `main...HEAD`; `orchestrator` stops for the user's decision on findings before fixes.
- **Checkpoint 3 (PR Readiness)**: `orchestrator` pushes `topic/NN-<slug>` only after explicit user confirmation and shares the PR link. Only the user merges into `main`; `orchestrator` updates `PLAN.md` checkboxes after confirmed merge.
- **Commits**: [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/) in English (`feat`, `fix`, `test`, `docs`, `refactor`, `chore`, `build`, `ci`).

## Workflow & Commands
- Module 0 bootstrap is in place: `go.mod` uses module path `github.com/EvgeniiIvanov/toc`, and the standard-library-only CLI entrypoint lives in `cmd/toc`.
- Module 1 packages and CLI wiring are in place:
  - `internal/automata` — DFA and epsilon-NFA 5-tuples, epsilon-closure simulation, validation, and deterministic Graphviz DOT export.
  - `internal/regex` — parser for the PLAN regex subset (`|`, `*`, `+`, `?`, `()`, literals, and backslash quoting) and Thompson epsilon-NFA compiler targeting `internal/automata`.
  - `toc dot <regex>` — CLI command that compiles a regular expression and prints the resulting epsilon-NFA as Graphviz DOT; malformed regexes and usage errors exit with status 2 on stderr.
- Use `Makefile` targets:
  - `make` — same as `make check` (the default goal).
  - `make fmt` — format repository Go files with the selected toolchain's `gofmt`.
  - `make mod-check` — verify `go.mod` and `go.sum` are tidy with `go mod tidy -diff`.
  - `make lint` — verify formatting with the same source scope and `gofmt` binary, then run `go vet ./...`.
  - `make lint-workflows` — validate GitHub Actions workflows with `go tool actionlint` (actionlint is pinned as a Go tool dependency in `go.mod`).
  - `make test` — run `go test -race ./...`.
  - `make build` — build the CLI to `bin/toc` (ignored by Git).
  - `make check` — run `mod-check`, `lint`, `lint-workflows`, `test`, and `build`.
- For focused runs, use standard Go commands (`go test -run <TestName> ./path/to/pkg`).
- Keep future packages under `internal/<name>` only when a `PLAN.md` module introduces them; keep all CLI wiring under `cmd/toc`.
- Keep `AGENTS.md` updated with exact commands and package boundaries as modules land.
