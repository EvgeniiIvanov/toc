# RESOURCES.md Format (`docs/learn/RESOURCES.md`)

`docs/learn/RESOURCES.md` stores the curated, high-trust reference library for `toc`. Write all entries **strictly in English**.

## Structure

```md
# Theory of Computation & Engineering Resources

## Primary Papers & Engineering Articles

- [Regular Expression Matching Can Be Simple And Fast — Russ Cox](https://swtch.com/~rsc/regexp/regexp1.html)
  Why Thompson NFA simulation and powerset DFAs run in linear time while backtracking explodes exponentially (ReDoS). Reach for: Modules 1–2.

## Textbooks & Formal References

- _Introduction to the Theory of Computation_ — Michael Sipser
  Canonical proofs and intuition for finite automata, regular expressions, Pumping Lemma, PDAs, and Turing Machines. Reach for: formal definitions across Modules 1–5.

## Go Standard Library & Production Codebases

- Go `regexp` & `regexp/syntax` packages (`std`)
  Real production implementation of RE2-style linear-time automata compilation in Go. Reach for: comparing our `internal/regex` and `internal/automata` design choices.
```

## Rules

- **High-trust only**: Prefer primary papers, classic textbooks (Sipser, Hopcroft/Motwani/Ullman, Aho/Lam/Sethi/Ullman), and real production implementations (RE2, Go `regexp`, `re2c`, SQLite/Go `go/scanner`). Skip shallow SEO blog posts.
- **Annotate every entry**: Include 1–2 lines explaining *what* it covers and *which module or engineering problem* to use it for.
- **Verify URLs**: Only add external links you have verified or fetched; never guess dead URLs.
- **Prune ruthlessly**: Keep a tight list of 5–12 authoritative sources rather than an unread link dump.
