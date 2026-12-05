package service

import (
	"fmt"
	"net/url"
	"os"

	"github.com/gavink97/limestone-checkout/repository"
	"github.com/gavink97/limestone-checkout/types"
)

type ItemService interface {
	GetItems(query *url.Values) (types.Items, error)
}

type ItemServiceImpl struct {
	itemRepository       repository.ItemRepository
	catalogUri           string
	catalogItemsEndpoint string
}

func NewItemService(ir repository.ItemRepository) ItemService {
	catalogUri := os.Getenv("CATALOG_URI")

	catalogItemsEndpoint := os.Getenv("CATALOG_ITEMS_ENDPOINT")
	if catalogItemsEndpoint == "" {
		catalogItemsEndpoint = "/items"
	}
	return &ItemServiceImpl{
		itemRepository:       ir,
		catalogUri:           catalogUri,
		catalogItemsEndpoint: catalogItemsEndpoint,
	}
}

func (s *ItemServiceImpl) GetItems(query *url.Values) (types.Items, error) {
	finalUrl := fmt.Sprintf("%s%s", s.catalogUri, s.catalogItemsEndpoint)
	if query != nil {
		base, err := url.Parse(finalUrl)
		if err != nil {
			return nil, err
		}

		base.RawQuery = query.Encode()
		finalUrl = base.String()
	}

	return s.itemRepository.GetItems(finalUrl)
}
