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

var sampleStocklist = types.Stocklist{{
	ID:               bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	ItemID:           bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	SKU:              "rendang-daging",
	Quantity:         new(0),
	QuantityReserved: new(0),
	LastUpdated:      bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}, {
	ID:               bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	ItemID:           bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	SKU:              "ayam-goreng",
	Quantity:         new(0),
	QuantityReserved: new(0),
	LastUpdated:      bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}}

func TestGetStock(t *testing.T) {
	ctrl := gomock.NewController(t)
	r := mocks.NewMockStockRepository(ctrl)
	r.EXPECT().GetStock(gomock.Any()).Return(sampleStocklist, nil)

	s := service.NewStockService(r)

	stocklist, err := s.GetStock(nil)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(sampleStocklist, stocklist) {
		t.Errorf("expected: %v, received: %v", sampleStocklist, stocklist)
	}
}

func TestReserveStock(t *testing.T) {
	ctrl := gomock.NewController(t)
	r := mocks.NewMockStockRepository(ctrl)
	r.EXPECT().PostStockEndpoint(gomock.Any(), gomock.Any()).Return(nil)

	s := service.NewStockService(r)

	stocklist := types.Stocklist{{SKU: "rendang-daging", QuantityReserved: new(10)}}

	err := s.ReserveStock(stocklist)
	if err != nil {
		t.Error(err)
	}
}

func TestReleaseStock(t *testing.T) {
	ctrl := gomock.NewController(t)
	r := mocks.NewMockStockRepository(ctrl)
	r.EXPECT().PostStockEndpoint(gomock.Any(), gomock.Any()).Return(nil)

	s := service.NewStockService(r)

	stocklist := types.Stocklist{{SKU: "rendang-daging", QuantityReserved: new(10)}}

	err := s.ReleaseStock(stocklist)
	if err != nil {
		t.Error(err)
	}
}

func TestCommitStock(t *testing.T) {
	ctrl := gomock.NewController(t)
	r := mocks.NewMockStockRepository(ctrl)
	r.EXPECT().PostStockEndpoint(gomock.Any(), gomock.Any()).Return(nil)

	s := service.NewStockService(r)

	stocklist := types.Stocklist{{SKU: "rendang-daging", QuantityReserved: new(10)}}

	err := s.CommitStock(stocklist)
	if err != nil {
		t.Error(err)
	}
}
