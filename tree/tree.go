package tree

import (
	"pafaul/despagettifier/node_kind"

	treesitter "github.com/tree-sitter/go-tree-sitter"
)

type NodeFilter = func(node *treesitter.Node) bool

type Tree treesitter.Node

func NewFromTreeSitter(node *treesitter.Node) *Tree {
	return (*Tree)(node)
}

func (t *Tree) ToTreeSitterNode() *treesitter.Node {
	return (*treesitter.Node)(t)
}

func (t *Tree) FilterTree(filter NodeFilter) []*Tree {
	filteredEntities := make([]*Tree, 0, 1)

	stack := []*treesitter.Node{(*treesitter.Node)(t)}
	for len(stack) != 0 {
		el := stack[0]
		stack = stack[1:]
		if filter(el) {
			filteredEntities = append(filteredEntities, NewFromTreeSitter(el))
		}

		for _, child := range el.Children(el.Walk()) {
			stack = append(stack, &child)
		}
	}

	return filteredEntities
}

func (t *Tree) CountInTree(filter NodeFilter) int {
	count := 0

	stack := []*treesitter.Node{(*treesitter.Node)(t)}
	for len(stack) != 0 {
		el := stack[0]
		stack = stack[1:]
		if filter(el) {
			count++
		}

		for _, child := range el.Children(el.Walk()) {
			stack = append(stack, &child)
		}
	}

	return count
}

func (t *Tree) FindFirstInTree(filter NodeFilter) *Tree {
	stack := []*treesitter.Node{(*treesitter.Node)(t)}
	for len(stack) != 0 {
		el := stack[0]
		stack = stack[1:]
		if filter(el) {
			return NewFromTreeSitter(el)
		}

		for _, child := range el.Children(el.Walk()) {
			stack = append(stack, &child)
		}
	}

	return nil
}

func FilterByNodeKind(kind node_kind.NodeKind) NodeFilter {
	return func(node *treesitter.Node) bool {
		if node == nil {
			return false
		}
		return node_kind.NodeKind(node.Kind()) == kind
	}
}
