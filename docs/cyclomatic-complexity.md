# Cyclomatic complexity in this tool

## Classic background

**Cyclomatic complexity** (McCabe) measures structural branching in a program, often described as the number of linearly independent paths through a routine. Higher values suggest more decision logic and harder testing or maintenance.

This project does **not** claim to reproduce the textbook control-flow graph formula edge-for-edge. It uses a consistent, AST-driven definition that is easy to reproduce from the parsed tree.

## Formula used here

For every analyzed function (or method), the tool computes:

```text
cyclomaticComplexity = decisionPoints - exitPoints + 2
```

- **Decision points** — Counts of specific control-flow-related tree-sitter nodes inside the function body, plus additional `&&` and `||` operators in selected conditions (see per-language READMEs). Each construct adds one decision where the implementation counts it.
- **Exit points** — The number of `return` nodes in that function. Returns are subtracted so the running total stays tied to how the analyzer tallies decisions versus explicit exits.

With no branching and no `return`, both tallies are zero and complexity is **2**, which matches this tool’s baseline for an empty or trivial function.

## Flow

```mermaid
flowchart LR
  parse[Parse source with tree-sitter]
  units[Collect function units per language]
  analyze[Analyze each unit]
  dec[Count decision points and logical ops]
  ex[Count exit points]
  cc["CC = decisions - exits + 2"]
  parse --> units --> analyze
  analyze --> dec
  analyze --> ex
  dec --> cc
  ex --> cc
```

## Per-language rules

The exact node kinds and where `&&` / `||` are counted differ by language:

- [Go](../language/golang/README.md)
- [JavaScript](../language/js/README.md)
- [Rust](../language/rust/README.md)
