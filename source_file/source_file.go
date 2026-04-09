package source_file

import (
	"fmt"
	"pafaul/despagettifier/tree"

	treesitter "github.com/tree-sitter/go-tree-sitter"
)

type SourceFile struct {
	Filename string
	Code     []byte
}

func (sf *SourceFile) FormatPointInSource(point treesitter.Point) string {
	return fmt.Sprintf("%v:%d:%d", sf.Filename, point.Row+1, point.Column+1)
}

func (sf *SourceFile) String() string {
	return sf.Filename
}

type SourceFileProcessResult interface {
	fmt.Stringer
	SourceFile() *SourceFile
	Root() *tree.Tree
	DecisionPoints() int
	ExitPoints() int
	CyclomaticComplexity() int
}
