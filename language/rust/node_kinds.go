package rust

import "pafaul/despagettifier/node_kind"

var (
	functionItem     node_kind.NodeKind = "function_item"
	identifier       node_kind.NodeKind = "identifier"
	ifExpression     node_kind.NodeKind = "if_expression"
	forExpression    node_kind.NodeKind = "for_expression"
	whileExpression  node_kind.NodeKind = "while_expression"
	loopExpression   node_kind.NodeKind = "loop_expression"
	matchExpression  node_kind.NodeKind = "match_expression"
	matchArm         node_kind.NodeKind = "match_arm"
	matchPattern     node_kind.NodeKind = "match_pattern"
	returnExpression node_kind.NodeKind = "return_expression"
	binaryExpression node_kind.NodeKind = "binary_expression"
	andStatement     node_kind.NodeKind = "&&"
	orStatement      node_kind.NodeKind = "||"
)
