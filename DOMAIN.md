# Configuration domain

PUAN finds valid solutions (aka configurations) from boolean choices.
Hard rules define valid combinations. User selections, preferences, and time rules help
the solver choose between them.

PUAN finds configurations (aka solutions) from Boolean choices. Hard rules constrain which are valid. Selections and preferences guide the solver.

The SDK turns this model into a binary integer linear program (ILP). Each variable is `0`
(inactive) or `1` (active).

## Core behavior

1. Add the primitive choices that can appear in a solution.
2. Join variables with expressions such as AND, OR, XOR, or implication.
3. Add requirements or preferences for expressions or primitives.
4. Build a ruleset and query it with an ordered list of selections.
5. Get a solution with the resulting primitive values.

Assumptions are hard rules. Selections are ranked requests. The program may ignore a request if it conflicts with a hard rule or a later selection. Later selections outrank earlier ones, and selections outrank preferreds.

The program seeks configurations with as few active choices as possible, while still respecting assumptions and satisfy selections.

When time is enabled, the program chooses exactly one allowed period. It prefers the earliest
valid period unless selections or assumptions require another.

## Logical expressions

Building an expression creates a derived variable with an ID. Building the expression does not enforce it; use `Assume` for that.

Some supported expressions are:

- **AND**: all variables are active.
- **OR**: at least one variable is active.
- **IMPLY**: when the condition is active, the consequence must be active.

## Querying for solutions

Query a pre-built ruleset with selection requests.

Some query capabilities are:

- A solution query solves one ordered selection list.
- A solutions-by-selection query solves each selection on its own.
- A many-solutions query solves each selection group on its own.

## Glossary

**Action**
: What a selection asks for. `ADD` asks for a variable to be selected; `REMOVE` asks for it to be removed.

**Assumption**
: A variable or expression that must be true. A time-bound assumption is required only in its
period.

**Composite selection**
: A primary variable and one or more sub-selections requested as one choice. For example, a package and
its content.

**Solution**
: A set of active and inactive primitive choices. Also called **configuration**.
A solution for a time-enabled ruleset has exactly one period.

**Dependent variable**
: A variable of an expression, or a primitive used in an expression assumption or preference.

**Support variable / derived variable**
: A variable that identifies an expression. It lets you join, assume, or prefer that expression, but it does not appear in solutions.

**Forbidden period**
: A time range the solver cannot choose within the ruleset's time window.

**Independent variable**
: A primitive not used in any expression.

**Period**
: A time range for assumptions and preferreds. The ruleset's time window is split into periods at
each time-rule boundary.

**Polyhedron**
: The ruleset written as linear limits, `A*x <= b`, over binary variables. This is the form sent to
the ILP solver.

**Preferreds**
: A soft request to make a variable or expression true. Hard rules and selections take priority. A
time-bound preferred applies only in its period.

**Primitive**
: A named Boolean choice, such as a package, item, option, or variant. Primitives are part of solutions.

**Ruleset**
: The built configuration model. It contains the rules, choices, preferences, and optional time
periods.

**Selectable variable**
: A primitive can be selected.

**Selections**
: Requests to add or remove primitives.

**Selection group**
: An ordered list of selections.

**Weights / objectives**
: Variables are assigned integer weights. The solver uses these to choose an optimal solution.
