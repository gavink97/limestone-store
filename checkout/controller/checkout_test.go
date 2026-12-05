package controller_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/gavink97/limestone-checkout/controller"
	"github.com/gavink97/limestone-checkout/mocks"
	"github.com/gavink97/limestone-checkout/repository"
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

var sampleStocklist = types.Stocklist{{
	ID:               bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	ItemID:           bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	SKU:              "rendang-daging",
	Quantity:         new(100),
	QuantityReserved: new(100),
	LastUpdated:      bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}, {
	ID:               bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	ItemID:           bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	SKU:              "ayam-goreng",
	Quantity:         new(100),
	QuantityReserved: new(100),
	LastUpdated:      bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}}

var sampleOrders = types.Orders{{
	ID: bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	Items: types.OrderItems{{
		ItemID:   bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
		SKU:      "rendang-daging",
		Price:    new(41184),
		Quantity: 5,
	}},
	Total:       205920,
	Status:      "pending",
	CreatedAt:   bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
	LastUpdated: bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}, {
	ID: bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	Items: types.OrderItems{{
		ItemID:   bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
		SKU:      "ayam-goreng",
		Price:    new(35464),
		Quantity: 8,
	}},
	Total:       283712,
	Status:      "pending",
	CreatedAt:   bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
	LastUpdated: bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}}

func TestHandleCreateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)

	orderRepo := mocks.NewMockOrderRepository(ctrl)
	orderRepo.EXPECT().CreateOrder(gomock.Any(), gomock.Any()).Return(sampleOrders[0], nil)

	stockRepo := mocks.NewMockStockRepository(ctrl)
	stockRepo.EXPECT().GetStock(gomock.Any()).Return(sampleStocklist, nil)
	stockRepo.EXPECT().PostStockEndpoint(gomock.Any(), gomock.Any()).Return(nil)

	stockService := service.NewStockService(stockRepo)

	itemRepo := mocks.NewMockItemRepository(ctrl)
	itemRepo.EXPECT().GetItems(gomock.Any()).Return(sampleItems, nil)

	itemService := service.NewItemService(itemRepo)

	orderService := service.NewOrderService(service.OrderServiceImplParams{
		OrderRepository: orderRepo,
		StockService:    stockService,
		ItemService:     itemService,
	})

	c := controller.NewOrderController(orderService)

	body := []byte(`{"items":[{"item_id":"6b06ee71ccb8ebba29d6a61f", "sku":"rendang-daging", "price":41184, "quantity": 5}], "total": 205920}`)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", c.HandleCreateOrder)

	request, err := http.NewRequest("POST", "/orders", bytes.NewBuffer(body))
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	var result types.Order
	err = json.NewDecoder(response.Body).Decode(&result)
	if err != nil {
		t.Error(err)
	}

	if result.ID == bson.NilObjectID {
		t.Error("bad order id")
	}

	if !reflect.DeepEqual(sampleOrders[0].Items, result.Items) {
		t.Errorf("expected: %v, received: %v", sampleOrders[0].Items, result.Items)
	}

	if !reflect.DeepEqual(sampleOrders[0].Total, result.Total) {
		t.Errorf("expected: %v, received: %v", sampleOrders[0], result)
	}

	if result.Status != "pending" {
		t.Errorf("expected: %v, received: %v", sampleOrders[0].Status, result.Status)
	}
}

