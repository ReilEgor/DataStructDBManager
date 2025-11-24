package redBlack

import (
	"back-end/internal/models"
	"fmt"
	"math/rand"
	"time"
)

const (
	RED   = true
	BLACK = false
)

type RBTree struct {
	Root    *models.GraphNode
	NilNode *models.GraphNode
}

func NewRBTree() *RBTree {
	t := &RBTree{}
	t.NilNode = &models.GraphNode{Color: BLACK}
	t.NilNode.Parent = t.NilNode
	t.NilNode.Left = t.NilNode
	t.NilNode.Right = t.NilNode
	t.Root = t.NilNode
	return t
}
func (t *RBTree) LeftRotate(x *models.GraphNode) {
	y := x.Right
	x.Right = y.Left
	if y.Left != t.NilNode {
		y.Left.Parent = x
	}
	y.Parent = x.Parent

	if x.Parent == t.NilNode {
		t.Root = y
	} else if x == x.Parent.Left {
		x.Parent.Left = y
	} else {
		x.Parent.Right = y
	}

	y.Left = x
	x.Parent = y
}

func (t *RBTree) RightRotate(y *models.GraphNode) {
	x := y.Left
	y.Left = x.Right
	if x.Right != t.NilNode {
		x.Right.Parent = y
	}
	x.Parent = y.Parent

	if y.Parent == t.NilNode {
		t.Root = x
	} else if y == y.Parent.Right {
		y.Parent.Right = x
	} else {
		y.Parent.Left = x
	}

	x.Right = y
	y.Parent = x
}
func (t *RBTree) getGrandParent(node *models.GraphNode) *models.GraphNode {
	if node != t.NilNode && node.Parent != t.NilNode {
		return node.Parent.Parent
	}
	return t.NilNode
}
func (t *RBTree) getUncle(node *models.GraphNode) *models.GraphNode {
	g := t.getGrandParent(node)
	if g == t.NilNode {
		return t.NilNode
	}
	if node.Parent == g.Left {
		return g.Right
	}
	return g.Left
}

func (t *RBTree) getSibling(node *models.GraphNode) *models.GraphNode {
	if node == node.Parent.Left {
		return node.Parent.Right
	}
	return node.Parent.Left
}

func (t *RBTree) replaceNode(n, child *models.GraphNode) {
	child.Parent = n.Parent

	if n == n.Parent.Left {
		n.Parent.Left = child
	} else {
		n.Parent.Right = child
	}
}

func (t *RBTree) IsLeaf(node *models.GraphNode) bool {
	return node.Left == t.NilNode && node.Right == t.NilNode
}

func (t *RBTree) Minimum(node *models.GraphNode) *models.GraphNode {
	for node.Left != t.NilNode {
		node = node.Left
	}
	return node
}

func (t *RBTree) FillRandom(size int) {
	rand.Seed(time.Now().UnixNano())

	for i := 0; i < size; i++ {
		randomValue := rand.Intn(size) + 1
		randomData := fmt.Sprintf("%d", randomValue)
		t.Insert(randomValue, randomData)
	}
}

func (t *RBTree) GetTreeStats() (totalNodes, redNodes, blackNodes int) {
	return t.getStatsRecursive(t.Root)
}

func (t *RBTree) getStatsRecursive(node *models.GraphNode) (total, red, black int) {
	if node == t.NilNode {
		return 0, 0, 0
	}

	leftTotal, leftRed, leftBlack := t.getStatsRecursive(node.Left)
	rightTotal, rightRed, rightBlack := t.getStatsRecursive(node.Right)

	total = 1 + leftTotal + rightTotal
	red = leftRed + rightRed
	black = leftBlack + rightBlack

	if node.Color == RED {
		red++
	} else {
		black++
	}

	return total, red, black
}
