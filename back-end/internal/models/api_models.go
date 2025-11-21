package models

type GraphNode struct {
	ID     int        `json:"id"`
	Data   string     `json:"data"`
	Color  bool       `json:"color"`
	Parent *GraphNode `json:"parent"`
	Left   *GraphNode `json:"left"`
	Right  *GraphNode `json:"right"`
}
