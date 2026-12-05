package types

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Item struct {
	ID          bson.ObjectID     `bson:"_id,omitempty" json:"id,omitempty"`
	SKU         string            `bson:"sku,omitempty" json:"sku,omitempty"`
	Name        string            `bson:"name,omitempty" json:"name,omitempty"`
	Desc        string            `bson:"desc,omitempty" json:"desc,omitempty"`
	Price       int               `bson:"price,omitempty" json:"price,omitempty"`
	Category    string            `bson:"category,omitempty" json:"category,omitempty"`
	Attributes  map[string]string `bson:"attributes,omitempty" json:"attributes,omitempty"`
	IsActive    bool              `bson:"is_active,omitempty" json:"is_active,omitempty"`
	CreatedAt   bson.DateTime     `bson:"created_at,omitempty" json:"create_at,omitempty"`
	LastUpdated bson.DateTime     `bson:"last_updated,omitempty" json:"last_updated,omitempty"`
}

type Items []Item
