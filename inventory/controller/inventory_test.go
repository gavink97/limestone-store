package controller_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/gavink97/limestone-inventory/controller"
	"github.com/gavink97/limestone-inventory/mocks"
	"github.com/gavink97/limestone-inventory/service"
	"github.com/gavink97/limestone-inventory/types"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

var sampleItems = types.Stocklist{{
	ID:               bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	ItemID:           bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	SKU:              "rendang-daging",
	Quantity:         new(30),
	QuantityReserved: new(20),
	LastUpdated:      bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}, {
	ID:               bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x1f},
	ItemID:           bson.ObjectID{0x6b, 0x06, 0xee, 0x71, 0xcc, 0xb8, 0xeb, 0xba, 0x29, 0xd6, 0xa6, 0x22},
	SKU:              "ayam-goreng",
	Quantity:         new(49),
	QuantityReserved: new(40),
	LastUpdated:      bson.NewDateTimeFromTime(time.Date(2026, 11, 25, 14, 19, 29, 161_000_000, time.UTC)),
}}

func TestHandleNotifier(t *testing.T) {
	t.Run("testing notifier: insert", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		sr := mocks.NewMockStockRepository(ctrl)
		sr.EXPECT().CreateStocklist(gomock.Any(), gomock.Any()).Return(nil)

		ss := service.NewStockService(sr)
		sc := controller.NewStockController(ss)

		body := []byte(`{"notification_type":"insert", "stocklist":{"sku":"rendang","item_id":"6b0945ff3491c18fddd7e899"}}`)

		mux := http.NewServeMux()
		mux.HandleFunc("POST /notifier", sc.HandleNotifier)

		request, err := http.NewRequest("POST", "/notifier", bytes.NewBuffer(body))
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
	})

	t.Run("testing notifier: delete", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		sr := mocks.NewMockStockRepository(ctrl)
		sr.EXPECT().DeleteStocklist(gomock.Any(), gomock.Any()).Return(nil)

		ss := service.NewStockService(sr)
		sc := controller.NewStockController(ss)

		body := []byte(`{"notification_type":"delete","stocklist":[{"sku":"rendang"}]}`)

		mux := http.NewServeMux()
		mux.HandleFunc("POST /notifier", sc.HandleNotifier)

		request, err := http.NewRequest("POST", "/notifier", bytes.NewBuffer(body))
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
	})

	t.Run("testing notifier: update", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		sr := mocks.NewMockStockRepository(ctrl)
		sr.EXPECT().UpdateStocklist(gomock.Any(), gomock.Any()).Return(nil)

		ss := service.NewStockService(sr)
		sc := controller.NewStockController(ss)

		body := []byte(`{"notification_type":"update", "stocklist":{"sku":"rendang","item_id":"6b0945ff3491c18fddd7e899"}}`)

		mux := http.NewServeMux()
		mux.HandleFunc("POST /notifier", sc.HandleNotifier)

		request, err := http.NewRequest("POST", "/notifier", bytes.NewBuffer(body))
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

	})
}

