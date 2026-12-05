package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"

	"github.com/gavink97/limestone-checkout/service"
	"github.com/gavink97/limestone-checkout/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type OrderController interface {
	HandleCreateOrder(w http.ResponseWriter, r *http.Request)
	HandleGetOrderById(w http.ResponseWriter, r *http.Request)
	HandleGetOrders(w http.ResponseWriter, r *http.Request)
	HandleUpdateOrderById(w http.ResponseWriter, r *http.Request)
	HandleUpdateOrderStatusById(w http.ResponseWriter, r *http.Request)
}

type OrderControllerImpl struct {
	orderService service.OrderService
}

func NewOrderController(os service.OrderService) OrderController {
	return &OrderControllerImpl{
		orderService: os,
	}
}

func (h *OrderControllerImpl) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	var order types.Order

	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		WriteError(w, err)
		return
	}

	if len(order.Items) == 0 {
		WriteError(w, errors.New("order must contain items"))
		return
	}

	for _, item := range order.Items {
		if item.ItemID == bson.NilObjectID && item.SKU == "" {
			WriteError(w, errors.New("an item_id or sku is required to create an order"))
			return
		}

		if item.Quantity < 1 {
			WriteError(w, fmt.Errorf("invalid item quantity: %d", item.Quantity))
			return
		}
	}

	o, err := h.orderService.CreateOrder(r.Context(), order)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteJSON(w, http.StatusOK, o)
	if err != nil {
		log.Println(err)
	}
}

func (h *OrderControllerImpl) HandleGetOrderById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		WriteError(w, errors.New("order id missing"))
		return
	}

	items, err := h.orderService.GetOrders(r.Context(), url.Values{"id": {id}})
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteJSON(w, http.StatusOK, items[0])
	if err != nil {
		WriteError(w, err)
		return
	}
}

func (h *OrderControllerImpl) HandleGetOrders(w http.ResponseWriter, r *http.Request) {
	items, err := h.orderService.GetOrders(r.Context(), r.URL.Query())
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteJSON(w, http.StatusOK, items)
	if err != nil {
		WriteError(w, err)
		return
	}
}

func (h *OrderControllerImpl) HandleUpdateOrderById(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	id := r.PathValue("id")
	if id == "" {
		WriteError(w, errors.New("order id missing"))
		return
	}

	orderId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		WriteError(w, errors.New("order id not correct"))
		return
	}

	var order types.Order
	err = json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		WriteError(w, err)
		return
	}

	if len(order.Items) == 0 {
		WriteError(w, errors.New("order must contain items"))
		return
	}

	for _, item := range order.Items {
		if item.ItemID == bson.NilObjectID && item.SKU == "" {
			WriteError(w, errors.New("an item_id or sku is required to create an order"))
			return
		}

		if item.Quantity < 1 {
			WriteError(w, fmt.Errorf("invalid item quantity: %d", item.Quantity))
			return
		}
	}

	order.ID = orderId

	err = h.orderService.UpdateOrder(r.Context(), order)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *OrderControllerImpl) HandleUpdateOrderStatusById(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	id := r.PathValue("id")
	if id == "" {
		WriteError(w, errors.New("order id missing"))
		return
	}

	orderId, err := bson.ObjectIDFromHex(id)
	if err != nil {
		WriteError(w, errors.New("order id not correct"))
		return
	}

	var order types.Order
	err = json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		WriteError(w, err)
		return
	}

	if order.Status == "" {
		WriteError(w, errors.New("status is not present"))
		return
	}

	order.ID = orderId

	err = h.orderService.UpdateOrderStatus(r.Context(), order)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}
