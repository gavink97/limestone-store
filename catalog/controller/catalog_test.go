package controller_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/gavink97/limestone-catalog/controller"
	"github.com/gavink97/limestone-catalog/mocks"
	"github.com/gavink97/limestone-catalog/service"
	"github.com/gavink97/limestone-catalog/types"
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

func TestHandleCreateItems(t *testing.T) {
	ctrl := gomock.NewController(t)

	catalogRepository := mocks.NewMockItemRepository(ctrl)
	catalogRepository.EXPECT().CreateItems(gomock.Any(), gomock.Any()).Return([]any{bson.NewObjectID()}, nil)

	catalogService := service.NewItemService(catalogRepository)
	catalogController := controller.NewItemController(catalogService)

	body := []byte(`{"sku":"rendang-daging","name":"Rendang Daging","desc":"beef rendang","price":41184,"category":"food","attributes":{"dish":"main","menu":"favorite"},"is_active":true}`)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /items", catalogController.HandleCreateItems)

	request, err := http.NewRequest("POST", "/items", bytes.NewBuffer(body))
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	expected := `{"message":"success"}`
	result := response.Body.String()

	if expected != result {
		t.Errorf("expected: %s, received: %s", expected, result)
	}
}

func TestHandleGetItem(t *testing.T) {
	ctrl := gomock.NewController(t)

	catalogRepository := mocks.NewMockItemRepository(ctrl)
	catalogRepository.EXPECT().GetItems(gomock.Any(), gomock.Any()).Return(types.Items{sampleItems[0]}, nil)

	catalogService := service.NewItemService(catalogRepository)
	catalogController := controller.NewItemController(catalogService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{sku}", catalogController.HandleGetItemBySku)

	request, err := http.NewRequest("GET", "/items/rendang-daging", nil)
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	var result types.Item
	err = json.NewDecoder(response.Body).Decode(&result)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(sampleItems[0], result) {
		t.Errorf("expected: %v, received: %v", sampleItems[0], result)
	}
}

func TestHandleGetAllItems(t *testing.T) {
	ctrl := gomock.NewController(t)

	catalogRepository := mocks.NewMockItemRepository(ctrl)
	catalogRepository.EXPECT().GetItems(gomock.Any(), gomock.Any()).Return(sampleItems, nil)

	catalogService := service.NewItemService(catalogRepository)
	catalogController := controller.NewItemController(catalogService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", catalogController.HandleGettems)

	request, err := http.NewRequest("GET", "/items", nil)
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	var result types.Items
	err = json.NewDecoder(response.Body).Decode(&result)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(sampleItems, result) {
		t.Errorf("expected: %v, received: %v", sampleItems, result)
	}
}

func TestHandleUpdateItem(t *testing.T) {
	ctrl := gomock.NewController(t)

	catalogRepository := mocks.NewMockItemRepository(ctrl)
	catalogRepository.EXPECT().UpdateItems(gomock.Any(), gomock.Any()).Return(nil, nil)

	catalogService := service.NewItemService(catalogRepository)
	catalogController := controller.NewItemController(catalogService)

	body := []byte(`{"price":50000}`)

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /items/{sku}", catalogController.HandleUpdateItemBySku)

	request, err := http.NewRequest("PUT", "/items/rendang-daging", bytes.NewBuffer(body))
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	expected := `{"message":"success"}`
	result := response.Body.String()

	if expected != result {
		t.Errorf("expected: %s, received: %s", expected, result)
	}
}

func TestHandleUpdateItems(t *testing.T) {
	ctrl := gomock.NewController(t)

	catalogRepository := mocks.NewMockItemRepository(ctrl)
	catalogRepository.EXPECT().UpdateItems(gomock.Any(), gomock.Any()).Return(nil, nil)

	catalogService := service.NewItemService(catalogRepository)
	catalogController := controller.NewItemController(catalogService)

	body := []byte(`{"sku":"rendang-daging","item":{"price":50000}}`)

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /items", catalogController.HandleUpdateItems)

	request, err := http.NewRequest("PUT", "/items", bytes.NewBuffer(body))
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	expected := `{"message":"success"}`
	result := response.Body.String()

	if expected != result {
		t.Errorf("expected: %s, received: %s", expected, result)
	}
}

func TestHandleDeleteItem(t *testing.T) {
	ctrl := gomock.NewController(t)

	catalogRepository := mocks.NewMockItemRepository(ctrl)
	catalogRepository.EXPECT().DeleteItem(gomock.Any(), "rendang-daging").Return(nil)

	catalogService := service.NewItemService(catalogRepository)
	catalogController := controller.NewItemController(catalogService)

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /items/{sku}", catalogController.HandleRemoveItem)

	request, err := http.NewRequest("DELETE", "/items/rendang-daging", nil)
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	expected := `{"message":"success"}`
	result := response.Body.String()

	if expected != result {
		t.Errorf("expected: %s, received: %s", expected, result)
	}
}