func TestHandleGetStockBySku(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().GetStocklist(gomock.Any(), gomock.Any()).Return(types.Stocklist{sampleItems[0]}, nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /stock/{sku}", sc.HandleGetStockBySku)

	request, err := http.NewRequest("GET", "/stock/rendang-daging", nil)
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	var result types.Stock
	err = json.NewDecoder(response.Body).Decode(&result)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(sampleItems[0], result) {
		t.Errorf("expected: %v, received: %v", sampleItems[0], result)
	}
}

func TestHandleGetStocklist(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().GetStocklist(gomock.Any(), gomock.Any()).Return(sampleItems, nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /stock", sc.HandleGetStocklist)

	request, err := http.NewRequest("GET", "/stock", nil)
	if err != nil {
		t.Error(err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	var result types.Stocklist
	err = json.NewDecoder(response.Body).Decode(&result)
	if err != nil {
		t.Error(err)
	}

	if !reflect.DeepEqual(sampleItems, result) {
		t.Errorf("expected: %v, received: %v", sampleItems, result)
	}
}

func TestHandleUpdateQuantityBySku(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().UpdateQuantity(gomock.Any(), gomock.Any()).Return(nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	body := []byte(`{"quantity":5}`)

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /stock/{sku}", sc.HandleUpdateQuantityBySku)

	request, err := http.NewRequest("PUT", "/stock/rendang-daging", bytes.NewBuffer(body))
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

func TestHandleUpdateQuantities(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().UpdateQuantity(gomock.Any(), gomock.Any()).Return(nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	body := []byte(`[{"sku":"rendang-daging","quantity":50},{"sku":"ayam-goreng","quantity":20}]`)

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /stock", sc.HandleUpdateQuantity)

	request, err := http.NewRequest("PUT", "/stock", bytes.NewBuffer(body))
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

func TestHandleReserveStockBySku(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().UpdateQuantityReserved(gomock.Any(), gomock.Any()).Return(nil)
	sr.EXPECT().GetStocklist(gomock.Any(), gomock.Any()).Return(sampleItems, nil)
	sr.EXPECT().UpdateQuantity(gomock.Any(), gomock.Any()).Return(nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	body := []byte(`{"quantity_reserved":10}`)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /stock/reserve/{sku}", sc.HandleReserveStockBySku)

	request, err := http.NewRequest("POST", "/stock/reserve/rendang-daging", bytes.NewBuffer(body))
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

func TestHandleReserveStocks(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().UpdateQuantityReserved(gomock.Any(), gomock.Any()).Return(nil)
	sr.EXPECT().GetStocklist(gomock.Any(), gomock.Any()).Return(sampleItems, nil)
	sr.EXPECT().UpdateQuantity(gomock.Any(), gomock.Any()).Return(nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	body := []byte(`[{"sku":"rendang-daging","quantity_reserved":10},{"sku":"ayam-goreng","quantity_reserved":12}]`)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /stock/reserve", sc.HandleReserveStock)

	request, err := http.NewRequest("POST", "/stock/reserve", bytes.NewBuffer(body))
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

func TestHandleReleaseStockBySku(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().UpdateQuantityReserved(gomock.Any(), gomock.Any()).Return(nil)
	sr.EXPECT().GetStocklist(gomock.Any(), gomock.Any()).Return(sampleItems, nil)
	sr.EXPECT().UpdateQuantity(gomock.Any(), gomock.Any()).Return(nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	body := []byte(`{"quantity":10}`)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /stock/release/{sku}", sc.HandleReleaseReservedStockBySku)

	request, err := http.NewRequest("POST", "/stock/release/rendang-daging", bytes.NewBuffer(body))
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

func TestHandleReleaseStocks(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().UpdateQuantityReserved(gomock.Any(), gomock.Any()).Return(nil)
	sr.EXPECT().GetStocklist(gomock.Any(), gomock.Any()).Return(sampleItems, nil)
	sr.EXPECT().UpdateQuantity(gomock.Any(), gomock.Any()).Return(nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	body := []byte(`[{"sku":"rendang-daging","quantity":10},{"sku":"ayam-goreng","quantity":12}]`)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /stock/release", sc.HandleReleaseReservedStock)

	request, err := http.NewRequest("POST", "/stock/release", bytes.NewBuffer(body))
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

func TestHandleCommitReservedStockBySku(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().UpdateQuantityReserved(gomock.Any(), gomock.Any()).Return(nil)
	sr.EXPECT().GetStocklist(gomock.Any(), gomock.Any()).Return(sampleItems, nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	body := []byte(`{"quantity":20}`)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /stock/commit/{sku}", sc.HandleCommitReservedStockBySku)

	request, err := http.NewRequest("POST", "/stock/commit/rendang-daging", bytes.NewBuffer(body))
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

func TestHandleCommitReservedStock(t *testing.T) {
	ctrl := gomock.NewController(t)

	sr := mocks.NewMockStockRepository(ctrl)
	sr.EXPECT().UpdateQuantityReserved(gomock.Any(), gomock.Any()).Return(nil)
	sr.EXPECT().GetStocklist(gomock.Any(), gomock.Any()).Return(sampleItems, nil)

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	body := []byte(`[{"sku":"rendang-daging","quantity":10},{"sku":"ayam-goreng","quantity":12}]`)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /stock/commit", sc.HandleCommitReservedStock)

	request, err := http.NewRequest("POST", "/stock/commit", bytes.NewBuffer(body))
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
