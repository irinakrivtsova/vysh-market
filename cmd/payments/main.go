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
	"github.com/irinakrivtsova/vysh-market/internal/payments/httpapi"
	"github.com/irinakrivtsova/vysh-market/internal/payments/service"
	"github.com/irinakrivtsova/vysh-market/internal/payments/storage"
)

const serverAddr = ":8081"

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
		return fmt.Errorf("open payments database: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = db.PingContext(ctx)
	cancel()
	if err != nil {
		return fmt.Errorf("connect to payments database: %w", err)
	}

	repository := storage.New(db)
	payments := service.New(repository)

	brokerURL := os.Getenv("RABBITMQ_URL")
	if brokerURL == "" {
		brokerURL = "amqp://guest:guest@localhost:5672/"
	}
	workerCtx, stop := context.WithCancel(context.Background())
	defer stop()
	go messaging.RunConsumer(workerCtx, brokerURL, events.RequestQueue, repository.SavePaymentRequest)
	go service.RunInbox(workerCtx, repository)
	go messaging.RunOutbox(workerCtx, repository, messaging.New(brokerURL, events.ResultQueue))

	return http.ListenAndServe(serverAddr, httpapi.New(payments))
}
