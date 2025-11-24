package redBlack

import (
	"back-end/internal/models"
)

func (t *RBTree) Insert(id int, data string) {
	newNode := &models.GraphNode{
		ID:     id,
		Data:   data,
		Color:  RED,
		Left:   t.NilNode,
		Right:  t.NilNode,
		Parent: t.NilNode,
	}

	var parent *models.GraphNode = t.NilNode
	current := t.Root

	for current != t.NilNode {
		parent = current
		if id < current.ID {
			current = current.Left
		} else if id > current.ID {
			current = current.Right
		} else {
			current.Data = data
			return
		}
	}

	newNode.Parent = parent
	if parent == t.NilNode {
		t.Root = newNode
	} else if id < parent.ID {
		parent.Left = newNode
	} else {
		parent.Right = newNode
	}

	t.insertCase1(newNode)
}
func (t *RBTree) FindNode(id int) *models.GraphNode {
	curr := t.Root
	for curr != t.NilNode {
		if id == curr.ID {
			return curr
		} else if id < curr.ID {
			curr = curr.Left
		} else {
			curr = curr.Right
		}
	}
	return t.NilNode
}

func (t *RBTree) insertCase1(node *models.GraphNode) {
	if node.Parent == t.NilNode {
		node.Color = BLACK
	} else {
		t.insertCase2(node)
	}
}

func (t *RBTree) insertCase2(node *models.GraphNode) {
	if node.Parent.Color == BLACK {
		return
	}
	t.insertCase3(node)
}

func (t *RBTree) insertCase3(node *models.GraphNode) {
	uncle := t.getUncle(node)
	if uncle != t.NilNode && uncle.Color == RED {
		node.Parent.Color = BLACK
		uncle.Color = BLACK
		grand := t.getGrandParent(node)
		grand.Color = RED
		t.insertCase1(grand)
	} else {
		t.insertCase4(node)
	}
}
func (t *RBTree) insertCase4(node *models.GraphNode) {
	parent := node.Parent
	grand := t.getGrandParent(node)

	var newNode *models.GraphNode = node

	if node == parent.Right && parent == grand.Left {
		t.LeftRotate(parent)
		newNode = parent
	} else if node == parent.Left && parent == grand.Right {
		t.RightRotate(parent)
		newNode = parent
	} else {
		newNode = node
	}

	t.insertCase5(newNode)
}

func (t *RBTree) insertCase5(node *models.GraphNode) {
	parent := node.Parent
	grand := parent.Parent

	parent.Color = BLACK
	grand.Color = RED

	if node == parent.Left {
		t.RightRotate(grand)
	} else {
		t.LeftRotate(grand)
	}
}

func (t *RBTree) RemoveNode(n *models.GraphNode) {

	var child, target *models.GraphNode
	target = n

	if !t.IsLeaf(n.Left) && !t.IsLeaf(n.Right) {
		s := t.Minimum(n.Right)

		n.ID = s.ID
		n.Data = s.Data

		target = s
	}

	if t.IsLeaf(target.Left) {
		child = target.Right
	} else {
		child = target.Left
	}

	if target.Parent == t.NilNode {
		t.Root = child
		child.Parent = t.NilNode
		if target.Color == BLACK {
			if child.Color == RED {
				child.Color = BLACK
			}
		}
		return
	}

	t.replaceNode(target, child)

	if target.Color == BLACK {
		if child.Color == RED {
			child.Color = BLACK
		} else {
			t.deleteCase1(child)
		}
	}
}

func (t *RBTree) deleteOneChild(n *models.GraphNode) {
	var child *models.GraphNode
	if t.IsLeaf(n.Right) {
		child = n.Left
	} else {
		child = n.Right
	}

	t.replaceNode(n, child)

	if n.Color == BLACK {
		if child.Color == RED {
			child.Color = BLACK
		} else {
			t.deleteCase1(child)
		}
	}
}

func (t *RBTree) deleteCase1(n *models.GraphNode) {
	if n.Parent == t.NilNode {
		t.deleteCase2(n)
	}
}

func (t *RBTree) deleteCase2(n *models.GraphNode) {
	s := t.getSibling(n)

	if s.Color == RED {
		n.Parent.Color = RED
		s.Color = BLACK
		if n == n.Parent.Left {
			t.LeftRotate(n.Parent)
		} else {
			t.RightRotate(n.Parent)
		}
	}
	t.deleteCase3(n)
}

func (t *RBTree) deleteCase3(n *models.GraphNode) {
	s := t.getSibling(n)
	if n.Parent.Color == BLACK &&
		s.Color == BLACK &&
		s.Left.Color == BLACK &&
		s.Right.Color == BLACK {

		s.Color = RED
		t.deleteCase1(n.Parent)
	} else {
		t.deleteCase4(n)
	}
}

func (t *RBTree) deleteCase4(n *models.GraphNode) {
	s := t.getSibling(n)
	if n.Parent.Color == RED &&
		s.Color == BLACK &&
		s.Left.Color == BLACK &&
		s.Right.Color == BLACK {

		s.Color = RED
		n.Parent.Color = BLACK
		return //TODO
	} else {
		t.deleteCase5(n)
	}
}
func (t *RBTree) deleteCase5(n *models.GraphNode) {
	s := t.getSibling(n)

	if s.Color == BLACK {
		if n == n.Parent.Left &&
			s.Right.Color == BLACK &&
			s.Left.Color == RED {
			s.Color = RED
			s.Left.Color = BLACK
			t.RightRotate(s)
		} else if n == n.Parent.Right &&
			s.Left.Color == BLACK &&
			s.Right.Color == RED {
			s.Color = RED
			s.Right.Color = BLACK
			t.LeftRotate(s)
		}
	}
	t.deleteCase6(n)
}

func (t *RBTree) deleteCase6(n *models.GraphNode) {
	s := t.getSibling(n)

	s.Color = n.Parent.Color
	n.Parent.Color = BLACK

	if n == n.Parent.Left {
		s.Right.Color = BLACK
		t.LeftRotate(n.Parent)
	} else {
		s.Left.Color = BLACK
		t.RightRotate(n.Parent)

	}
}
