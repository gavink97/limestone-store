package router

import (
	"net/http"
	"time"

	"github.com/gavink97/limestone-catalog/controller"
	"github.com/gavink97/limestone-catalog/repository"
	"github.com/gavink97/limestone-catalog/service"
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
	cr := repository.NewItemRepository(repository.ItemRepositoryImplParams{
		Database: r.database,
		Timezone: r.timezone,
	})

	cs := service.NewItemService(cr)
	cc := controller.NewItemController(cs)

	mux := http.NewServeMux()
	mux.Handle("GET /items", http.HandlerFunc(cc.HandleGettems))
	mux.Handle("GET /items/{sku}", http.HandlerFunc(cc.HandleGetItemBySku))

	mux.Handle("POST /items", http.HandlerFunc(cc.HandleCreateItems))

	mux.Handle("PUT /items", http.HandlerFunc(cc.HandleUpdateItems))
	mux.Handle("PUT /items/{sku}", http.HandlerFunc(cc.HandleUpdateItemBySku))

	mux.Handle("DELETE /items/{sku}", http.HandlerFunc(cc.HandleRemoveItem))

	return mux
}
