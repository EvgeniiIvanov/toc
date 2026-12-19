# Learning Record Format (`docs/learn/records/NNNN-<slug>.md`)

Learning records live in `docs/learn/records/` and use 4-digit sequential numbering: `0001-slug.md`, `0002-slug.md`, etc. Create `docs/learn/records/` lazily when the first record is earned.

They are the learning equivalent of Architectural Decision Records (ADRs): concise, decision-grade notes capturing what the user has genuinely mastered, stated prior knowledge, or corrected misconceptions so future sessions calibrate to the right Zone of Proximal Development.

All learning records must be written **strictly in English**.

## Template

```md
# {Short title of what was learned or established}

{1–3 sentences: what formal + practical insight was demonstrated (or what prior knowledge was established), and how it steers future modules.}
```

Keep most records to a single crisp paragraph.

## Optional Sections (Include Only When High-Signal)

- **Status**: `active` or `superseded by LR-NNNN` (when deeper understanding replaces an earlier mental model; never delete superseded records).
- **Evidence**: Concrete proof of mastery (e.g., solved an adversarial transfer problem, authored the core Go draft for `EpsilonClosure` handling cycles cleanly, identified why a regex fails on nested expressions).
- **Implications**: What no longer needs basic explanation, or what subtle follow-up concept is now unlocked.

## When to Write a Learning Record

Write a record **only** when at least one holds:
1. **Verified non-trivial mastery**: The user applied the concept accurately to a code draft, edge case, or engineering scenario.
2. **Disclosed prior knowledge**: The user states existing familiarity (record both the topic and claimed depth).
3. **Corrected misconception**: A subtle trap (e.g., confusing $\emptyset$ with $\{\varepsilon\}$, forgetting the implicit sink state in DFA minimization, assuming NFAs are slower to build than DFAs) was uncovered and resolved.
4. **Roadmap/focus shift**: Learning revealed a practical priority adjustment (cross-link `PLAN.md` and confirm with the user before updating `PLAN.md`).

Never write a record just because a topic was presented.
