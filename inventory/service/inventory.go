package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/gavink97/limestone-inventory/repository"
	"github.com/gavink97/limestone-inventory/types"
)

type StockService interface {
	CreateStocklist(ctx context.Context, stocklist types.Stocklist) error
	DeleteStocklist(ctx context.Context, stocklist types.Stocklist) error
	UpdateStocklist(ctx context.Context, stocklist types.Stocklist) error
	GetStocklist(ctx context.Context, query url.Values) (types.Stocklist, error)
	UpdateQuantity(ctx context.Context, stocklist types.Stocklist) error
	ReserveQuantity(ctx context.Context, stocklist types.Stocklist) error
	ReleaseReservedQuantity(ctx context.Context, stocklist types.Stocklist) error
	CommitReservedQuantity(ctx context.Context, stocklist types.Stocklist) error
}

type StockServiceImpl struct {
	stockRepository repository.StockRepository
}

func NewStockService(stockRepository repository.StockRepository) StockService {
	return &StockServiceImpl{
		stockRepository: stockRepository,
	}
}

func (s *StockServiceImpl) CreateStocklist(ctx context.Context, stocklist types.Stocklist) error {
	return s.stockRepository.CreateStocklist(ctx, stocklist)
}

func (s *StockServiceImpl) DeleteStocklist(ctx context.Context, stocklist types.Stocklist) error {
	return s.stockRepository.DeleteStocklist(ctx, stocklist)
}

func (s *StockServiceImpl) UpdateStocklist(ctx context.Context, stocklist types.Stocklist) error {
	return s.stockRepository.UpdateStocklist(ctx, stocklist)
}

func (s *StockServiceImpl) GetStocklist(ctx context.Context, query url.Values) (types.Stocklist, error) {
	return s.stockRepository.GetStocklist(ctx, query)
}

func (s *StockServiceImpl) UpdateQuantity(ctx context.Context, stocklist types.Stocklist) error {
	return s.stockRepository.UpdateQuantity(ctx, stocklist)
}

func (s *StockServiceImpl) ReserveQuantity(ctx context.Context, stocklist types.Stocklist) error {
	var skus []string
	for _, stock := range stocklist {
		skus = append(skus, stock.SKU)
	}

	sk, err := s.GetStocklist(ctx, url.Values{"sku": skus})
	if err != nil {
		return err
	}

	stockMap := make(map[string]types.Stock)

	for _, stock := range sk {
		stockMap[stock.SKU] = stock
	}

	var updateStocklist types.Stocklist

	for i, stock := range stocklist {
		actualStock, ok := stockMap[stock.SKU]
		if !ok {
			return errors.New("sku not found")
		}

		actualStockQuantity := types.DerefInt(actualStock.Quantity)
		quantityReserved := types.DerefInt(stock.QuantityReserved)

		if actualStockQuantity < quantityReserved {
			return errors.New("not enough quantity available")
		}

		available := actualStockQuantity - quantityReserved

		actualStock.Quantity = &available
		stockMap[stock.SKU] = actualStock

		stocklist[i].QuantityReserved = new(quantityReserved + types.DerefInt(actualStock.QuantityReserved))

		updateStocklist = append(updateStocklist, types.Stock{
			SKU:      stock.SKU,
			Quantity: &available,
		})
	}

	err = s.stockRepository.UpdateQuantityReserved(ctx, stocklist)
	if err != nil {
		return err
	}

	return s.UpdateQuantity(ctx, updateStocklist)
}

func (s *StockServiceImpl) ReleaseReservedQuantity(ctx context.Context, stocklist types.Stocklist) error {
	var skus []string
	for _, stock := range stocklist {
		skus = append(skus, stock.SKU)
	}

	sk, err := s.GetStocklist(ctx, url.Values{"sku": skus})
	if err != nil {
		return err
	}

	stockMap := make(map[string]types.Stock)

	for _, stock := range sk {
		stockMap[stock.SKU] = stock
	}

	var updateStocklist types.Stocklist
	var reserveStocklist types.Stocklist

	for _, stock := range stocklist {
		actualStock, ok := stockMap[stock.SKU]
		if !ok {
			return errors.New("sku not found")
		}

		currentQuantity := types.DerefInt(actualStock.Quantity)
		currentReservedQuantity := types.DerefInt(actualStock.QuantityReserved)
		quantity := types.DerefInt(stock.Quantity)

		if (currentReservedQuantity - quantity) < 0 {
			return fmt.Errorf("invalid release quantity: %d max available for release: %d", quantity, currentReservedQuantity)
		}

		newQuantity := currentQuantity + quantity
		newReserve := currentReservedQuantity - quantity

		actualStock.Quantity = &newQuantity
		actualStock.QuantityReserved = &newReserve
		stockMap[stock.SKU] = actualStock

		updateStocklist = append(updateStocklist, types.Stock{
			SKU:      stock.SKU,
			Quantity: &newQuantity,
		})

		reserveStocklist = append(reserveStocklist, types.Stock{
			SKU:              stock.SKU,
			QuantityReserved: &newReserve,
		})
	}

	err = s.stockRepository.UpdateQuantity(ctx, updateStocklist)
	if err != nil {
		return err
	}

	return s.stockRepository.UpdateQuantityReserved(ctx, reserveStocklist)
}

func (s *StockServiceImpl) CommitReservedQuantity(ctx context.Context, stocklist types.Stocklist) error {
	var skus []string
	for _, stock := range stocklist {
		skus = append(skus, stock.SKU)
	}

	sk, err := s.GetStocklist(ctx, url.Values{"sku": skus})
	if err != nil {
		return err
	}

	stockMap := make(map[string]types.Stock)

	for _, stock := range sk {
		stockMap[stock.SKU] = stock
	}

	var reserveStocklist types.Stocklist

	for _, stock := range stocklist {
		actualStock, ok := stockMap[stock.SKU]
		if !ok {
			return errors.New("sku not found")
		}

		currentReservedQuantity := types.DerefInt(actualStock.QuantityReserved)
		quantity := types.DerefInt(stock.Quantity)

		if (currentReservedQuantity - quantity) < 0 {
			return fmt.Errorf("invalid release quantity: %d max available for release: %d", quantity, currentReservedQuantity)
		}

		newReserve := currentReservedQuantity - quantity

		actualStock.QuantityReserved = &newReserve
		stockMap[stock.SKU] = actualStock

		reserveStocklist = append(reserveStocklist, types.Stock{
			SKU:              stock.SKU,
			QuantityReserved: &newReserve,
		})
	}

	return s.stockRepository.UpdateQuantityReserved(ctx, reserveStocklist)
}
