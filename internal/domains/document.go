package domains

import "time"

type Document struct {
	ID         int        `json:"id"`
	DocumentID string     `json:"document_id"`
	EntityType string     `json:"entity_type"`
	CreatedAt  time.Time  `json:"created_at"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`
}

type ClassifyRequest struct {
	Text string `json:"text"`
}

type ClassifyResponse struct {
	Message    string `json:"message"`
	DocumentID string `json:"document_id"`
	EntityType string `json:"entity_type"`
}
