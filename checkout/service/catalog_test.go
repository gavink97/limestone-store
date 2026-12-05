package service_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/gavink97/limestone-checkout/mocks"
	"github.com/gavink97/limestone-checkout/service"
	"github.com/gavink97/limestone-checkout/types"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

var sampleItems = types.Items{{
	ID:          bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	SKU:         "rendang-daging",
	Name:        "Rendang Daging",
	Desc:        "beef rendang",
	Price:       41184,
	Category:    "food",
	Attributes:  map[string]string{"dish": "main", "menu": "favorite"},
	IsActive:    true,
	CreatedAt:   bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
	LastUpdated: bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}, {
	ID:          bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	SKU:         "ayam-goreng",
	Name:        "Ayam Goreng",
	Desc:        "fried chicken",
	Price:       35464,
	Category:    "food",
	Attributes:  map[string]string{"dish": "main", "menu": "favorite"},
	IsActive:    true,
	CreatedAt:   bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
	LastUpdated: bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}}

func TestGetItems(t *testing.T) {
	ctrl := gomock.NewController(t)
	r := mocks.NewMockItemRepository(ctrl)
	r.EXPECT().GetItems(gomock.Any()).Return(sampleItems, nil)

	s := service.NewItemService(r)

	items, err := s.GetItems(nil)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(sampleItems, items) {
		t.Errorf("expected: %v, received: %v", sampleItems, items)
	}
}
