package repository

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/gavink97/limestone-checkout/types"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, order types.Order) (types.Order, error)
	GetOrders(ctx context.Context, query url.Values) (types.Orders, error)
	UpdateOrder(ctx context.Context, order types.Order) error
	UpdateOrderStatus(ctx context.Context, order types.Order) error
}

type OrderRepositoryImpl struct {
	collectionName string
	database       *mongo.Database
	timezone       *time.Location
}

type OrderRepositoryImplParams struct {
	Database *mongo.Database
	Timezone *time.Location
}

func NewOrderRepository(params OrderRepositoryImplParams) OrderRepository {
	collName := os.Getenv("COLLECTION_NAME")
	if collName == "" {
		collName = "orders"
	}

	return &OrderRepositoryImpl{
		collectionName: collName,
		database:       params.Database,
		timezone:       params.Timezone,
	}
}

func (r *OrderRepositoryImpl) CreateOrder(ctx context.Context, order types.Order) (types.Order, error) {
	coll := r.database.Collection(r.collectionName)

	now := time.Now().In(r.timezone).UnixMilli()

	order.CreatedAt = bson.DateTime(now)
	order.LastUpdated = bson.DateTime(now)

	results, err := coll.InsertOne(ctx, order)
	if err != nil {
		return types.Order{}, err
	}

	orderId, ok := results.InsertedID.(bson.ObjectID)
	if !ok {
		return types.Order{}, errors.New("")
	}

	order.ID = orderId

	return order, nil
}

func (r *OrderRepositoryImpl) GetOrders(ctx context.Context, query url.Values) (types.Orders, error) {
	coll := r.database.Collection(r.collectionName)

	filter, err := ValuesToBson(query)
	if err != nil {
		return nil, err
	}

	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	var results types.Orders
	err = cursor.All(ctx, &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *OrderRepositoryImpl) UpdateOrder(ctx context.Context, order types.Order) error {
	coll := r.database.Collection(r.collectionName)

	set := types.Order{
		Items: order.Items,
		Total: order.Total,
	}

	results, err := coll.UpdateOne(ctx,
		bson.M{"_id": order.ID},
		bson.M{
			"$set":         set,
			"$currentDate": bson.M{"last_updated": true},
		},
	)

	if err != nil {
		return err
	}

	if results.MatchedCount == 0 {
		return fmt.Errorf("id not found: %s", order.ID)
	}

	return nil
}

func (r *OrderRepositoryImpl) UpdateOrderStatus(ctx context.Context, order types.Order) error {
	coll := r.database.Collection(r.collectionName)

	results, err := coll.UpdateOne(ctx,
		bson.M{"_id": order.ID},
		bson.M{
			"$set":         bson.M{"status": order.Status},
			"$currentDate": bson.M{"last_updated": true},
		},
	)

	if err != nil {
		return err
	}

	if results.MatchedCount == 0 {
		return fmt.Errorf("id not found: %s", order.ID)
	}

	return nil
}
