package router

import (
	"net/http"
	"time"

	"github.com/gavink97/limestone-inventory/controller"
	"github.com/gavink97/limestone-inventory/repository"
	"github.com/gavink97/limestone-inventory/service"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Router interface {
	Initialize() *http.ServeMux
}

type RouterImpl struct {
	database *mongo.Database
	timezone *time.Location
}

type RouterImplParams struct {
	Database *mongo.Database
	Timezone *time.Location
}

func NewRouter(params RouterImplParams) Router {
	return &RouterImpl{
		database: params.Database,
		timezone: params.Timezone,
	}
}

func (r *RouterImpl) Initialize() *http.ServeMux {
	sr := repository.NewStockRepository(repository.StockRepositoryImplParams{
		Database: r.database,
		Timezone: r.timezone,
	})

	ss := service.NewStockService(sr)
	sc := controller.NewStockController(ss)

	mux := http.NewServeMux()
	mux.Handle("POST /notifier", http.HandlerFunc(sc.HandleNotifier))

	mux.Handle("GET /stock", http.HandlerFunc(sc.HandleGetStocklist))
	mux.Handle("GET /stock/{sku}", http.HandlerFunc(sc.HandleGetStockBySku))

	mux.Handle("PUT /stock", http.HandlerFunc(sc.HandleUpdateQuantity))
	mux.Handle("PUT /stock/{sku}", http.HandlerFunc(sc.HandleUpdateQuantityBySku))

	mux.Handle("POST /stock/reserve", http.HandlerFunc(sc.HandleReserveStock))
	mux.Handle("POST /stock/reserve/{sku}", http.HandlerFunc(sc.HandleReserveStockBySku))

	mux.Handle("POST /stock/release", http.HandlerFunc(sc.HandleReleaseReservedStock))
	mux.Handle("POST /stock/release/{sku}", http.HandlerFunc(sc.HandleReleaseReservedStockBySku))

	mux.Handle("POST /stock/commit", http.HandlerFunc(sc.HandleCommitReservedStock))
	mux.Handle("POST /stock/commit/{sku}", http.HandlerFunc(sc.HandleCommitReservedStockBySku))

	return mux
}
