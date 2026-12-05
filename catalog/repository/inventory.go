package repository

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type StockRepository interface {
	NotifyInventory(body []byte) error
}

type StockRepositoryImpl struct {
	inventoryUri              string
	inventoryNotifierEndpoint string
}

func NewStockRepository(inventoryUri string) StockRepository {
	ne := os.Getenv("INVENTORY_NOTIFIER_ENDPOINT")
	if ne == "" {
		ne = "/notifier"
	}

	return &StockRepositoryImpl{
		inventoryUri:              inventoryUri,
		inventoryNotifierEndpoint: ne,
	}
}

func (r *StockRepositoryImpl) NotifyInventory(body []byte) error {
	url := fmt.Sprintf("%s%s", r.inventoryUri, r.inventoryNotifierEndpoint)

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer func() {
		err := resp.Body.Close()
		if err != nil {
			log.Println(err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	return nil
}
