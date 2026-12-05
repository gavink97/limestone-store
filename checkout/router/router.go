package router

import (
	"net/http"
	"time"

	"github.com/gavink97/limestone-checkout/controller"
	"github.com/gavink97/limestone-checkout/repository"
	"github.com/gavink97/limestone-checkout/service"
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
	orderRepo := repository.NewOrderRepository(repository.OrderRepositoryImplParams{
		Database: r.database,
		Timezone: r.timezone,
	})

	itemRepo := repository.NewItemRepository()
	stockRepo := repository.NewStockRepository()

	itemService := service.NewItemService(itemRepo)
	stockService := service.NewStockService(stockRepo)

	orderService := service.NewOrderService(service.OrderServiceImplParams{
		OrderRepository: orderRepo,
		StockService:    stockService,
		ItemService:     itemService,
	})

	oc := controller.NewOrderController(orderService)

	mux := http.NewServeMux()
	mux.Handle("GET /order", http.HandlerFunc(oc.HandleGetOrders))
	mux.Handle("GET /order/{id}", http.HandlerFunc(oc.HandleGetOrderById))

	mux.Handle("POST /order", http.HandlerFunc(oc.HandleCreateOrder))

	mux.Handle("PUT /order/{id}", http.HandlerFunc(oc.HandleUpdateOrderById))
	mux.Handle("PUT /order/status/{id}", http.HandlerFunc(oc.HandleUpdateOrderStatusById))

	return mux
}
