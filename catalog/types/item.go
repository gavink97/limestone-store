package types

import (
	"encoding/json"
	"fmt"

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

func (it *Items) UnmarshalJSON(data []byte) error {
	var arr []Item
	if err := json.Unmarshal(data, &arr); err == nil {
		*it = arr
		return nil
	}

	var single Item
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}

	*it = Items{single}
	return nil
}

type ItemUpdate struct {
	SKU  string `json:"sku"`
	Item *Item  `json:"item,omitempty"`
}

type ItemUpdates []ItemUpdate

func (it *ItemUpdates) UnmarshalJSON(data []byte) error {
	var arr []ItemUpdate
	if err := json.Unmarshal(data, &arr); err == nil {
		*it = arr
		return nil
	}

	var single ItemUpdate
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}

	*it = ItemUpdates{single}
	return nil
}

func (iu *ItemUpdate) SKUUpdate() bool {
	if iu.Item.SKU == "" {
		return false
	}

	return iu.SKU != iu.Item.SKU
}

func (it Items) ToStockItems(results []any) (Stocklist, error) {
	if len(it) != len(results) {
		return nil, fmt.Errorf("invalid results length expected: %d, actual: %d", len(it), len(results))
	}

	inv := make(Stocklist, 0, len(it))

	for i, item := range it {
		id, ok := results[i].(bson.ObjectID)
		if !ok {
			return nil, fmt.Errorf("%s is not of type bson ObjectID", results[i])
		}

		inv = append(inv, Stock{
			ItemID: id,
			SKU:    item.SKU,
		})
	}

	return inv, nil
}
