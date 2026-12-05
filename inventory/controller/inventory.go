package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"

	"github.com/gavink97/limestone-inventory/service"
	"github.com/gavink97/limestone-inventory/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type StockController interface {
	HandleNotifier(w http.ResponseWriter, r *http.Request)
	HandleGetStockBySku(w http.ResponseWriter, r *http.Request)
	HandleGetStocklist(w http.ResponseWriter, r *http.Request)
	HandleUpdateQuantityBySku(w http.ResponseWriter, r *http.Request)
	HandleUpdateQuantity(w http.ResponseWriter, r *http.Request)
	HandleReserveStockBySku(w http.ResponseWriter, r *http.Request)
	HandleReserveStock(w http.ResponseWriter, r *http.Request)
	HandleReleaseReservedStockBySku(w http.ResponseWriter, r *http.Request)
	HandleReleaseReservedStock(w http.ResponseWriter, r *http.Request)
	HandleCommitReservedStockBySku(w http.ResponseWriter, r *http.Request)
	HandleCommitReservedStock(w http.ResponseWriter, r *http.Request)
}

type StockControllerImpl struct {
	stockService service.StockService
}

func NewStockController(stockService service.StockService) StockController {
	return &StockControllerImpl{
		stockService: stockService,
	}
}

func (h *StockControllerImpl) HandleNotifier(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	var notification types.Notification
	err := json.NewDecoder(r.Body).Decode(&notification)
	if err != nil {
		WriteError(w, err)
		return
	}

	if len(notification.Stocklist) == 0 {
		WriteError(w, errors.New("stocklist must not be empty"))
		return
	}

	switch notification.NotificationType {
	case "delete":
		for _, si := range notification.Stocklist {
			if si.SKU == "" {
				WriteError(w, errors.New("stockitem missing sku"))
				return
			}
		}

		err = h.stockService.DeleteStocklist(r.Context(), notification.Stocklist)
		if err != nil {
			WriteError(w, err)
			return
		}

	case "insert":
		for _, si := range notification.Stocklist {
			if si.SKU == "" {
				WriteError(w, errors.New("stockitem missing sku"))
				return
			}

			if si.ItemID == bson.NilObjectID {
				WriteError(w, errors.New("stockitem missing itemID"))
				return
			}
		}

		err = h.stockService.CreateStocklist(r.Context(), notification.Stocklist)
		if err != nil {
			WriteError(w, err)
			return
		}

	case "update":
		for _, si := range notification.Stocklist {
			if si.SKU == "" {
				WriteError(w, errors.New("stockitem missing sku"))
				return
			}

			if si.ItemID == bson.NilObjectID {
				WriteError(w, errors.New("stockitem missing itemID"))
				return
			}
		}

		err = h.stockService.UpdateStocklist(r.Context(), notification.Stocklist)
		if err != nil {
			WriteError(w, err)
			return
		}

	default:
		WriteError(w, fmt.Errorf("unknown notification_type: %s", notification.NotificationType))
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *StockControllerImpl) HandleGetStockBySku(w http.ResponseWriter, r *http.Request) {
	sku := r.PathValue("sku")
	if sku == "" {
		WriteError(w, errors.New("sku missing"))
		return
	}

	stocklist, err := h.stockService.GetStocklist(r.Context(), url.Values{"sku": {sku}})
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteJSON(w, http.StatusOK, stocklist[0])
	if err != nil {
		WriteError(w, err)
		return
	}
}

func (h *StockControllerImpl) HandleGetStocklist(w http.ResponseWriter, r *http.Request) {
	items, err := h.stockService.GetStocklist(r.Context(), r.URL.Query())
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

func (h *StockControllerImpl) HandleUpdateQuantityBySku(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	sku := r.PathValue("sku")
	if sku == "" {
		WriteError(w, errors.New("sku missing"))
		return
	}

	var stockItem types.Stock
	err := json.NewDecoder(r.Body).Decode(&stockItem)
	if err != nil {
		WriteError(w, err)
		return
	}

	if stockItem.Quantity == nil {
		WriteError(w, errors.New("a stock quantity is required"))
		return
	}

	stockItem.SKU = sku

	err = h.stockService.UpdateQuantity(r.Context(), []types.Stock{stockItem})
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *StockControllerImpl) HandleUpdateQuantity(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		WriteError(w, err)
		return
	}

	var stocklist types.Stocklist
	err = stocklist.UnmarshalJSON(body)
	if err != nil {
		WriteError(w, err)
		return
	}

	if len(stocklist) == 0 {
		WriteError(w, errors.New("stocklist must not be empty"))
		return
	}

	for _, s := range stocklist {
		if s.SKU == "" {
			WriteError(w, errors.New("missing sku from stockitem"))
			return
		}

		if s.Quantity == nil {
			WriteError(w, errors.New("missing quantity from stockitem"))
			return
		}
	}

	err = h.stockService.UpdateQuantity(r.Context(), stocklist)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *StockControllerImpl) HandleReserveStockBySku(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	sku := r.PathValue("sku")
	if sku == "" {
		WriteError(w, errors.New("sku required to reserve stock"))
		return
	}

	var stockItem types.Stock
	err := json.NewDecoder(r.Body).Decode(&stockItem)
	if err != nil {
		WriteError(w, err)
		return
	}

	if stockItem.QuantityReserved == nil {
		WriteError(w, errors.New("a stock quantity_reserved is required"))
		return
	}

	stockItem.SKU = sku

	err = h.stockService.ReserveQuantity(r.Context(), []types.Stock{stockItem})
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *StockControllerImpl) HandleReserveStock(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		WriteError(w, err)
		return
	}

	var stocklist types.Stocklist
	err = stocklist.UnmarshalJSON(body)
	if err != nil {
		WriteError(w, err)
		return
	}

	if len(stocklist) == 0 {
		WriteError(w, errors.New("stocklist must not be empty"))
		return
	}

	for _, s := range stocklist {
		if s.SKU == "" {
			WriteError(w, errors.New("missing sku from stockitem"))
			return
		}

		if s.QuantityReserved == nil {
			WriteError(w, errors.New("missing quantity_reserved from stockitem"))
			return
		}
	}

	err = h.stockService.ReserveQuantity(r.Context(), stocklist)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *StockControllerImpl) HandleReleaseReservedStockBySku(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	sku := r.PathValue("sku")
	if sku == "" {
		WriteError(w, errors.New("sku required to reserve stock"))
		return
	}

	var stockItem types.Stock
	err := json.NewDecoder(r.Body).Decode(&stockItem)
	if err != nil {
		WriteError(w, err)
		return
	}

	if stockItem.Quantity == nil {
		WriteError(w, errors.New("a stock quantity is required"))
		return
	}

	stockItem.SKU = sku

	err = h.stockService.ReleaseReservedQuantity(r.Context(), []types.Stock{stockItem})
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *StockControllerImpl) HandleReleaseReservedStock(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		WriteError(w, err)
		return
	}

	var stocklist types.Stocklist
	err = stocklist.UnmarshalJSON(body)
	if err != nil {
		WriteError(w, err)
		return
	}

	if len(stocklist) == 0 {
		WriteError(w, errors.New("stocklist must not be empty"))
		return
	}

	for _, s := range stocklist {
		if s.SKU == "" {
			WriteError(w, errors.New("missing sku from stockitem"))
			return
		}

		if s.Quantity == nil {
			WriteError(w, errors.New("missing quantity from stockitem"))
			return
		}
	}

	err = h.stockService.ReleaseReservedQuantity(r.Context(), stocklist)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *StockControllerImpl) HandleCommitReservedStockBySku(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	sku := r.PathValue("sku")
	if sku == "" {
		WriteError(w, errors.New("sku required to reserve stock"))
		return
	}

	var stockItem types.Stock
	err := json.NewDecoder(r.Body).Decode(&stockItem)
	if err != nil {
		WriteError(w, err)
		return
	}

	if stockItem.Quantity == nil {
		WriteError(w, errors.New("a stock quantity is required"))
		return
	}

	stockItem.SKU = sku

	err = h.stockService.CommitReservedQuantity(r.Context(), []types.Stock{stockItem})
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *StockControllerImpl) HandleCommitReservedStock(w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := r.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		WriteError(w, err)
		return
	}

	var stocklist types.Stocklist
	err = stocklist.UnmarshalJSON(body)
	if err != nil {
		WriteError(w, err)
		return
	}

	if len(stocklist) == 0 {
		WriteError(w, errors.New("stocklist must not be empty"))
		return
	}

	for _, s := range stocklist {
		if s.SKU == "" {
			WriteError(w, errors.New("missing sku from stockitem"))
			return
		}

		if s.Quantity == nil {
			WriteError(w, errors.New("missing quantity from stockitem"))
			return
		}
	}

	err = h.stockService.CommitReservedQuantity(r.Context(), stocklist)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}
