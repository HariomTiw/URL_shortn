package models

import "time"

type URLData struct {
	ID          string    `bson:"_id,omitempty" json:"id,omitempty"`
	OriginalURL string    `bson:"original_url" json:"original_url"`
	ShortURL    string    `bson:"short_url" json:"short_url"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
}