func TestHandleGetOrderById(t *testing.T) {
	ctrl := gomock.NewController(t)

	orderRepo := mocks.NewMockOrderRepository(ctrl)
	orderRepo.EXPECT().GetOrders(gomock.Any(), gomock.Any()).Return(types.Orders{sampleOrders[0]}, nil)

	stockRepo := repository.NewStockRepository()
	stockService := service.NewStockService(stockRepo)

	itemRepo := repository.NewItemRepository()
	itemService := service.NewItemService(itemRepo)

	orderService := service.NewOrderService(service.OrderServiceImplParams{
		OrderRepository: orderRepo,
		StockService:    stockService,
		ItemService:     itemService,
	})

	c := controller.NewOrderController(orderService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", c.HandleGetOrderById)

	request, err := http.NewRequest("GET", "/orders/6b06ee71ccb8ebba29d6a61f", nil)
	if err != nil {
		t.Error(err)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	var result types.Order
	err = json.Unmarshal(response.Body.Bytes(), &result)
	if err != nil {
		t.Fatalf("response is not valid JSON: %v\nbody: %s", err, response.Body.String())
	}

	if !reflect.DeepEqual(sampleOrders[0], result) {
		t.Errorf("expected: %v, received: %v", sampleOrders[0], result)
	}
}

func TestHandleGetOrders(t *testing.T) {
	ctrl := gomock.NewController(t)

	orderRepo := mocks.NewMockOrderRepository(ctrl)
	orderRepo.EXPECT().GetOrders(gomock.Any(), gomock.Any()).Return(sampleOrders, nil)

	stockRepo := repository.NewStockRepository()
	stockService := service.NewStockService(stockRepo)

	itemRepo := repository.NewItemRepository()
	itemService := service.NewItemService(itemRepo)

	orderService := service.NewOrderService(service.OrderServiceImplParams{
		OrderRepository: orderRepo,
		StockService:    stockService,
		ItemService:     itemService,
	})

	c := controller.NewOrderController(orderService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders", c.HandleGetOrders)

	request, err := http.NewRequest("GET", "/orders", nil)
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	var result types.Orders
	err = json.Unmarshal(response.Body.Bytes(), &result)
	if err != nil {
		t.Fatalf("response is not valid JSON: %v\nbody: %s", err, response.Body.String())
	}

	if !reflect.DeepEqual(sampleOrders, result) {
		t.Errorf("expected: %v, received: %v", sampleOrders, result)
	}
}

func TestHandleUpdateOrderById(t *testing.T) {
	ctrl := gomock.NewController(t)

	orderRepo := mocks.NewMockOrderRepository(ctrl)
	orderRepo.EXPECT().GetOrders(gomock.Any(), gomock.Any()).Return(types.Orders{sampleOrders[0]}, nil)
	orderRepo.EXPECT().UpdateOrder(gomock.Any(), gomock.Any()).Return(nil)

	stockRepo := mocks.NewMockStockRepository(ctrl)
	stockRepo.EXPECT().GetStock(gomock.Any()).Return(sampleStocklist, nil)
	stockRepo.EXPECT().PostStockEndpoint(gomock.Any(), gomock.Any()).Return(nil)
	stockRepo.EXPECT().PostStockEndpoint(gomock.Any(), gomock.Any()).Return(nil)

	stockService := service.NewStockService(stockRepo)

	itemRepo := mocks.NewMockItemRepository(ctrl)
	itemRepo.EXPECT().GetItems(gomock.Any()).Return(sampleItems, nil)
	itemService := service.NewItemService(itemRepo)

	orderService := service.NewOrderService(service.OrderServiceImplParams{
		OrderRepository: orderRepo,
		StockService:    stockService,
		ItemService:     itemService,
	})

	c := controller.NewOrderController(orderService)

	body := []byte(`{"items":[{"sku":"ayam-goreng","quantity":20}]}`)

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /orders/{id}", c.HandleUpdateOrderById)

	request, err := http.NewRequest("PUT", "/orders/6b06ee71ccb8ebba29d6a622", bytes.NewBuffer(body))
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

func TestHandleUpdateOrderStatusById(t *testing.T) {
	ctrl := gomock.NewController(t)

	orderRepo := mocks.NewMockOrderRepository(ctrl)
	orderRepo.EXPECT().GetOrders(gomock.Any(), gomock.Any()).Return(types.Orders{sampleOrders[0]}, nil)
	orderRepo.EXPECT().UpdateOrderStatus(gomock.Any(), gomock.Any()).Return(nil)

	stockRepo := mocks.NewMockStockRepository(ctrl)
	stockRepo.EXPECT().GetStock(gomock.Any()).Return(sampleStocklist, nil)
	stockRepo.EXPECT().PostStockEndpoint(gomock.Any(), gomock.Any()).Return(nil)

	stockService := service.NewStockService(stockRepo)

	itemRepo := repository.NewItemRepository()
	itemService := service.NewItemService(itemRepo)

	orderService := service.NewOrderService(service.OrderServiceImplParams{
		OrderRepository: orderRepo,
		StockService:    stockService,
		ItemService:     itemService,
	})

	c := controller.NewOrderController(orderService)

	body := []byte(`{"status":"cancelled"}`)

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /orders/status/{id}", c.HandleUpdateOrderStatusById)

	request, err := http.NewRequest("PUT", "/orders/status/6b06ee71ccb8ebba29d6a61f", bytes.NewBuffer(body))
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
