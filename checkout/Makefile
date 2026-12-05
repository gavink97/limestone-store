repository-mocks:
	mockgen -destination ./mocks/checkout-repository.go -package mocks github.com/gavink97/limestone-checkout/repository OrderRepository &&\
	mockgen -destination ./mocks/catalog-repository.go -package mocks github.com/gavink97/limestone-checkout/repository ItemRepository
	mockgen -destination ./mocks/inventory-repository.go -package mocks github.com/gavink97/limestone-checkout/repository StockRepository

service-mocks:
	mockgen -destination ./mocks/checkout-service.go -package mocks github.com/gavink97/limestone-checkout/service OrderService

mocks: repository-mocks service-mocks

test: mocks
	go test -race -v -timeout 30s ./...
