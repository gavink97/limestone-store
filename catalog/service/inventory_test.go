package service_test

import (
	"testing"

	"github.com/gavink97/limestone-catalog/mocks"
	"github.com/gavink97/limestone-catalog/service"
	"github.com/gavink97/limestone-catalog/types"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

func TestNotifyInventory(t *testing.T) {
	ctrl := gomock.NewController(t)
	notifierRepository := mocks.NewMockStockRepository(ctrl)
	notifierRepository.EXPECT().NotifyInventory(gomock.Any()).Return(nil)

	notifierService := service.NewStockService(notifierRepository)

	stocklist := types.Stocklist{{ItemID: bson.NewObjectID(), SKU: "rendang-daging"}}

	err := notifierService.NotifyInventory("insert", stocklist)
	if err != nil {
		t.Error(err)
	}
}
