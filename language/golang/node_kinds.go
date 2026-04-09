package golang

import "pafaul/despagettifier/node_kind"

var (
	functionDeclaration      node_kind.NodeKind = "function_declaration"
	methodDeclaration        node_kind.NodeKind = "method_declaration"
	identifier               node_kind.NodeKind = "identifier"
	fieldIdentifier          node_kind.NodeKind = "field_identifier"
	ifStatement              node_kind.NodeKind = "if_statement"
	forStatement             node_kind.NodeKind = "for_statement"
	rangeClause              node_kind.NodeKind = "range_clause"
	expressionSwitchStmt     node_kind.NodeKind = "expression_switch_statement"
	typeSwitchStmt           node_kind.NodeKind = "type_switch_statement"
	selectStatement          node_kind.NodeKind = "select_statement"
	expressionCase           node_kind.NodeKind = "expression_case"
	typeCase                 node_kind.NodeKind = "type_case"
	communicationCase        node_kind.NodeKind = "communication_case"
	defaultCase              node_kind.NodeKind = "default_case"
	returnStatement          node_kind.NodeKind = "return_statement"
	binaryExpression         node_kind.NodeKind = "binary_expression"
	andStatement             node_kind.NodeKind = "&&"
	orStatement              node_kind.NodeKind = "||"
)
