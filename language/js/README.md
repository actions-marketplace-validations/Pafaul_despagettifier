# JavaScript: cyclomatic complexity

Shared formula: `cyclomaticComplexity = decisionPoints - exitPoints + 2` (see [docs/cyclomatic-complexity.md](../../docs/cyclomatic-complexity.md)).

## What is analyzed

Only **`function_declaration`** nodes are analyzed. Other forms (for example **arrow functions** assigned to variables, methods in object literals, or class methods) are not included unless the processor is extended to recognize those node kinds.

## Decision points

Structural counts (inside the function’s AST subtree):

- `if_statement`
- `for_statement`
- `for_in_statement`
- `while_statement`
- `do_statement`
- `switch_statement`
- `switch_case` (one per case)
- Minus one per `switch_default`

**Logical operators:** every `&&` and `||` in the following places adds to decision points:

- The `if` condition (`condition` field).
- `for` and `for_in` headers only: operators in the full loop node minus operators that appear only inside the `body` subtree (same header-vs-body idea as Go).
- `while` and `do` conditions (`condition` field).
- The `switch` discriminant (`value` field).

## Exit points

Count of `return_statement` nodes in the function.

## Example (tests)

The `complexity_if_for_switch` case in `js_test.go` expects **7** decision points, **2** exit points, and **7** cyclomatic complexity for the sample `complexity` function.
