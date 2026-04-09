package rust

import (
	"pafaul/despagettifier/source_file"
	"pafaul/despagettifier/tree"
	"strings"
	"testing"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterrust "github.com/tree-sitter/tree-sitter-rust/bindings/go"
)

func parseRustCode(t *testing.T, code []byte) *tree.Tree {
	t.Helper()

	parser := treesitter.NewParser()
	t.Cleanup(func() {
		parser.Close()
	})

	if err := parser.SetLanguage(treesitter.NewLanguage(treesitterrust.Language())); err != nil {
		t.Fatalf("Could not set language, err: %v\n", err)
	}

	fileTree := parser.Parse(code, nil)
	t.Cleanup(func() {
		fileTree.Close()
	})

	return tree.NewFromTreeSitter(fileTree.RootNode())
}

func TestProcessor_ProcessSourceFile_FindsFunctions(t *testing.T) {
	code := []byte(`fn top() {}

impl T {
    fn method(&self) {}
}
`)

	sourceFile := &source_file.SourceFile{
		Filename: "sample.rs",
		Code:     code,
	}

	results, err := Processor{}.ProcessSourceFile(parseRustCode(t, code), sourceFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 analyzed functions, got %d", len(results))
	}
}

func TestFunc_Analyze_RustDecisionRules(t *testing.T) {
	code := []byte(`fn complexity(x: i32, flag: bool) -> i32 {
    if flag && x > 0 {
        return 1;
    }

    while flag || x > 2 {
        break;
    }

    for i in 0..x {
        if i > 10 {
            break;
        }
    }

    loop {
        break;
    }

    let out = match x {
        0 => 0,
        1 | 2 if flag && x > 1 => 1,
        _ => 2,
    };

    return out;
}
`)

	sourceFile := &source_file.SourceFile{
		Filename: "complexity.rs",
		Code:     code,
	}

	results, err := Processor{}.ProcessSourceFile(parseRustCode(t, code), sourceFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected exactly one result, got %d", len(results))
	}

	result := results[0]
	if result.DecisionPoints() != 11 {
		t.Fatalf("decision_points | expected: %d, received: %d", 11, result.DecisionPoints())
	}
	if result.ExitPoints() != 2 {
		t.Fatalf("exit_points | expected: %d, received: %d", 2, result.ExitPoints())
	}
	if result.CyclomaticComplexity() != 11 {
		t.Fatalf("cyclomatic_complexity | expected: %d, received: %d", 11, result.CyclomaticComplexity())
	}
}

func TestFunc_String_UsesFunctionName(t *testing.T) {
	code := []byte(`fn named_function() {
    return;
}
`)

	sourceFile := &source_file.SourceFile{
		Filename: "named.rs",
		Code:     code,
	}

	results, err := Processor{}.ProcessSourceFile(parseRustCode(t, code), sourceFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected one function result, got %d", len(results))
	}

	if !strings.Contains(results[0].String(), "named_function") {
		t.Fatalf("expected function name in output, got: %s", results[0].String())
	}
}
