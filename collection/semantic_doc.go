package collection

import "time"

type SemanticDoc struct {
	PostID    string    `json:"post_id"`
	Text      string    `json:"text"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	Embedding []float32 `json:"embedding"`
}
