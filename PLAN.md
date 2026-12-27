# PLAN.md — Theory of Computation in Practice (`toc`)

## Mission

Understand **how to apply Theory of Computation (TOC) in real software engineering** by building a self-hosted **Mini-Language Pipeline & Automata CLI (`toc`)** in Go from first principles.

Every module connects three things:
1. **Formal Model** — exact mathematical structure and theorems.
2. **Go Implementation** — reusable package that grows into the final pipeline (zero throwaway code).
3. **Engineering Decision Guide** — how this theory prevents production bugs, shapes tool/DSL architecture, and guides complexity/decidability trade-offs.

---

## Target Architecture (Built Incrementally)

```text
toc/
├── .github/
│   ├── dependabot.yml   # Weekly dependency updates for Go modules and GitHub Actions
│   └── workflows/
│       └── ci.yml       # CI: full make check gate (go mod tidy -diff, gofmt/go vet, actionlint, race tests, build)
├── cmd/toc/             # CLI: dot export, regex match/diff, pumping-lemma tester, lex/parse/run
├── docs/learn/          # Stateful teaching workspace: visual HTML lessons, cheat sheets, learning records
├── internal/
│   ├── automata/        # Formal DFA & ε-NFA 5-tuples, simulation, DOT visualization, subset & minimization
│   ├── regex/           # Regex parser -> Thompson ε-NFA compiler + equivalence/counterexample finder
│   ├── lexer/           # Multi-rule minimal-DFA lexer generator (longest match + priority tie-breaking)
│   ├── pumping/         # Adversarial Pumping Lemma witness & split tester
│   ├── pda/             # Explicit Pushdown Automaton / stack-based parser (Type-2)
│   ├── tm/              # Classic 5-tuple Turing Machine simulator (Type-0 reference model)
│   └── lang/            # Mini-language AST & Turing-complete interpreter with step-budget guard
├── go.mod               # Go module definition and pinned tool dependencies
├── go.sum               # Checksums for Go module and tool dependencies
├── Makefile             # Canonical module, lint, workflow, test, race, and build targets
├── PLAN.md              # Roadmap, engineering takeaways, and module progress tracker
└── AGENTS.md            # Repository rules and OpenCode multi-agent workflow
```

---

## Roadmap & Progress

### [x] Module 0 — Repository Bootstrap
- **Build**: `go.mod`, `go.sum`, `Makefile` (`fmt`, `mod-check`, `lint`, `lint-workflows`, `test`, `build`, `check`), `.gitignore`, minimal `cmd/toc` entrypoint, initial passing test, GitHub Actions CI workflow (`.github/workflows/ci.yml`), and Dependabot configuration (`.github/dependabot.yml`).
- **Outcome**: Reproducible verification baseline for `implementor`, `reviewer`, and `tester`.

---

### [x] Module 1 — DFA, NFA & $\varepsilon$-Transitions
- **Formal Core**:
  - 5-tuple $(Q, \Sigma, \delta, q_0, F)$ for DFA and $\varepsilon$-NFA.
  - $\varepsilon$-closure traversal and Thompson's construction ($\text{Regex} \rightarrow \varepsilon\text{-NFA}$).
  - Constructive equivalence direction: $\text{Regex} \implies \varepsilon\text{-NFA}$ (completed in Module 2 via $\varepsilon\text{-NFA} \implies \text{DFA}$).
- **Build**:
  - Explicit `DFA` and `NFA` structs in `internal/automata` + Graphviz `.dot` exporter (`toc dot`).
  - Regex subset compiler (`|`, `*`, `+`, `?`, `()`, literals) $\rightarrow$ Thompson $\varepsilon$-NFA in `internal/regex`.
  - State-set NFA simulator + Go benchmark (`testing.B`) comparing linear NFA simulation $O(n \cdot |Q|)$ against naive backtracking on pathological inputs like `(a?){25}a{25}`.
- **How to Use in Dev**:
  - Model stateful business workflows, network protocols, and streaming filters as explicit finite state machines instead of tangled boolean flags.
  - Understand **ReDoS (Regular Expression Denial of Service)** and why Go's `regexp` / RE2 guarantees linear latency by avoiding backtracking (trading backreferences/lookaround for automata simulation).

---

### [ ] Module 2 — Subset Construction (Powerset Determinization)
- **Formal Core**:
  - Subset construction: $Q_{\text{DFA}} \subseteq \mathcal{P}(Q_{\text{NFA}})$, where each DFA state represents a canonical set of active NFA states.
  - Worst-case $2^{|Q|}$ state blowup on languages such as $(a \mid b)^* a (a \mid b)^{k-1}$.
- **Build**:
  - Deterministic $\varepsilon\text{-NFA} \rightarrow \text{DFA}$ compiler in `internal/automata`.
  - Multi-token **DFA Lexer** in `internal/lexer`: merge prioritized token regexes (`LET`, `WHILE`, `IF`, `IDENT`, `INT`, operators) into one combined NFA, determinize into a fast table-driven scanner with maximal munch (longest match) and first-rule priority.
- **How to Use in Dev**:
  - Understand how production scanners (`lex`/`flex`, `re2c`, Hyperscan, API gateway path matchers) achieve single-lookup-per-byte throughput.
  - Recognize regex shapes (unanchored `.*` followed by bounded lookahead) that cause exponential DFA compilation/cache memory blowup.

---

### [ ] Module 3 — Myhill–Nerode Theorem & DFA Minimization
- **Formal Core**:
  - Indistinguishability relation $x \equiv_L y \iff (\forall z \in \Sigma^* : xz \in L \iff yz \in L)$.
  - Theorem: $L$ is regular iff $\equiv_L$ has finitely many equivalence classes, and those classes correspond 1-to-1 to states of the **unique canonical minimal DFA**.
