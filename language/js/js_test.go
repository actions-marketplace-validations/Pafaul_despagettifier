package js

import (
	"pafaul/despagettifier/source_file"
	"pafaul/despagettifier/tree"
	"strings"
	"testing"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesitterjs "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
)

func parseJSCode(t *testing.T, code []byte) *tree.Tree {
	t.Helper()

	parser := treesitter.NewParser()
	t.Cleanup(func() {
		parser.Close()
	})

	if err := parser.SetLanguage(treesitter.NewLanguage(treesitterjs.Language())); err != nil {
		t.Fatalf("Could not set language, err: %v\n", err)
	}

	fileTree := parser.Parse(code, nil)
	t.Cleanup(func() {
		fileTree.Close()
	})

	return tree.NewFromTreeSitter(fileTree.RootNode())
}

func TestProcessor_ProcessSourceFile(t *testing.T) {
	tests := []struct {
		name           string
		code           string
		filename       string
		wantCount      int
		wantDecision   int
		wantExit       int
		wantComplexity int
		wantSubstr     string
	}{
		{
			name: "single_empty_function",
			code: `
function top() {}
`,
			filename:       "sample.js",
			wantCount:      1,
			wantDecision:   0,
			wantExit:       0,
			wantComplexity: 2,
			wantSubstr:     "",
		},
		{
			name: "complexity_if_for_switch",
			code: `
function complexity(a, b, xs, v) {
	if (a && b) {
		return 1;
	}
	for (let i = 0; i < 10 && a; i++) {
	}
	for (const x of xs) {
		void x;
	}
	switch (v) {
		case a:
			break;
		case b:
			break;
		default:
			break;
	}
	return 0;
}
`,
			filename:       "complexity.js",
			wantCount:      1,
			wantDecision:   7,
			wantExit:       2,
			wantComplexity: 7,
			wantSubstr:     "",
		},
		{
			name: "switch_only",
			code: `
function f(x) {
	switch (x) {
		case 1:
		case 2:
		default:
	}
}
`,
			filename:       "switch.js",
			wantCount:      1,
			wantDecision:   2,
			wantExit:       0,
			wantComplexity: 4,
			wantSubstr:     "",
		},
		{
			name: "string_contains_function_name",
			code: `
function namedFn() {
	return;
}
`,
			filename:       "named.js",
			wantCount:      1,
			wantDecision:   0,
			wantExit:       1,
			wantComplexity: 1,
			wantSubstr:     "namedFn",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sourceFile := &source_file.SourceFile{
				Filename: tt.filename,
				Code:     []byte(tt.code),
			}

			results, err := Processor{}.ProcessSourceFile(parseJSCode(t, []byte(tt.code)), sourceFile)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(results) != tt.wantCount {
				t.Fatalf("want %d analyzed function(s), got %d", tt.wantCount, len(results))
			}
			if tt.wantCount == 0 {
				return
			}

			r := results[0]
			if g := r.DecisionPoints(); g != tt.wantDecision {
				t.Fatalf("decision_points: want %d, got %d", tt.wantDecision, g)
			}
			if g := r.ExitPoints(); g != tt.wantExit {
				t.Fatalf("exit_points: want %d, got %d", tt.wantExit, g)
			}
			if g := r.CyclomaticComplexity(); g != tt.wantComplexity {
				t.Fatalf("cyclomatic_complexity: want %d, got %d", tt.wantComplexity, g)
			}
			if tt.wantSubstr != "" && !strings.Contains(r.String(), tt.wantSubstr) {
				t.Fatalf("String() should contain %q, got: %s", tt.wantSubstr, r.String())
			}
		})
	}
}
