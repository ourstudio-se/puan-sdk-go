# PUAN SDK GO

SDK for configuration using ILP.

## Rules

- Code follows `STYLE.md`.
- Discuss architectural decisions (framework changes, major refactoring, system design) with the user before implementing them.
- Get explicit permission before replacing or rewriting an implementation.
- When something fails, fix the root cause. Verify every claim by running it, and say what you could not run.
- A failing test you did not write stays: fix the code, or raise the test with the user.
- For a bug fix, first add a focused regression test that fails.
- Ask before adding a dependency.

## Domain documents

`DOMAIN.md` explains the domain and its glossary.

## Code review guidelines

Be as concise as possible. One sentence is best, but many are fine if it is necessary.

1. State the problem
2. Why it matters
3. Suggested fix (snippet or specific action)

Example:
This could panic if the slice is empty. Consider adding a length check.
