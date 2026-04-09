# Go: cyclomatic complexity

Shared formula: `cyclomaticComplexity = decisionPoints - exitPoints + 2` (see [docs/cyclomatic-complexity.md](../../docs/cyclomatic-complexity.md)).

## What is analyzed

Each **function declaration** and each **method declaration** is one unit. The tree-sitter kinds are `function_declaration` and `method_declaration`.

## Decision points

Structural counts (inside the function’s AST subtree):

- `if_statement`
- `for_statement`
- `range_clause`
- `expression_switch_statement`
- `type_switch_statement`
- `select_statement`
- `expression_case`, `type_case`, and `communication_case` (one per case arm)
- Minus one per `default_case` (so default branches are not double-counted with case arms)

**Logical operators:** every `&&` and `||` in the following places adds to decision points:

- The `if` condition (`condition` field).
- The `for` header only: operators under the full `for_statement` minus operators that appear only inside the `body` subtree.
- The discriminant of both expression and type `switch` (`value` field).

## Exit points

Count of `return_statement` nodes in the function.

## Example (tests)

The `complexity_decision_rules` case in `go_test.go` expects **10** decision points, **2** exit points, and **10** cyclomatic complexity for the sample `complexity` function.
