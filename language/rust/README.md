# Rust: cyclomatic complexity

Shared formula: `cyclomaticComplexity = decisionPoints - exitPoints + 2` (see [docs/cyclomatic-complexity.md](../../docs/cyclomatic-complexity.md)).

## What is analyzed

Each **`function_item`** is one unit. That includes free functions and functions nested in `impl` blocks (see `TestProcessor_ProcessSourceFile_FindsFunctions` in `rust_test.go`).

## Decision points

Structural counts (inside the function’s AST subtree):

- `if_expression`
- `for_expression`
- `while_expression`
- `loop_expression`
- `match_arm` (one per arm; the enclosing `match` expression is not added as a separate top-level increment)

**Logical operators:** every `&&` and `||` in the following places adds to decision points:

- The `if` condition (`condition` field).
- The `while` condition (`condition` field).
- Match pattern guards: `condition` on `match_pattern` nodes.

Unlike Go and JavaScript, this backend does **not** apply a header-versus-body split for `for_expression` when counting logical operators inside `countLogicalOperatorsInConditions`.

## Exit points

Count of `return_expression` nodes in the function.

## Example (tests)

The `RustDecisionRules` test in `rust_test.go` expects **11** decision points, **2** exit points, and **11** cyclomatic complexity for the sample `complexity` function.
