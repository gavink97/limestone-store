package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/url"

	"github.com/gavink97/limestone-checkout/repository"
	"github.com/gavink97/limestone-checkout/types"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type OrderService interface {
	CreateOrder(ctx context.Context, order types.Order) (types.Order, error)
	GetOrders(ctx context.Context, query url.Values) (types.Orders, error)
	UpdateOrder(ctx context.Context, order types.Order) error
	UpdateOrderStatus(ctx context.Context, order types.Order) error
}

type OrderServiceImpl struct {
	orderRepository repository.OrderRepository
	stockService    StockService
	itemService     ItemService
}

type OrderServiceImplParams struct {
	OrderRepository repository.OrderRepository
	StockService    StockService
	ItemService     ItemService
}

func NewOrderService(params OrderServiceImplParams) OrderService {
	return &OrderServiceImpl{
		orderRepository: params.OrderRepository,
		stockService:    params.StockService,
		itemService:     params.ItemService,
	}
}

func (s *OrderServiceImpl) CreateOrder(ctx context.Context, order types.Order) (types.Order, error) {
	var skus []string
	for _, item := range order.Items {
		skus = append(skus, item.SKU)
	}

	items, err := s.itemService.GetItems(&url.Values{"sku": skus})
	if err != nil {
		return types.Order{}, err
	}

	stocklist, err := s.stockService.GetStock(&url.Values{"sku": skus})
	if err != nil {
		return types.Order{}, err
	}

	itemMapBySKU := make(map[string]types.Item)
	itemMapByID := make(map[bson.ObjectID]types.Item)
	for _, item := range items {
		itemMapBySKU[item.SKU] = item
		itemMapByID[item.ID] = item
	}

	stockMapBySKU := make(map[string]types.Stock)
	stockMapByID := make(map[bson.ObjectID]types.Stock)
	for _, stock := range stocklist {
		stockMapBySKU[stock.SKU] = stock
		stockMapByID[stock.ItemID] = stock
	}

	total := 0
	var sl types.Stocklist

	for i, orderItem := range order.Items {
		var item types.Item
		var stock types.Stock
		var ok bool

		if orderItem.ItemID == bson.NilObjectID {
			item, ok = itemMapBySKU[orderItem.SKU]
			if !ok {
				return types.Order{}, fmt.Errorf("item sku not found: %s", orderItem.SKU)
			}

			stock, ok = stockMapBySKU[orderItem.SKU]
			if !ok {
				return types.Order{}, fmt.Errorf("stock sku not found: %s", orderItem.SKU)
			}
		} else {
			item, ok = itemMapByID[orderItem.ItemID]
			if !ok {
				return types.Order{}, fmt.Errorf("item id not found: %s", orderItem.ItemID)
			}

			stock, ok = stockMapByID[orderItem.ItemID]
			if !ok {
				return types.Order{}, fmt.Errorf("stock id not found: %s", orderItem.ItemID)
			}
		}

		if orderItem.Quantity > *stock.Quantity {
			return types.Order{}, fmt.Errorf("not enough stock available: %s", orderItem.SKU)
		}

		price := item.Price
		if orderItem.Price != nil {
			price = types.DerefInt(orderItem.Price)
		} else {
			order.Items[i].Price = &item.Price
		}

		order.Items[i].SKU = item.SKU
		order.Items[i].ItemID = item.ID

		*stock.QuantityReserved += orderItem.Quantity
		*stock.Quantity -= orderItem.Quantity

		stockMapBySKU[stock.SKU] = stock
		stockMapByID[stock.ItemID] = stock

		total += price * orderItem.Quantity

		sl = append(sl, types.Stock{
			SKU:              item.SKU,
			QuantityReserved: &orderItem.Quantity,
		})
	}

	order.Total = total
	order.Status = "pending"

	o, err := s.orderRepository.CreateOrder(ctx, order)
	if err != nil {
		return types.Order{}, err
	}

	err = s.stockService.ReserveStock(sl)
	if err != nil {
		return types.Order{}, err
	}

	return o, nil
}

