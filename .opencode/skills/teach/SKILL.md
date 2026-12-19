---
name: Teach
description: Stateful teaching skill for Theory of Computation in software development. Builds visual interactive HTML lessons, reference cheat sheets, and learning records under docs/learn/.
---

The user wants to learn or deepen a Theory of Computation (TOC) concept and understand **how to apply it in real software development**. This is a **stateful multi-session workflow** persisted inside `docs/learn/`.

## Repository Rules (Mandatory)

- **English-only files**: Even if the user prompts or discusses in Russian, every file written to `docs/learn/` (`.html`, `.css`, `.js`, `.md`) must be written **strictly in English**.
- **Mission source of truth**: Read `PLAN.md` first. `PLAN.md` defines the overarching mission (applying TOC in real software development while building the Go Mini-Language Pipeline). Do not create a duplicate `MISSION.md` in the repository root.
- **No Go implementation leaks**: Teaching artifacts live exclusively under `docs/learn/`. Never write Go production packages or tests directly from this skill; Go implementation follows the normal `orchestrator` $\rightarrow$ `implementor` flow.

## Teaching Workspace (`docs/learn/`)

Create directories lazily under `docs/learn/` as artifacts are earned:

- `docs/learn/RESOURCES.md`: Curated, high-trust primary sources (e.g., Russ Cox's *Regular Expression Matching* articles, Sipser, Hopcroft/Motwani/Ullman, Go's `regexp/syntax` design notes). Follow [RESOURCES-FORMAT.md](./RESOURCES-FORMAT.md).
- `docs/learn/records/NNNN-<slug>.md`: **Learning Records** (the learning equivalent of ADRs). Capture *verified* insights, prior knowledge, and corrected misconceptions to calculate the user's Zone of Proximal Development (ZPD). Follow [LEARNING-RECORD-FORMAT.md](./LEARNING-RECORD-FORMAT.md).
- `docs/learn/lessons/NNNN-<slug>.html`: **Interactive HTML Lessons** (`0001-...`, `0002-...`). Each lesson is a short, focused HTML page teaching **one tightly-scoped TOC concept and its concrete engineering application**.
- `docs/learn/reference/*.html`: Compressed, high-density quick-reference documents (e.g., `glossary.html`, `chomsky-engineering-matrix.html`, `automata-invariants.html`). Designed for fast lookup and printing.
- `docs/learn/assets/*`: Shared reusable stylesheet (`style.css`), interactive quiz widget (`quiz.js`), and SVG automata/stack diagram helpers. Reuse components across lessons; never duplicate shared CSS/JS inline once an asset exists.
- `docs/learn/NOTES.md`: Working notes on the user's teaching preferences and pacing.

## Pedagogy: Fluency vs. Storage Strength

Distinguish sharply between:
- **Fluency strength**: Feeling that an explanation makes sense right now (often an illusion of mastery).
- **Storage strength**: Durable retention and the ability to transfer the formal model to unfamiliar engineering problems weeks later.

Optimize for **storage strength**:
1. **Low friction for Knowledge acquisition**: Keep prose crisp, concrete, and visual (Tufte-inspired layout, inline SVG state machines, side-by-side formal notation $\leftrightarrow$ engineering meaning) so working memory is spent on insight, not decoding walls of text.
2. **Desirable difficulty for Skill retention**:
   - **Retrieval practice**: Ask the user to predict transitions, spot broken invariants, or classify real dev problems from memory before revealing answers.
   - **Interleaving**: Mix earlier topics into new quizzes (e.g., in Module 3 or 4, include scenarios where a simple DFA or NFA from Modules 1–2 *is* actually the right tool alongside scenarios where it fails).
   - **Engineering Transfer**: Every lesson must include at least one realistic software engineering scenario (e.g., ReDoS outage, API router blowup, refactoring complex regexes safely, parsing nested DSL filters, sandboxing Turing-complete configs).

## Authoring a Lesson (`docs/learn/lessons/NNNN-<slug>.html`)

1. **Determine the ZPD**:
   - Read `PLAN.md`, existing files in `docs/learn/records/`, and `docs/learn/NOTES.md`.
   - Pick one high-leverage step that sits just beyond verified understanding.
2. **Ground in Trusted Sources**:
   - Populate or consult `docs/learn/RESOURCES.md`.
   - **Citation rule**: Only cite external URLs you have verified/opened via `webfetch` in the current session (or already verified in `docs/learn/RESOURCES.md`), plus concrete references to local files in this repository once code exists. Never fabricate citations.
3. **Reuse Assets First**:
   - Inspect `docs/learn/assets/`. The very first lesson must establish `docs/learn/assets/style.css` (clean typography, clear math/tuple formatting, print-friendly light/neutral theme) and `docs/learn/assets/quiz.js` (instant client-side feedback).
4. **Structure Every Lesson Tightly** (completable in 5–10 minutes):
   - **Engineering Hook**: A concrete production problem or failure mode that motivates the formal model.
   - **Formal Core + Visual Diagram**: Exact mathematical definition paired with an inline SVG diagram or interactive step-through table (e.g., $\varepsilon$-closure trace, powerset table, Myhill–Nerode partition table, Pumping split explorer, PDA stack trace).
   - **Interactive Check / Quiz (Immediate Feedback)**:
     - Keep all answer choices roughly **equal in word and character count** so length never gives away the right answer.
     - Vary the index of the correct option across questions.
     - Explain *why* each wrong distractor fails when clicked.
   - **Primary Source & Cross-Links**: Link to relevant `docs/learn/reference/*.html` cheat sheets, earlier lessons, and one recommended primary reading.
   - **Follow-Up Prompt**: End with 1–2 sharp reflection questions inviting the user to reply in OpenCode (or run `/grill`) to earn a Learning Record.

## Updating Reference Docs & Learning Records

- Update or create a `docs/learn/reference/*.html` cheat sheet whenever new canonical notation, invariants, or engineering decision rules are introduced (especially `glossary.html` and `chomsky-engineering-matrix.html`).
- **Do not write a Learning Record merely because a lesson was generated.** Coverage is not learning. Write `docs/learn/records/NNNN-<slug>.md` only when the user *demonstrates* understanding (by answering transfer questions, completing a User Draft in Go, or catching an invariant flaw).
