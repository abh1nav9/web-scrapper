package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ScrapeResult struct {
	Title       string   `bson:"title,omitempty" json:"title,omitempty"`
	Description string   `bson:"description,omitempty" json:"description,omitempty"`
	Links       []string `bson:"links,omitempty" json:"links,omitempty"`
}

type Job struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	URL       string        `bson:"url" json:"url"`
	Status    string        `bson:"status" json:"status"`
	Result    *ScrapeResult `bson:"result,omitempty" json:"result,omitempty"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at" json:"updated_at"`
}
