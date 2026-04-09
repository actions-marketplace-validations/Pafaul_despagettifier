package rust

import (
	"fmt"
	"pafaul/despagettifier/language"
	"pafaul/despagettifier/source_file"
	"pafaul/despagettifier/tree"
	"strings"
)

type Processor struct{}

var _ language.SourceFileProcessor = (*Processor)(nil)

func (p Processor) ProcessSourceFile(activeTree *tree.Tree, sourceFile *source_file.SourceFile) ([]source_file.SourceFileProcessResult, error) {
	functionDefinitions := activeTree.FilterTree(tree.FilterByNodeKind(functionItem))

	functions := make([]*Func, len(functionDefinitions))
	for i, f := range functionDefinitions {
		functions[i] = NewFunc(f, sourceFile)
	}

	for _, f := range functions {
		f.Analyze()
	}

	res := make([]source_file.SourceFileProcessResult, len(functions))
	for i, f := range functions {
		res[i] = source_file.SourceFileProcessResult(f)
	}

	return res, nil
}

type Func struct {
	root           *tree.Tree
	sourceFile     *source_file.SourceFile
	decisionPoints int
	exitPoints     int
}

func NewFunc(root *tree.Tree, sourceFile *source_file.SourceFile) *Func {
	return &Func{root, sourceFile, 0, 0}
}

var _ source_file.SourceFileProcessResult = (*Func)(nil)

func (f *Func) SourceFile() *source_file.SourceFile {
	return f.sourceFile
}

func (f *Func) Root() *tree.Tree {
	return f.root
}

func (f *Func) Analyze() {
	decisionPoints := 0

	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(ifExpression))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(forExpression))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(whileExpression))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(loopExpression))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(matchArm))
	decisionPoints += f.countLogicalOperatorsInConditions()

	returnStatementCount := f.Root().CountInTree(tree.FilterByNodeKind(returnExpression))

	f.decisionPoints = decisionPoints
	f.exitPoints = returnStatementCount
}

func (f *Func) countLogicalOperatorsInConditions() int {
	logicalOperators := 0

	for _, ifNode := range f.Root().FilterTree(tree.FilterByNodeKind(ifExpression)) {
		condition := fieldByName(ifNode, "condition")
		logicalOperators += countLogicalOperators(condition)
	}

	for _, whileNode := range f.Root().FilterTree(tree.FilterByNodeKind(whileExpression)) {
		condition := fieldByName(whileNode, "condition")
		logicalOperators += countLogicalOperators(condition)
	}

	for _, pattern := range f.Root().FilterTree(tree.FilterByNodeKind(matchPattern)) {
		condition := fieldByName(pattern, "condition")
		logicalOperators += countLogicalOperators(condition)
	}

	return logicalOperators
}

func countLogicalOperators(t *tree.Tree) int {
	if t == nil {
		return 0
	}
	andCount := t.CountInTree(tree.FilterByNodeKind(andStatement))
	orCount := t.CountInTree(tree.FilterByNodeKind(orStatement))
	return andCount + orCount
}

func fieldByName(t *tree.Tree, fieldName string) *tree.Tree {
	if t == nil {
		return nil
	}

	node := t.ToTreeSitterNode().ChildByFieldName(fieldName)
	if node == nil {
		return nil
	}

	return tree.NewFromTreeSitter(node)
}

func (f *Func) DecisionPoints() int {
	return f.decisionPoints
}

func (f *Func) ExitPoints() int {
	return f.exitPoints
}

func (f *Func) CyclomaticComplexity() int {
	return f.decisionPoints - f.exitPoints + 2
}

func (f *Func) String() string {
	functionName := strings.Builder{}

	nameNode := f.Root().ToTreeSitterNode().ChildByFieldName("name")
	switch {
	case nameNode != nil:
		functionName.WriteString(nameNode.Utf8Text(f.SourceFile().Code))
	default:
		firstIdentifier := f.Root().FindFirstInTree(tree.FilterByNodeKind(identifier))
		if firstIdentifier != nil {
			functionName.WriteString(firstIdentifier.ToTreeSitterNode().Utf8Text(f.SourceFile().Code))
		} else {
			functionName.WriteString("anonymous")
		}
	}

	return fmt.Sprintf(
		"%v | %v | %d | %d | %d",
		functionName.String(),
		f.SourceFile().FormatPointInSource(f.Root().ToTreeSitterNode().StartPosition()),
		f.decisionPoints,
		f.exitPoints,
		f.CyclomaticComplexity(),
	)
}
