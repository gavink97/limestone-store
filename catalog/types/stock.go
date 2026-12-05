package types

import "go.mongodb.org/mongo-driver/v2/bson"

type Stock struct {
	ID               bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	ItemID           bson.ObjectID `bson:"item_id,omitempty" json:"item_id,omitempty"`
	SKU              string        `bson:"sku,omitempty" json:"sku,omitempty"`
	Quantity         *int          `bson:"quantity,omitempty" json:"quantity,omitempty"`
	QuantityReserved *int          `bson:"quantity_reserved,omitempty" json:"quantity_reserved,omitempty"`
	LastUpdated      bson.DateTime `bson:"last_updated,omitempty" json:"last_updated,omitempty"`
}

type Stocklist []Stock

type Notification struct {
	NotificationType string    `json:"notification_type"`
	Stocklist        Stocklist `json:"stocklist"`
}
