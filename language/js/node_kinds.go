package js

import "pafaul/despagettifier/node_kind"

var (
	functionDeclaration     node_kind.NodeKind = "function_declaration"
	identifier              node_kind.NodeKind = "identifier"
	andStatement            node_kind.NodeKind = "&&"
	orStatement             node_kind.NodeKind = "||"
	ifStatement             node_kind.NodeKind = "if_statement"
	returnStatement         node_kind.NodeKind = "return_statement"
	forStatement            node_kind.NodeKind = "for_statement"
	forInStatement          node_kind.NodeKind = "for_in_statement"
	whileStatement          node_kind.NodeKind = "while_statement"
	doStatement             node_kind.NodeKind = "do_statement"
	switchStatement         node_kind.NodeKind = "switch_statement"
	switchCase              node_kind.NodeKind = "switch_case"
	switchDefault           node_kind.NodeKind = "switch_default"
)
