package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gavink97/limestone-inventory/router"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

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
		dbName = "inventory"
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

	<-killSig
	log.Println("shutting down server")
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = srv.Shutdown(ctx)
	if err != nil {
		log.Fatalf("fatal server error: %v\n", err)
	}
}
