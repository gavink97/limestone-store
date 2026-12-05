package repository

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/gavink97/limestone-inventory/types"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type StockRepository interface {
	CreateStocklist(ctx context.Context, stocklist types.Stocklist) error
	DeleteStocklist(ctx context.Context, stocklist types.Stocklist) error
	UpdateStocklist(ctx context.Context, stocklist types.Stocklist) error
	GetStocklist(ctx context.Context, query url.Values) (types.Stocklist, error)
	UpdateQuantity(ctx context.Context, stocklist types.Stocklist) error
	UpdateQuantityReserved(ctx context.Context, stocklist types.Stocklist) error
}

type StockRepositoryImpl struct {
	collectionName string
	database       *mongo.Database
	timezone       *time.Location
}

type StockRepositoryImplParams struct {
	Database *mongo.Database
	Timezone *time.Location
}

func NewStockRepository(params StockRepositoryImplParams) StockRepository {
	collName := os.Getenv("COLLECTION_NAME")
	if collName == "" {
		collName = "stocklist"
	}

	return &StockRepositoryImpl{
		collectionName: collName,
		database:       params.Database,
		timezone:       params.Timezone,
	}
}

func (r *StockRepositoryImpl) CreateStocklist(ctx context.Context, stocklist types.Stocklist) error {
	coll := r.database.Collection(r.collectionName)

	now := time.Now().In(r.timezone).UnixMilli()

	v := 0

	for i := range stocklist {
		stocklist[i].Quantity = &v
		stocklist[i].QuantityReserved = &v
		stocklist[i].LastUpdated = bson.DateTime(now)
	}

	_, err := coll.InsertMany(ctx, stocklist)
	if err != nil {
		return err
	}

	return nil
}

func (r *StockRepositoryImpl) DeleteStocklist(ctx context.Context, stocklist types.Stocklist) error {
	coll := r.database.Collection(r.collectionName)

	var errs []error

	for _, s := range stocklist {
		result, err := coll.DeleteOne(ctx, bson.M{"sku": s.SKU})
		if err != nil {
			errs = append(errs, err)
			continue
		}

		if result.DeletedCount == 0 {
			errs = append(errs, fmt.Errorf("sku not found: %s", s.SKU))
			continue
		}
	}

	return errors.Join(errs...)
}

func (r *StockRepositoryImpl) UpdateStocklist(ctx context.Context, stocklist types.Stocklist) error {
	coll := r.database.Collection(r.collectionName)

	var errs []error

	for _, s := range stocklist {
		results, err := coll.UpdateOne(ctx,
			bson.M{"item_id": s.ItemID},
			bson.M{
				"$set":         bson.M{"sku": s.SKU},
				"$currentDate": bson.M{"last_updated": true},
			},
		)

		if err != nil {
			errs = append(errs, err)
			continue
		}

		if results.MatchedCount == 0 {
			errs = append(errs, fmt.Errorf("item_id not found: %s", s.ItemID))
			continue
		}
	}

	return errors.Join(errs...)
}

func (r *StockRepositoryImpl) GetStocklist(ctx context.Context, query url.Values) (types.Stocklist, error) {
	coll := r.database.Collection(r.collectionName)

	filter, err := ValuesToBson(query)
	if err != nil {
		return nil, err
	}

	cursor, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	var results types.Stocklist
	err = cursor.All(ctx, &results)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *StockRepositoryImpl) UpdateQuantity(ctx context.Context, stocklist types.Stocklist) error {
	coll := r.database.Collection(r.collectionName)

	var errs []error

	for _, s := range stocklist {
		results, err := coll.UpdateOne(ctx,
			bson.M{"sku": s.SKU},
			bson.M{
				"$set":         bson.M{"quantity": s.Quantity},
				"$currentDate": bson.M{"last_updated": true},
			},
		)

		if err != nil {
			errs = append(errs, err)
			continue
		}

		if results.MatchedCount == 0 {
			errs = append(errs, fmt.Errorf("sku not found: %s", s.SKU))
			continue
		}
	}

	return errors.Join(errs...)
}

func (r *StockRepositoryImpl) UpdateQuantityReserved(ctx context.Context, stocklist types.Stocklist) error {
	coll := r.database.Collection(r.collectionName)

	var errs []error

	for _, s := range stocklist {
		results, err := coll.UpdateOne(ctx,
			bson.M{"sku": s.SKU},
			bson.M{
				"$set":         bson.M{"quantity_reserved": s.QuantityReserved},
				"$currentDate": bson.M{"last_updated": true},
			},
		)

		if err != nil {
			errs = append(errs, err)
			continue
		}

		if results.MatchedCount == 0 {
			errs = append(errs, fmt.Errorf("sku not found: %s", s.SKU))
			continue
		}
	}

	return errors.Join(errs...)
}
