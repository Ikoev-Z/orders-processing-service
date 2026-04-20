package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"test-project/internal/config"
	"test-project/internal/handler"
	"test-project/internal/queue"
	"test-project/internal/repository"
	"test-project/internal/worker"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := config.Load("../.env")
	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}
	log.Println("connected to db")

	conn, err := queue.Connect(cfg.AMQPURL)
	if err != nil {
		log.Fatalf("connect rabbitmq: %v", err)
	}
	defer conn.Close()

	producer, err := queue.NewProducer(conn, cfg.QueueName)
	if err != nil {
		log.Fatalf("queue producer: %v", err)
	}
	defer producer.Close()

	consumer, err := queue.NewConsumer(conn, cfg.QueueName)
	if err != nil {
		log.Fatalf("queue consumer: %v", err)
	}
	defer consumer.Close()

	repo := repository.NewOrderRepository(db)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	deliveries, err := consumer.Consume(ctx)
	if err != nil {
		log.Fatalf("consume: %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		worker.Run(ctx, repo, deliveries, cfg.Workers)
	}()

	http.HandleFunc("/orders", handler.CreateOrder(repo, producer))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")

		_, err = w.Write([]byte("POST /orders with JSON {\"payload\": ...} to create an order"))
		if err != nil {
			log.Printf("write: %v", err)
		}
	})

	srv := &http.Server{Addr: ":8080"}
	go func() {
		log.Println("starting server on port 8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("listen and serve: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("shutting down server")

	cancel()
	_ = consumer.Close()
	wg.Wait()
	_ = producer.Close()

	shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("bye")
}
