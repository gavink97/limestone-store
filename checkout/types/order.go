package types

import (
	"encoding/json"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Order struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Items       OrderItems    `bson:"items,omitempty" json:"items,omitempty"`
	Total       int           `bson:"total,omitempty" json:"total,omitempty"`
	Status      string        `bson:"status,omitempty" json:"status,omitempty"`
	CreatedAt   bson.DateTime `bson:"created_at,omitempty" json:"create_at,omitempty"`
	LastUpdated bson.DateTime `bson:"last_updated,omitempty" json:"last_updated,omitempty"`
}

type Orders []Order

type OrderItem struct {
	ItemID   bson.ObjectID `bson:"item_id,omitempty" json:"item_id,omitempty"`
	SKU      string        `bson:"sku,omitempty" json:"sku,omitempty"`
	Price    *int          `bson:"price,omitempty" json:"price,omitempty"`
	Quantity int           `bson:"quantity,omitempty" json:"quantity,omitempty"`
}

type OrderItems []OrderItem

func (orders *Orders) UnmarshalJSON(data []byte) error {
	var arr []Order
	if err := json.Unmarshal(data, &arr); err == nil {
		*orders = arr
		return nil
	}

	var single Order
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}

	*orders = Orders{single}
	return nil
}
