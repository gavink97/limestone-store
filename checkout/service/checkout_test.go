package service_test

import (
	"cmp"
	"reflect"
	"slices"
	"testing"

	"github.com/gavink97/limestone-checkout/service"
	"github.com/gavink97/limestone-checkout/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var oldOrderItems = types.OrderItems{{
	ItemID:   bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	SKU:      "rendang-daging",
	Price:    new(41184),
	Quantity: 4,
}}

var newOrderItems = types.OrderItems{{
	ItemID:   bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	SKU:      "ayam-goreng",
	Price:    new(35464),
	Quantity: 8,
}}

func TestDiffOrderItems(t *testing.T) {
	expected := types.StockDeltas{{
		SKU:      "rendang-daging",
		Quantity: -4,
	}, {
		SKU:      "ayam-goreng",
		Quantity: 8,
	}}

	result := service.DiffOrderItems(oldOrderItems, newOrderItems)

	sortDeltas := func(a, b types.StockDelta) int {
		return cmp.Or(
			cmp.Compare(a.SKU, b.SKU),
			cmp.Compare(a.Quantity, b.Quantity),
		)
	}

	slices.SortFunc(expected, sortDeltas)
	slices.SortFunc(result, sortDeltas)

	if !reflect.DeepEqual(expected, result) {
		t.Errorf("expected: %v, received: %v", expected, result)
	}
}
