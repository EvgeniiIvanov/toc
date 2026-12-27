# toc

`toc` is a Go learning project about applying Theory of Computation to real
software engineering. It builds a small language pipeline and automata CLI
incrementally, connecting formal models with practical design decisions.

## What is here now

- DFA and ε-NFA models, validation, simulation, and Graphviz DOT export.
- A regular-expression subset compiler that uses Thompson's construction to
  produce ε-NFAs. Supported operators include alternation (`|`), repetition
  (`*`, `+`, `?`), grouping, and backslash-quoted literals.
- The `toc dot` command for compiling a regular expression and printing its
  ε-NFA as a DOT graph.

## Try it

Requires the Go version declared in `go.mod`.

```sh
go run ./cmd/toc help
go run ./cmd/toc dot 'a(b|c)*'
```

Run the repository's full verification checks with:

```sh
make
```

## Roadmap

The project is developed in modules. The next steps are ε-NFA determinization
and a DFA-based lexer, followed by DFA minimization and equivalence checking,
then pushdown automata and an end-to-end mini-language pipeline. See
[`PLAN.md`](PLAN.md) for the formal topics, engineering takeaways, and progress.
