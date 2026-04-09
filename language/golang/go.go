package golang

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
	functionDefinitions := activeTree.FilterTree(tree.FilterByNodeKind(functionDeclaration))
	methodDefinitions := activeTree.FilterTree(tree.FilterByNodeKind(methodDeclaration))

	functions := make([]*Func, 0, len(functionDefinitions)+len(methodDefinitions))
	for _, f := range functionDefinitions {
		functions = append(functions, NewFunc(f, sourceFile))
	}
	for _, m := range methodDefinitions {
		functions = append(functions, NewFunc(m, sourceFile))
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

	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(ifStatement))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(forStatement))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(rangeClause))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(expressionSwitchStmt))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(typeSwitchStmt))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(selectStatement))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(expressionCase))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(typeCase))
	decisionPoints += f.Root().CountInTree(tree.FilterByNodeKind(communicationCase))
	decisionPoints -= f.Root().CountInTree(tree.FilterByNodeKind(defaultCase))

	decisionPoints += f.countLogicalOperatorsInConditions()

	returnStatementCount := f.Root().CountInTree(tree.FilterByNodeKind(returnStatement))
	f.decisionPoints = decisionPoints
	f.exitPoints = returnStatementCount
}

func (f *Func) countLogicalOperatorsInConditions() int {
	logicalOperators := 0

	for _, ifNode := range f.Root().FilterTree(tree.FilterByNodeKind(ifStatement)) {
		condition := fieldByName(ifNode, "condition")
		logicalOperators += countLogicalOperators(condition)
	}

	for _, forNode := range f.Root().FilterTree(tree.FilterByNodeKind(forStatement)) {
		body := fieldByName(forNode, "body")
		forCount := countLogicalOperators(forNode)
		bodyCount := countLogicalOperators(body)
		if forCount > bodyCount {
			logicalOperators += forCount - bodyCount
		}
	}

	for _, switchNode := range f.Root().FilterTree(tree.FilterByNodeKind(expressionSwitchStmt)) {
		value := fieldByName(switchNode, "value")
		logicalOperators += countLogicalOperators(value)
	}

	for _, switchNode := range f.Root().FilterTree(tree.FilterByNodeKind(typeSwitchStmt)) {
		value := fieldByName(switchNode, "value")
		logicalOperators += countLogicalOperators(value)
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
		if firstIdentifier == nil {
			firstIdentifier = f.Root().FindFirstInTree(tree.FilterByNodeKind(fieldIdentifier))
		}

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