func (s *OrderServiceImpl) GetOrders(ctx context.Context, query url.Values) (types.Orders, error) {
	return s.orderRepository.GetOrders(ctx, query)
}

func DiffOrderItems(oldItems, newItems types.OrderItems) types.StockDeltas {
	oldQty := make(map[string]int)
	newQty := make(map[string]int)

	for _, it := range oldItems {
		oldQty[it.SKU] += it.Quantity
	}
	for _, it := range newItems {
		newQty[it.SKU] += it.Quantity
	}

	skus := make(map[string]struct{}, len(oldQty)+len(newQty))
	for sku := range oldQty {
		skus[sku] = struct{}{}
	}
	for sku := range newQty {
		skus[sku] = struct{}{}
	}

	deltas := make(types.StockDeltas, 0, len(skus))
	for sku := range skus {
		delta := newQty[sku] - oldQty[sku]
		if delta != 0 {
			deltas = append(deltas, types.StockDelta{SKU: sku, Quantity: delta})
		}
	}
	return deltas
}

// currently update destructively removes items that are not defined on update, maybe for record keeping purposes its better to instead make their quantity 0
func (s *OrderServiceImpl) UpdateOrder(ctx context.Context, order types.Order) error {
	currentOrders, err := s.GetOrders(ctx, url.Values{"id": {order.ID.Hex()}})
	if err != nil {
		return err
	}

	if len(currentOrders) != 1 {
		return errors.New("unable to find the current order")
	}

	if currentOrders[0].Status != "pending" {
		return errors.New("cannot update the status of an order that's not pending")
	}

	var skus []string
	var itemIds []string

	for _, item := range order.Items {
		if item.SKU == "" {
			itemIds = append(itemIds, item.ItemID.Hex())
		} else {
			skus = append(skus, item.SKU)
		}
	}

	for _, item := range currentOrders[0].Items {
		skus = append(skus, item.SKU)
	}

	stockMap := make(map[string]types.Stock)

	var allSkus []string

	if len(itemIds) > 0 {
		stocklistItemIds, err := s.stockService.GetStock(&url.Values{"item_id": itemIds})
		if err != nil {
			return err
		}

		for _, stock := range stocklistItemIds {
			stockMap[stock.SKU] = stock
			allSkus = append(allSkus, stock.SKU)
		}
	}

	stocklist, err := s.stockService.GetStock(&url.Values{"sku": skus})
	if err != nil {
		return err
	}

	for _, stock := range stocklist {
		stockMap[stock.SKU] = stock
		allSkus = append(allSkus, stock.SKU)
	}

	itemMap := make(map[string]types.Item)

	items, err := s.itemService.GetItems(&url.Values{"sku": allSkus})
	if err != nil {
		return err
	}

	for _, item := range items {
		itemMap[item.SKU] = item
	}

	deltas := DiffOrderItems(currentOrders[0].Items, order.Items)

	var reserveList types.Stocklist
	var releaseList types.Stocklist

	for _, d := range deltas {
		stock, ok := stockMap[d.SKU]
		if !ok {
			return fmt.Errorf("invalid item sku: %s", d.SKU)
		}

		newReserved := types.DerefInt(stock.QuantityReserved) + d.Quantity
		if newReserved < 0 {
			return fmt.Errorf("cannot release more stock than is reserved for sku %s", d.SKU)
		}

		if types.DerefInt(stock.Quantity) < d.Quantity {
			return fmt.Errorf("%s quantity not available", d.SKU)
		}

		reserveEntry := types.Stock{
			SKU:              d.SKU,
			QuantityReserved: new(int(math.Abs(float64(d.Quantity)))),
		}

		releaseEntry := types.Stock{
			SKU:      d.SKU,
			Quantity: new(int(math.Abs(float64(d.Quantity)))),
		}

		if d.Quantity > 0 {
			reserveList = append(reserveList, reserveEntry)
		} else {
			releaseList = append(releaseList, releaseEntry)
		}
	}

	var total int
	for i, item := range order.Items {
		stockItem, ok := stockMap[item.SKU]
		if !ok {
			return errors.New("item sku not found in stockmap")
		}

		price := itemMap[item.SKU].Price
		if item.Price != nil {
			price = types.DerefInt(item.Price)
		}

		order.Items[i].Price = &price
		order.Items[i].ItemID = stockItem.ItemID
		total += (price) * (item.Quantity)
	}

	order.Total = total

	if len(reserveList) > 0 {
		err := s.stockService.ReserveStock(reserveList)
		if err != nil {
			return err
		}
	}

	if len(releaseList) > 0 {
		err := s.stockService.ReleaseStock(releaseList)
		if err != nil {
			return err
		}
	}

	return s.orderRepository.UpdateOrder(ctx, order)
}

