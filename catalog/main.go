package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gavink97/limestone-catalog/repository"
	"github.com/gavink97/limestone-catalog/router"
	"github.com/gavink97/limestone-catalog/service"
	"github.com/gavink97/limestone-catalog/types"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func initDemoMode(cr repository.ItemRepository) error {
	cs := service.NewItemService(cr)

	sampleFile := os.Getenv("DEMO_SAMPLE_FILE")
	if sampleFile == "" {
		return errors.New("environment variable DEMO_SAMPLE_FILE is required for demo mode")
	}

	it, err := cr.GetItems(context.TODO(), url.Values{})
	if err != nil {
		return err
	}

	if len(it) > 0 {
		return errors.New("catalog must be in an initial state to insert sample file contents")
	}

	data, err := os.ReadFile(sampleFile)
	if err != nil {
		return err
	}

	var items types.Items
	err = json.Unmarshal(data, &items)
	if err != nil {
		return err
	}

	err = cs.CreateItems(context.TODO(), items)
	if err != nil {
		return err
	}

	log.Println("catalog is now initialized with sample file contents")
	log.Println("you may disable demo mode")

	return nil
}

func main() {
	uri := os.Getenv("MONGODB_URI")
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		panic(err)
	}

	defer func() {
		err := client.Disconnect(context.TODO())
		if err != nil {
			panic(err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		panic(err)
	}

	log.Println("connected to MongoDB")

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "catalog"
	}

	tz := os.Getenv("TZ")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		log.Fatal(err)
	}

	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	addr := fmt.Sprintf("%s:%s", host, port)

	mux := router.NewRouter(router.RouterImplParams{
		Database: client.Database(dbName),
		Timezone: loc,
	}).Initialize()

	killSig := make(chan os.Signal, 1)
	signal.Notify(killSig, os.Interrupt, syscall.SIGTERM)

	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		err := srv.ListenAndServe()

		if errors.Is(err, http.ErrServerClosed) {
			log.Println("server shutdown complete")
		} else if err != nil {
			log.Fatalf("fatal server error: %v\n", err)
		}
	}()

	log.Printf("server started at %s\n", addr)

	demo := os.Getenv("DEMO_MODE")
	if demo == "1" {
		cr := repository.NewItemRepository(repository.ItemRepositoryImplParams{
			Database: client.Database(dbName),
			Timezone: loc,
		})

		err := initDemoMode(cr)
		if err != nil {
			log.Println(err)
		}
	}

	<-killSig
	log.Println("shutting down server")
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = srv.Shutdown(ctx)
	if err != nil {
		log.Fatalf("fatal server error: %v\n", err)
	}
}
