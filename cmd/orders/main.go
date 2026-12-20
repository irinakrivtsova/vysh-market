package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"

	"github.com/irinakrivtsova/vysh-market/internal/events"
	"github.com/irinakrivtsova/vysh-market/internal/messaging"
	"github.com/irinakrivtsova/vysh-market/internal/orders/httpapi"
	"github.com/irinakrivtsova/vysh-market/internal/orders/service"
	"github.com/irinakrivtsova/vysh-market/internal/orders/storage"
)

const serverAddr = ":8082"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}

	db, err := sql.Open("postgres", url)
	if err != nil {
		return fmt.Errorf("open orders database: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = db.PingContext(ctx)
	cancel()
	if err != nil {
		return fmt.Errorf("connect to orders database: %w", err)
	}

	repository := storage.New(db)
	orders := service.New(repository)

	brokerURL := os.Getenv("RABBITMQ_URL")
	if brokerURL == "" {
		brokerURL = "amqp://guest:guest@localhost:5672/"
	}
	workerCtx, stop := context.WithCancel(context.Background())
	defer stop()
	go messaging.RunOutbox(workerCtx, repository, messaging.New(brokerURL, events.RequestQueue))
	go messaging.RunConsumer(workerCtx, brokerURL, events.ResultQueue, repository.ApplyPaymentResult)

	return http.ListenAndServe(serverAddr, httpapi.New(orders))
}
