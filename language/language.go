package language

import (
	"pafaul/despagettifier/source_file"
	"pafaul/despagettifier/tree"
	"strings"

	treesitter "github.com/tree-sitter/go-tree-sitter"
)

type Language struct {
	Extension string
	Language  *treesitter.Language
	Processor SourceFileProcessor
}

func (l *Language) SuitableFilename(filename string) bool {
	return strings.HasSuffix(filename, l.Extension)
}

type SourceFileProcessor interface {
	ProcessSourceFile(activeTree *tree.Tree, sourceFile *source_file.SourceFile) ([]source_file.SourceFileProcessResult, error)
}
