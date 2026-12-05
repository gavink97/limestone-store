repository-mocks:
	mockgen -destination ./mocks/catalog-repository.go -package mocks github.com/gavink97/limestone-catalog/repository ItemRepository &&\
	mockgen -destination ./mocks/inventory-repository.go -package mocks github.com/gavink97/limestone-catalog/repository StockRepository

service-mocks:
	mockgen -destination ./mocks/catalog-service.go -package mocks github.com/gavink97/limestone-catalog/service ItemService

mocks: repository-mocks service-mocks

test: mocks
	go test -race -v -timeout 30s ./...
