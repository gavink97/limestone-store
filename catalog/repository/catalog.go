package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	"github.com/gavink97/limestone-catalog/types"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ItemRepository interface {
	CreateIndexes(ctx context.Context) error
	CreateItems(ctx context.Context, items types.Items) ([]any, error)
	DeleteItem(ctx context.Context, sku string) error
	GetItems(ctx context.Context, query url.Values) (types.Items, error)
	UpdateItems(ctx context.Context, item types.ItemUpdates) (types.Stocklist, error)
}

type ItemRepositoryImpl struct {
	collectionName string
	database       *mongo.Database
	timezone       *time.Location
}

type ItemRepositoryImplParams struct {
	Database *mongo.Database
	Timezone *time.Location
}

func NewItemRepository(params ItemRepositoryImplParams) ItemRepository {
	collName := os.Getenv("COLLECTION_NAME")
	if collName == "" {
		collName = "items"
	}

	cri := &ItemRepositoryImpl{
		collectionName: collName,
		database:       params.Database,
		timezone:       params.Timezone,
	}

	err := cri.CreateIndexes(context.TODO())
	if err != nil {
		log.Println(err)
	}

	return cri
}

func (r *ItemRepositoryImpl) CreateIndexes(ctx context.Context) error {
	_, err := r.database.Collection(r.collectionName).Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "sku", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	return err
}

func (r *ItemRepositoryImpl) CreateItems(ctx context.Context, items types.Items) ([]any, error) {
	coll := r.database.Collection(r.collectionName)

	now := time.Now().In(r.timezone).UnixMilli()

	for i := range items {
		items[i].CreatedAt = bson.DateTime(now)
		items[i].LastUpdated = bson.DateTime(now)
	}

	results, err := coll.InsertMany(ctx, items)
	if err != nil {
		return nil, err
	}

	return results.InsertedIDs, nil

}

func (r *ItemRepositoryImpl) DeleteItem(ctx context.Context, sku string) error {
	coll := r.database.Collection(r.collectionName)

	result, err := coll.DeleteOne(ctx, bson.M{"sku": sku})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("sku not found: %s", sku)
	}

	return nil
}

func (r *ItemRepositoryImpl) GetItems(ctx context.Context, query url.Values) (types.Items, error) {
	coll := r.database.Collection(r.collectionName)

	filter, err := ValuesToBson(query)
	if err != nil {
		return nil, err
	}

	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	var results types.Items
	err = cursor.All(ctx, &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *ItemRepositoryImpl) UpdateItems(ctx context.Context, items types.ItemUpdates) (types.Stocklist, error) {
	coll := r.database.Collection(r.collectionName)

	its, err := r.GetItems(ctx, url.Values{})
	if err != nil {
		return nil, err
	}

	skuToId := make(map[string]bson.ObjectID)

	for _, item := range its {
		skuToId[item.SKU] = item.ID
	}

	var errs []error
	var passed types.Stocklist

	for _, item := range items {
		results, err := coll.UpdateOne(ctx,
			bson.M{"sku": item.SKU},
			bson.M{
				"$set":         item.Item,
				"$currentDate": bson.M{"last_updated": true},
			},
		)

		if err != nil {
			errs = append(errs, err)
			continue
		}

		if results.MatchedCount == 0 {
			errs = append(errs, fmt.Errorf("sku not found: %s", item.SKU))
			continue
		}

		if item.SKUUpdate() {
			passed = append(passed, types.Stock{
				ItemID: skuToId[item.SKU],
				SKU:    item.Item.SKU,
			})
		}
	}

	return passed, errors.Join(errs...)
}