func (s *OrderServiceImpl) UpdateOrderStatus(ctx context.Context, order types.Order) error {
	currentOrders, err := s.GetOrders(ctx, url.Values{"id": {order.ID.Hex()}})
	if err != nil {
		return err
	}

	if len(currentOrders) != 1 {
		return errors.New("unable to find the current order")
	}

	currentOrder := currentOrders[0]

	var skus []string
	for _, item := range currentOrder.Items {
		skus = append(skus, item.SKU)
	}

	stocklist, err := s.stockService.GetStock(&url.Values{"sku": skus})
	if err != nil {
		return err
	}

	stockMap := make(map[string]types.Stock)

	for _, stock := range stocklist {
		stockMap[stock.SKU] = stock
	}

	var releaseStocklist types.Stocklist

	switch currentOrder.Status {
	case "cancelled":
		return errors.New("cannot change status of cancelled order")
	case "refunded":
		return errors.New("cannot change status of refunded order")

	case "paid":
		switch order.Status {
		case "pending":
			return errors.New("unable to change order status from paid to pending")
		case "paid":
			return errors.New("order already status paid")
		case "cancelled":
			return errors.New("unable to change order status from paid to cancelled")
		case "refunded":
			// refund code
		}

	case "pending":
		switch order.Status {
		case "refunded":
			return errors.New("cannot refund a pending order, cancel it")
		case "pending":
			return errors.New("order already status pending")
		case "paid":
			for _, orderItem := range currentOrder.Items {
				stock, ok := stockMap[orderItem.SKU]
				if !ok {
					log.Printf("%s not present in stock map\n", orderItem.SKU)
					log.Println("updating order status without modifying stocklist")
					return s.orderRepository.UpdateOrderStatus(ctx, order)
				}

				if (types.DerefInt(stock.QuantityReserved) - orderItem.Quantity) < 0 {
					// not sure if we should error out or just write quantityreserved as 0
					return errors.New("unable to release stock as stock quantity reserved is less than order quantity")
				}

				releaseStocklist = append(releaseStocklist, types.Stock{
					SKU:      orderItem.SKU,
					Quantity: &orderItem.Quantity,
				})

				stock.QuantityReserved = new(types.DerefInt(stock.QuantityReserved) - orderItem.Quantity)
				stockMap[orderItem.SKU] = stock
			}

			err := s.stockService.CommitStock(releaseStocklist)
			if err != nil {
				return err
			}

		case "cancelled":
			for _, orderItem := range currentOrder.Items {
				stock, ok := stockMap[orderItem.SKU]
				if !ok {
					log.Printf("%s not present in stock map\n", orderItem.SKU)
					log.Println("updating order status without modifying stocklist")
					return s.orderRepository.UpdateOrderStatus(ctx, order)
				}

				releaseStocklist = append(releaseStocklist, types.Stock{
					SKU:      orderItem.SKU,
					Quantity: &orderItem.Quantity,
				})

				stock.QuantityReserved = new(types.DerefInt(stock.QuantityReserved) - orderItem.Quantity)
				stock.Quantity = new(types.DerefInt(stock.Quantity) + orderItem.Quantity)
				stockMap[orderItem.SKU] = stock
			}

			err := s.stockService.ReleaseStock(releaseStocklist)
			if err != nil {
				return err
			}
		}
	default:
		// bad status, update to new status
	}

	return s.orderRepository.UpdateOrderStatus(ctx, order)
}
