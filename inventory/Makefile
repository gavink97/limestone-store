repository-mocks:
	mockgen -destination ./mocks/inventory-repository.go -package mocks github.com/gavink97/limestone-inventory/repository StockRepository

service-mocks:
	mockgen -destination ./mocks/inventory-service.go -package mocks github.com/gavink97/limestone-inventory/service StockService

mocks: repository-mocks service-mocks

test: mocks
	go test -race -v -timeout 30s ./...
