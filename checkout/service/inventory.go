package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"

	"github.com/gavink97/limestone-checkout/repository"
	"github.com/gavink97/limestone-checkout/types"
)

type StockService interface {
	GetStock(query *url.Values) (types.Stocklist, error)
	ReserveStock(stocklist types.Stocklist) error
	ReleaseStock(stocklist types.Stocklist) error
	CommitStock(stocklist types.Stocklist) error
}

type StockServiceImpl struct {
	stockRepository            repository.StockRepository
	inventoryUri               string
	inventoryStocklistEndpoint string
	inventoryReserveEndpoint   string
	inventoryReleaseEndpoint   string
	inventoryCommitEndpoint    string
}

func NewStockService(sr repository.StockRepository) StockService {
	uri := os.Getenv("INVENTORY_URI")

	stocklistEndpoint := os.Getenv("INVENTORY_STOCK_ENDPOINT")
	if stocklistEndpoint == "" {
		stocklistEndpoint = "/stock"
	}

	reserveEndpoint := os.Getenv("INVENTORY_STOCK_RESERVE_ENDPOINT")
	if reserveEndpoint == "" {
		reserveEndpoint = "/stock/reserve"
	}

	releaseEndpoint := os.Getenv("INVENTORY_STOCK_RELEASE_ENDPOINT")
	if releaseEndpoint == "" {
		releaseEndpoint = "/stock/release"
	}

	commitEndpoint := os.Getenv("INVENTORY_STOCK_COMMIT_ENDPOINT")
	if commitEndpoint == "" {
		commitEndpoint = "/stock/commit"
	}

	return &StockServiceImpl{
		stockRepository:            sr,
		inventoryUri:               uri,
		inventoryStocklistEndpoint: stocklistEndpoint,
		inventoryReserveEndpoint:   reserveEndpoint,
		inventoryReleaseEndpoint:   releaseEndpoint,
		inventoryCommitEndpoint:    commitEndpoint,
	}
}

func (s *StockServiceImpl) GetStock(query *url.Values) (types.Stocklist, error) {
	finalUrl := fmt.Sprintf("%s%s", s.inventoryUri, s.inventoryStocklistEndpoint)
	if query != nil {
		base, err := url.Parse(finalUrl)
		if err != nil {
			return nil, err
		}

		base.RawQuery = query.Encode()
		finalUrl = base.String()
	}

	return s.stockRepository.GetStock(finalUrl)
}

// add safe guards
func (s *StockServiceImpl) ReserveStock(stocklist types.Stocklist) error {
	body, err := json.Marshal(stocklist)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s%s", s.inventoryUri, s.inventoryReserveEndpoint)
	return s.stockRepository.PostStockEndpoint(url, body)
}

func (s *StockServiceImpl) ReleaseStock(stocklist types.Stocklist) error {
	body, err := json.Marshal(stocklist)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s%s", s.inventoryUri, s.inventoryReleaseEndpoint)
	return s.stockRepository.PostStockEndpoint(url, body)
}

func (s *StockServiceImpl) CommitStock(stocklist types.Stocklist) error {
	body, err := json.Marshal(stocklist)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s%s", s.inventoryUri, s.inventoryCommitEndpoint)
	return s.stockRepository.PostStockEndpoint(url, body)
}
