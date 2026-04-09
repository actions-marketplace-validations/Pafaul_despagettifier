package golang

import (
	"pafaul/despagettifier/source_file"
	"pafaul/despagettifier/tree"
	"strings"
	"testing"

	treesitter "github.com/tree-sitter/go-tree-sitter"
	treesittergo "github.com/tree-sitter/tree-sitter-go/bindings/go"
)

func parseGoCode(t *testing.T, code []byte) *tree.Tree {
	t.Helper()

	parser := treesitter.NewParser()
	t.Cleanup(func() {
		parser.Close()
	})

	if err := parser.SetLanguage(treesitter.NewLanguage(treesittergo.Language())); err != nil {
		t.Fatalf("Could not set language, err: %v\n", err)
	}

	fileTree := parser.Parse(code, nil)
	t.Cleanup(func() {
		fileTree.Close()
	})

	return tree.NewFromTreeSitter(fileTree.RootNode())
}

func TestProcessor_ProcessSourceFile(t *testing.T) {
	dec := func(v int) *int { return &v }

	tests := []struct {
		name           string
		code           string
		filename       string
		wantCount      int
		wantDecision   *int
		wantExit       *int
		wantComplexity *int
		wantSubstr     string
	}{
		{
			name: "finds_functions_and_methods",
			code: `package p

func top() {}

type receiver struct{}

func (r receiver) method() {}
`,
			filename:  "sample.go",
			wantCount: 2,
		},
		{
			name: "complexity_decision_rules",
			code: `package p

func complexity(a, b bool, xs []int, v any, ch chan int) int {
	if a && b {
		return 1
	}

	for i := 0; i < 10 && a; i++ {
	}

	for _, x := range xs {
		_ = x
	}

	switch {
	case a || b:
	case a:
	default:
	}

	switch v.(type) {
	case int:
	default:
	}

	select {
	case <-ch:
	default:
	}

	return 0
}
`,
			filename:       "complexity.go",
			wantCount:      1,
			wantDecision:   dec(10),
			wantExit:       dec(2),
			wantComplexity: dec(10),
		},
		{
			name: "string_uses_method_name",
			code: `package p

type receiver struct{}

func (r receiver) methodName() {
	return
}
`,
			filename:       "named.go",
			wantCount:      1,
			wantDecision:   dec(0),
			wantExit:       dec(1),
			wantComplexity: dec(1),
			wantSubstr:     "methodName",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sourceFile := &source_file.SourceFile{
				Filename: tt.filename,
				Code:     []byte(tt.code),
			}

			results, err := Processor{}.ProcessSourceFile(parseGoCode(t, []byte(tt.code)), sourceFile)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(results) != tt.wantCount {
				t.Fatalf("want %d analyzed callable(s), got %d", tt.wantCount, len(results))
			}
			if tt.wantCount == 0 {
				return
			}

			if tt.wantDecision == nil {
				return
			}

			r := results[0]
			if g := r.DecisionPoints(); g != *tt.wantDecision {
				t.Fatalf("decision_points: want %d, got %d", *tt.wantDecision, g)
			}
			if g := r.ExitPoints(); g != *tt.wantExit {
				t.Fatalf("exit_points: want %d, got %d", *tt.wantExit, g)
			}
			if g := r.CyclomaticComplexity(); g != *tt.wantComplexity {
				t.Fatalf("cyclomatic_complexity: want %d, got %d", *tt.wantComplexity, g)
			}
			if tt.wantSubstr != "" && !strings.Contains(r.String(), tt.wantSubstr) {
				t.Fatalf("String() should contain %q, got: %s", tt.wantSubstr, r.String())
			}
		})
	}
}
