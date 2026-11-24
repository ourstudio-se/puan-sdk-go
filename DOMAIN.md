# Configuration domain

PUAN finds a valid configuration from Boolean choices, such as packages, items, and variants.
Hard rules define which combinations are valid. User selections, preferences, and time rules help
the solver choose between them.

The SDK turns this model into a binary integer linear program (ILP). Each variable is `0`
(inactive) or `1` (active). The solver uses weights to choose the best valid result.

## Core behavior

1. Add the primitive choices that can appear in a configuration.
2. Join variables with expressions such as AND, OR, XOR, or implication.
3. Use assumptions for required expressions and preferences for preferred expressions.
4. Build a ruleset and query it with an ordered list of selections.
5. Get a solution with the resulting primitive values.

Assumptions are hard rules. Selections are ranked requests, so the solver may ignore one that
conflicts with a hard rule or a later selection. Later selections have higher priority, and all
selections override preferences. Choices that were not requested tend toward `0`.

When time is enabled, the solver chooses exactly one allowed period. It prefers the earliest
valid period unless selections or query time bounds require another one.

## Logical expressions

Building an expression creates a derived variable and returns its ID. The variable is `1` when the
expression is true. Building the expression does not enforce it; use `Assume` for that.

- **AND**: all inputs are active.
- **OR**: at least one input is active.
- **NOT**: none of the inputs are active.
- **IMPLY**: when the condition is active, the consequence must be active.
- **XOR**: exactly one input is active.
- **ONE OR NONE**: at most one input is active.
- **EQUIVALENT**: both inputs have the same value.

## Query forms

- A solution query solves one ordered selection list.
- A solutions-by-selection query solves each selection on its own.
- A many-solutions query solves each selection group on its own.
- A next-solutions query adds each possible next selection to the current selections and solves
  each result on its own.

## Glossary

**Action**
: What a selection asks for. `ADD` asks for `1`; `REMOVE` asks for `0`.

**Assumption**
: A variable or expression that must be true. A time-bound assumption is required only in its
period.

**Composite selection**
: A primary variable and one or more sub-selections requested as one choice, such as a package and
a specific variant. A `REMOVE` action applies only to the primary variable.

**Configuration**
: A set of active and inactive primitive choices. The SDK returns it as a solution.

**Dependent variable**
: A variable used in an expression or assumption. The solver finds its value along with the other
dependent variables.

**Derived variable / support variable**
: An internal variable that shows whether an expression is true. It lets expressions be joined,
assumed, or preferred. It is not included in the returned solution.

**Forbidden period**
: A time range the solver cannot choose within the ruleset's time window.

**Independent variable**
: A primitive used in no rule. Its latest action is applied directly, without the solver. Its
value is `0` when it has no selection. It cannot be part of a composite selection.

**Period**
: A time range for assumptions and preferences. The ruleset's time window is split into periods at
each time-rule boundary, with forbidden ranges removed. A time-enabled solution activates exactly
one allowed period.

**Polyhedron**
: The ruleset written as linear limits, `A*x <= b`, over binary variables. This is the form sent to
the ILP solver.

**Preference**
: A soft request to make a variable or expression true. Hard rules and selections take priority. A
time-bound preference applies only in its period.

**Primitive**
: A named Boolean choice, such as a package, item, option, or variant. Primitives are the values
shown in configurations.

**Ruleset**
: The built configuration model. It contains the rules, choices, preferences, and optional time
periods.

**Selectable variable**
: A primitive that may be named in a selection. Internal derived and period variables are not
selectable.

**Selection**
: A ranked request to add or remove a selectable variable. Later selections take priority when
requests conflict, but they never override hard rules.

**Selection group**
: An ordered selection list solved as one unit. A batch query can solve several groups with the
same ruleset.

**Solution**
: A valid configuration stored as a map from primitive IDs to `0` or `1`. A time-enabled solution
also contains period variables to show the chosen period.
