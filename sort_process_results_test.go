package main

import (
	"pafaul/despagettifier/source_file"
	"pafaul/despagettifier/tree"
	"testing"

	treesitter "github.com/tree-sitter/go-tree-sitter"
)

func goProcessResults(t *testing.T, code []byte) []source_file.SourceFileProcessResult {
	t.Helper()
	parser := treesitter.NewParser()
	defer parser.Close()
	lang := languages["go"]
	if err := parser.SetLanguage(lang.Language); err != nil {
		t.Fatal(err)
	}
	sf := source_file.SourceFile{Filename: "t.go", Code: code}
	tr := parser.Parse(sf.Code, nil)
	t.Cleanup(func() { tr.Close() })
	res, err := lang.Processor.ProcessSourceFile(tree.NewFromTreeSitter(tr.RootNode()), &sf)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func firstCol(t *testing.T, r source_file.SourceFileProcessResult) string {
	t.Helper()
	return firstOutputColumn(r.String())
}

func TestSortProcessResults_line(t *testing.T) {
	code := []byte(`package p

func zzz() {}
func aaa() {}
`)
	res := goProcessResults(t, code)
	dup := append([]source_file.SourceFileProcessResult(nil), res...)
	sortProcessResults(dup, SortLine)
	if len(dup) != 2 {
		t.Fatalf("len %d", len(dup))
	}
	// Earlier line (zzz) before later line (aaa)
	if firstCol(t, dup[0]) != "zzz" || firstCol(t, dup[1]) != "aaa" {
		t.Fatalf("line order: got %q then %q", firstCol(t, dup[0]), firstCol(t, dup[1]))
	}
}

func TestSortProcessResults_name(t *testing.T) {
	code := []byte(`package p

func zzz() {}
func aaa() {}
`)
	res := goProcessResults(t, code)
	dup := append([]source_file.SourceFileProcessResult(nil), res...)
	sortProcessResults(dup, SortName)
	if len(dup) != 2 {
		t.Fatalf("len %d", len(dup))
	}
	if firstCol(t, dup[0]) != "aaa" || firstCol(t, dup[1]) != "zzz" {
		t.Fatalf("name order: got %q then %q", firstCol(t, dup[0]), firstCol(t, dup[1]))
	}
}

func TestSortProcessResults_complexity(t *testing.T) {
	code := []byte(`package p

func low() {}

func high() {
	if true {
		if true {
			if true {
				return
			}
		}
	}
	return
}
`)
	res := goProcessResults(t, code)
	dup := append([]source_file.SourceFileProcessResult(nil), res...)
	sortProcessResults(dup, SortComplexity)
	if len(dup) != 2 {
		t.Fatalf("len %d", len(dup))
	}
	if dup[0].CyclomaticComplexity() < dup[1].CyclomaticComplexity() {
		t.Fatalf("want descending CC, got %d then %d",
			dup[0].CyclomaticComplexity(), dup[1].CyclomaticComplexity())
	}
}

func TestSortProcessResults_noneNoop(t *testing.T) {
	code := []byte(`package p
func b() {}
func a() {}
`)
	res := goProcessResults(t, code)
	orig0 := firstCol(t, res[0])
	dup := append([]source_file.SourceFileProcessResult(nil), res...)
	sortProcessResults(dup, SortNone)
	if firstCol(t, dup[0]) != orig0 {
		t.Fatalf("SortNone changed order")
	}
}
