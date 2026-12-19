---
name: Code Review
description: Two-axis parallel review of changes since main (or a specified ref) using two fresh reviewer subagents: Formal & Spec Soundness and Go Engineering Standards.
---

Run an independent, two-axis review of the diff between `HEAD` and a fixed point (default: `main...HEAD`) by spawning **two parallel fresh `reviewer` subagents** (`.opencode/agents/reviewer.md`).

Keeping the two axes in separate child sessions prevents formal/mathematical bugs from being drowned out by style notes—and vice versa.

## Process

### 1. Verify the Fixed Point & Diff
- Default comparison range: `main...HEAD` (`git diff main...HEAD` and `git log main..HEAD --oneline`). If the user provided a specific commit/ref (e.g., delta review `<sha>...HEAD`), use that ref instead.
- Confirm the ref resolves (`git rev-parse <fixed-point>`) and that the diff is non-empty before spawning subagents.

### 2. Gather Local Context
- **Formal / Spec source**: The active module section in `PLAN.md` plus any explicit scope/invariants agreed for the current `topic/*` branch (including whether core code was written in **User Draft Mode**).
- **Standards source**: `AGENTS.md` (strictly English-only repository rule, idiomatic Go, deterministic behavior, focused tests) plus the Fowler code-smell baseline below.

### 3. Spawn Two Parallel `reviewer` Subagents

Launch two fresh `reviewer` child sessions in parallel (`subagent` tool with `agent: "reviewer"`), passing explicit, self-contained prompts:

#### Subagent A — Formal & Spec Soundness
Include the diff range (`<fixed-point>...HEAD`), commit list, and target module requirements from `PLAN.md`. Ask it to verify:
1. Missing, partial, or unrequested behavior (scope creep) relative to the module scope.
2. Mathematical & algorithmic invariants:
   - 5-tuple validity ($(Q, \Sigma, \delta, q_0, F)$), alphabet handling, $\emptyset$ vs $\{\varepsilon\}$.
   - Termination on $\varepsilon$-cycles during closure computation.
   - Canonical deterministic state-set representation in subset construction.
   - Unreachable-state removal and total-transition completion (explicit sink state) where required by minimization, complement, or symmetric difference ($L_1 \oplus L_2$).
   - Lexer maximal-munch (longest match), rule-priority tie-breaking, and zero-length token protection.
   - Pumping Lemma quantifier correctness, PDA stack invariants, and TM/interpreter step-budget halting.
3. Missing edge-case or adversarial tests.
Keep output under 450 words, ordered by severity (`P1`–`P4`) with `file:line` citations.

#### Subagent B — Go Standards & Code Smells
Include the diff range (`<fixed-point>...HEAD`), commit list, `AGENTS.md` rules, and this smell baseline:
- **Hard repository standards**: Strictly English-only code/comments/docs/tests, idiomatic Go error handling, no non-deterministic `map` iteration leaking into state IDs/tables/DOT output, no accidental slice/map aliasing across states, respect for User Draft structure when applicable.
- **Judgement-call code smells** (repo standards always override; skip anything `gofmt`/`go vet` already enforces):
  - *Mysterious Name*, *Duplicated Code*, *Feature Envy*, *Data Clumps*, *Primitive Obsession* (e.g., raw `string`/`int` confusion where a domain type clarifies `StateID` vs symbol), *Repeated Switches*, *Shotgun Surgery*, *Divergent Change*, *Speculative Generality*.
Ask it to separate **hard violations** from **judgement-call smells**, cite `file:line`, and stay under 400 words.

### 4. Aggregate Without Reranking
Present results clearly under two separate headings:
- `## Axis 1: Formal & Spec Soundness`
- `## Axis 2: Go Standards & Code Smells`

Do not merge or re-rank across axes. Conclude with a one-line summary per axis (finding count + highest severity) and stop for the user's decision (**Checkpoint 2**) before delegating any fixes to `implementor`.
