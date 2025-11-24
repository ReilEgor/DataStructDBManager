package models

type GraphNode struct {
	ID     int        `json:"id"`
	Data   string     `json:"data"`
	Color  bool       `json:"color"` // true for red, false for black
	Parent *GraphNode `json:"parent"`
	Left   *GraphNode `json:"left"`
	Right  *GraphNode `json:"right"`
}
type JsonNode struct {
	ID    int       `json:"id"`
	Data  string    `json:"data"`
	Color bool      `json:"color"`
	Left  *JsonNode `json:"left,omitempty"`
	Right *JsonNode `json:"right,omitempty"`
}
