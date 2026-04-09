package main

import (
	"pafaul/despagettifier/source_file"
	"sort"
	"strings"

	treesitter "github.com/tree-sitter/go-tree-sitter"
)

func sortProcessResults(res []source_file.SourceFileProcessResult, mode SortMode) {
	if mode == SortNone || len(res) < 2 {
		return
	}

	switch mode {
	case SortComplexity:
		sort.Slice(res, func(i, j int) bool {
			ci := res[i].CyclomaticComplexity()
			cj := res[j].CyclomaticComplexity()
			if ci != cj {
				return ci > cj
			}
			return sourceLocationLess(res[i], res[j])
		})
	case SortLine:
		sort.Slice(res, func(i, j int) bool {
			return sourceLocationLess(res[i], res[j])
		})
	case SortName:
		sort.Slice(res, func(i, j int) bool {
			ni := firstOutputColumn(res[i].String())
			nj := firstOutputColumn(res[j].String())
			if ni != nj {
				return ni < nj
			}
			return sourceLocationLess(res[i], res[j])
		})
	}
}

func firstOutputColumn(s string) string {
	if i := strings.Index(s, " | "); i >= 0 {
		return s[:i]
	}
	return s
}

// sourceLocationLess orders by source file path, then start position within the file.
// With a single file, it matches row/column order only.
func sourceLocationLess(a, b source_file.SourceFileProcessResult) bool {
	fa := a.SourceFile().Filename
	fb := b.SourceFile().Filename
	if fa != fb {
		return fa < fb
	}
	pa := a.Root().ToTreeSitterNode().StartPosition()
	pb := b.Root().ToTreeSitterNode().StartPosition()
	return pointLess(pa, pb)
}

func pointLess(a, b treesitter.Point) bool {
	if a.Row != b.Row {
		return a.Row < b.Row
	}
	return a.Column < b.Column
}
