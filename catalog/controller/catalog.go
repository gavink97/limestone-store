package controller

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"

	"github.com/gavink97/limestone-catalog/service"
	"github.com/gavink97/limestone-catalog/types"
)

type ItemController interface {
	HandleCreateItems(w http.ResponseWriter, r *http.Request)
	HandleGetItemBySku(w http.ResponseWriter, r *http.Request)
	HandleGettems(w http.ResponseWriter, r *http.Request)
	HandleUpdateItemBySku(w http.ResponseWriter, r *http.Request)
	HandleUpdateItems(w http.ResponseWriter, r *http.Request)
	HandleRemoveItem(w http.ResponseWriter, r *http.Request)
}

type ItemControllerImpl struct {
	itemService service.ItemService
}

func NewItemController(itemService service.ItemService) ItemController {
	return &ItemControllerImpl{
		itemService: itemService,
	}
}

func (h *ItemControllerImpl) HandleCreateItems(w http.ResponseWriter, r *http.Request) {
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

	var items types.Items
	err = items.UnmarshalJSON(body)
	if err != nil {
		WriteError(w, err)
		return
	}

	for _, item := range items {
		if item.SKU == "" {
			WriteError(w, errors.New("item must contain an sku"))
			return
		}

	}

	if len(items) == 0 {
		WriteError(w, errors.New("items must not be empty"))
		return
	}

	err = h.itemService.CreateItems(r.Context(), items)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *ItemControllerImpl) HandleGetItemBySku(w http.ResponseWriter, r *http.Request) {
	sku := r.PathValue("sku")
	if sku == "" {
		WriteError(w, errors.New("sku missing"))
		return
	}

	items, err := h.itemService.GetItems(r.Context(), url.Values{"sku": {sku}})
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

func (h *ItemControllerImpl) HandleGettems(w http.ResponseWriter, r *http.Request) {
	items, err := h.itemService.GetItems(r.Context(), r.URL.Query())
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

func (h *ItemControllerImpl) HandleUpdateItemBySku(w http.ResponseWriter, r *http.Request) {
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

	var item types.Item
	err := json.NewDecoder(r.Body).Decode(&item)
	if err != nil {
		WriteError(w, err)
		return
	}

	iu := types.ItemUpdates{{
		Item: &item,
		SKU:  sku,
	}}

	err = h.itemService.UpdateItems(r.Context(), iu)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *ItemControllerImpl) HandleUpdateItems(w http.ResponseWriter, r *http.Request) {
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

	var items types.ItemUpdates
	err = items.UnmarshalJSON(body)
	if err != nil {
		WriteError(w, err)
		return
	}

	for _, item := range items {
		if item.SKU == "" {
			WriteError(w, errors.New("missing sku"))
			return
		}

		if item.Item == nil {
			WriteError(w, errors.New("missing item"))
			return
		}
	}

	err = h.itemService.UpdateItems(r.Context(), items)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}

func (h *ItemControllerImpl) HandleRemoveItem(w http.ResponseWriter, r *http.Request) {
	sku := r.PathValue("sku")
	if sku == "" {
		WriteError(w, errors.New("sku required for delete request"))
		return
	}

	err := h.itemService.DeleteItem(r.Context(), sku)
	if err != nil {
		WriteError(w, err)
		return
	}

	err = WriteMessage(w, http.StatusOK, "success")
	if err != nil {
		log.Println(err)
	}
}
