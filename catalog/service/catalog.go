package service

import (
	"context"
	"log"
	"net/url"
	"os"

	"github.com/gavink97/limestone-catalog/repository"
	"github.com/gavink97/limestone-catalog/types"
)

type ItemService interface {
	CreateItems(ctx context.Context, items types.Items) error
	DeleteItem(ctx context.Context, sku string) error
	GetItems(ctx context.Context, query url.Values) (types.Items, error)
	UpdateItems(ctx context.Context, items types.ItemUpdates) error
}

type ItemServiceImpl struct {
	itemRepository repository.ItemRepository
	inventoryUri   string
	stockService   StockService
}

func NewItemService(catalogRepository repository.ItemRepository) ItemService {
	uri := os.Getenv("INVENTORY_URI")
	stockRepository := repository.NewStockRepository(uri)
	stockService := NewStockService(stockRepository)

	return &ItemServiceImpl{
		itemRepository: catalogRepository,
		inventoryUri:   uri,
		stockService:   stockService,
	}
}

func (s *ItemServiceImpl) CreateItems(ctx context.Context, items types.Items) error {
	results, err := s.itemRepository.CreateItems(ctx, items)
	if err != nil {
		return err
	}

	if s.inventoryUri == "" {
		log.Println("set an INVENTORY_URI env var to notify Inventory")
		return nil
	}

	go func() {
		stock, err := items.ToStockItems(results)
		if err != nil {
			log.Println(err)
		}

		err = s.stockService.NotifyInventory("insert", stock)
		if err != nil {
			log.Println(err)
		}
	}()

	return nil
}

func (s *ItemServiceImpl) DeleteItem(ctx context.Context, sku string) error {
	err := s.itemRepository.DeleteItem(ctx, sku)
	if err != nil {
		return err
	}

	if s.inventoryUri == "" {
		log.Println("set an INVENTORY_URI env var to notify Inventory")
		return nil
	}

	go func() {
		stock := types.Stocklist{{SKU: sku}}

		err = s.stockService.NotifyInventory("delete", stock)
		if err != nil {
			log.Println(err)
		}
	}()

	return nil
}

func (s *ItemServiceImpl) GetItems(ctx context.Context, query url.Values) (types.Items, error) {
	return s.itemRepository.GetItems(ctx, query)
}

func (s *ItemServiceImpl) UpdateItems(ctx context.Context, items types.ItemUpdates) error {
	stock, err := s.itemRepository.UpdateItems(ctx, items)
	if err != nil {
		return err
	}

	if s.inventoryUri == "" {
		log.Println("set an INVENTORY_URI env var to notify Inventory")
		return nil
	}

	if len(stock) > 0 {
		go func() {

			err = s.stockService.NotifyInventory("update", stock)
			if err != nil {
				log.Println(err)
			}
		}()
	}

	return nil
}