- **Build**:
  - Unreachable-state pruning, total-transition completion (explicit sink state), and partition-refinement minimization (Moore's table-filling or Hopcroft's algorithm) in `internal/automata`.
  - Shrink our Module 2 lexer tables and add **`toc diff <regex1> <regex2>`**: compute product/symmetric-difference DFA ($L_1 \oplus L_2$) or canonical isomorphism to prove two regexes are identical—or output the **shortest counterexample string** where they disagree.
- **How to Use in Dev**:
  - Safely refactor ugly validation, routing, or security-filter regexes by mathematically proving equivalence (`L(old) == L(new)`) instead of hoping 10 unit tests caught every corner case.
  - Detect dead, unreachable, or shadowed token/routing rules automatically.

---

### [ ] Module 4 — Pumping Lemma & The Boundary of Finite Memory
- **Formal Core**:
  - Pumping Lemma for regular languages: $\forall L_{\text{reg}}\; \exists p \ge 1$ such that $\forall w \in L$ with $|w| \ge p$, $\exists xyz = w$ ($|xy| \le p, |y| \ge 1$) where $\forall i \ge 0, xy^i z \in L$.
  - Contrapositive game for proving non-regularity (e.g., $a^n b^n$, balanced parentheses, nested expressions, palindromes).
- **Build**:
  - Adversarial Pumping Lemma witness & split verifier (`internal/pumping` + `toc pump`) against concrete language oracles ($a^n b^n$, balanced parens, arithmetic expressions).
  - Failing-boundary test demonstrating why any $p$-state DFA recognizer fails on nested expressions `(1 + (2 * ...))` once depth exceeds $p$.
- **How to Use in Dev**:
  - Instant architectural litmus test: **"Does validating this input require unbounded counting or arbitrary nesting?"** If yes, stop writing regexes—no regex can parse arbitrary JSON, HTML, nested SQL subqueries, or balanced expressions without either false positives or fixed-depth hacks.

---

### [ ] Module 5 — Chomsky Hierarchy & End-to-End Mini-Language Pipeline
- **Formal Core**:
  - Strict inclusion: $\text{Type-3 (Regular / FA)} \subset \text{Type-2 (Context-Free / PDA)} \subset \text{Type-1 (Context-Sensitive / LBA)} \subset \text{Type-0 (Recursively Enumerable / TM)}$.
  - Fundamental trade-off: **Expressive Power vs. Decidability & Static Analyzability**.
- **Build**:
  1. **Type-3 (Finite Automaton $\rightarrow$ Lexer)**: Tokenize source programs of a small imperative expression/`while` mini-language using our minimized DFA lexer.
  2. **Type-2 (Pushdown Automaton $\rightarrow$ Parser)**: Build an explicit stack-driven parser (`internal/pda`) with optional step-by-step `(state, token, stack)` trace (`toc trace`) that parses arbitrarily nested expressions and `while`/`if` blocks into an AST.
  3. **Type-0 (Turing Machine $\rightarrow$ Interpreter / VM)**:
     - Implement a classic 5-tuple single-tape **Turing Machine simulator** (`internal/tm`) on sample TMs (e.g., binary increment, $a^n b^n c^n$ recognizer) to contrast Type-0 against Type-2/Type-3 directly.
     - Wire the full pipeline `Source -> Minimal-DFA Lexer -> PDA Parser -> Interpreter` (`internal/lang` + `toc run`) with an explicit execution step budget to demonstrate non-termination / Halting Problem safeguards.
- **How to Use in Dev**:
  - **Clean Compiler/Tooling Layering**: Keep lexical scanning in Type-3 (fast, linear, minimal states), structural nesting in Type-2 (unambiguous grammar + stack), and semantic checks/evaluation separated from syntax.
  - **Principle of Least Expressive Power**: Keep configuration formats, policy rules, and query filters in Type-3 or Type-2 whenever possible (termination guaranteed, equivalence/emptiness decidable, statically analyzable). The moment a config or DSL becomes Turing-complete (Type-0—like Helm/Starlark/SQL with recursion/BPF/Wasm), static halting verification becomes impossible and runtime budgets (timeouts, gas/step limits, sandboxing) become mandatory.

---

## Working Procedure (Quick Reference)

1. **Learn, Discuss & Choose Learning Mode (`orchestrator` / `planner` / `/teach`)**:
   - Optionally run `/teach` (`@teach`) for a short visual HTML lesson & engineering quiz under `docs/learn/`.
   - Pick **User Draft Mode** (you write the core draft first, optionally stress-tested with `/grill`) or **Delegated Mode** (`implementor` codes from agreed spec).
2. **Branch**: `topic/NN-<slug>` off `main`.
3. **Implement & Document**: `implementor` writes Go code/tests/benchmarks, runs checks, and commits locally. Update the root `README.md` for every module with the delivered capabilities and accurate, runnable usage examples; keep detailed theory and roadmap information in this plan.
4. **Review (`/review`)**: `code-review` spawns two parallel `reviewer` sessions (Formal Soundness + Go Standards) and optionally `tester` $\rightarrow$ you decide on findings.
5. **Publish, Merge & Record Mastery**: Confirm PR readiness $\rightarrow$ `orchestrator` pushes branch $\rightarrow$ you open/merge PR $\rightarrow$ check off milestone in `PLAN.md` (and optionally run `/grill` to earn a Learning Record in `docs/learn/records/`).
