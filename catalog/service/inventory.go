package service

import (
	"encoding/json"

	"github.com/gavink97/limestone-catalog/repository"
	"github.com/gavink97/limestone-catalog/types"
)

type StockService interface {
	NotifyInventory(nt string, stock types.Stocklist) error
}

type StockServiceImpl struct {
	stockRepository repository.StockRepository
}

func NewStockService(nr repository.StockRepository) StockService {
	return &StockServiceImpl{
		stockRepository: nr,
	}
}

func (s *StockServiceImpl) NotifyInventory(notificationType string, stockItems types.Stocklist) error {
	notif := types.Notification{
		NotificationType: notificationType,
		Stocklist:        stockItems,
	}

	body, err := json.Marshal(notif)
	if err != nil {
		return err
	}

	err = s.stockRepository.NotifyInventory(body)
	if err != nil {
		return err
	}

	return nil
}
