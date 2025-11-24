package redBlack

import (
	"back-end/internal/models"
	"encoding/json"
)

func (t *RBTree) MarshalJSON() ([]byte, error) {
	if t.Root == t.NilNode {
		return []byte("null"), nil
	}
	rootJson := t.ToJsonNode(t.Root)
	return json.Marshal(rootJson)
}

func (t *RBTree) ToJsonNode(node *models.GraphNode) *models.JsonNode {
	if node == t.NilNode {
		return nil
	}
	return &models.JsonNode{
		ID:    node.ID,
		Data:  node.Data,
		Color: node.Color,
		Left:  t.ToJsonNode(node.Left),
		Right: t.ToJsonNode(node.Right),
	}
}

func (t *RBTree) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		t.Root = t.NilNode
		return nil
	}

	var rootJson *models.JsonNode = nil
	if err := json.Unmarshal(data, &rootJson); err != nil {
		return err
	}

	t.Root = t.fromJsonNode(rootJson)
	if t.Root != t.NilNode {
		t.restoreParents(t.Root, t.NilNode)
	}
	return nil
}

func (t *RBTree) fromJsonNode(jn *models.JsonNode) *models.GraphNode {
	if jn == nil {
		return t.NilNode
	}
	node := &models.GraphNode{
		ID:     jn.ID,
		Data:   jn.Data,
		Color:  jn.Color,
		Parent: t.NilNode,
		Left:   t.fromJsonNode(jn.Left),
		Right:  t.fromJsonNode(jn.Right),
	}
	return node
}

func (t *RBTree) restoreParents(node, parent *models.GraphNode) {
	if node == t.NilNode || node == nil {
		return
	}
	node.Parent = parent
	t.restoreParents(node.Left, node)
	t.restoreParents(node.Right, node)
}
