package domain

import "errors"

var Invalid = errors.New("invalid archive")
var TooLarge = errors.New("archive limit")

type Conversation struct {
	ID, Title string
	Raw       []byte
	Nodes     []Message
}
type Message struct {
	Node     string   `json:"node"`
	Parent   *string  `json:"parent"`
	External string   `json:"external_id"`
	Role     string   `json:"role"`
	Body     string   `json:"body"`
	Created  *float64 `json:"created"`
	Raw      []byte   `json:"raw"`
}

// Null-message nodes are structural: a child may point at one.
func (c Conversation) ValidTree() bool {
	parents := map[string]*string{}
	for _, m := range c.Nodes {
		parents[m.Node] = m.Parent
	}
	done := map[string]bool{}
	for id := range parents {
		path := []string{}
		for !done[id] {
			p, ok := parents[id]
			if !ok || len(path) >= len(parents) {
				return false
			}
			path = append(path, id)
			if p == nil {
				break
			}
			id = *p
		}
		for _, k := range path {
			done[k] = true
		}
	}
	return len(parents) > 0
}
