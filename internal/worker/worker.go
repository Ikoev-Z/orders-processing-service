package worker

import (
	"context"
	"log"
	"strconv"
	"sync"

	"test-project/internal/domain"
	"test-project/internal/repository"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Run(ctx context.Context, repo repository.OrderRepository, diliveries <-chan amqp.Delivery, numworkers int) {
	wg := sync.WaitGroup{}
	for i := 0; i < numworkers; i++ {
		wg.Add(1)
		id := i + 1
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					log.Printf("worker %d: shutdown", id)
					return
				case d, ok := <-diliveries:
					if !ok {
						return
					}
					handleDelivery(ctx, repo, id, d)
				}
			}
		}()
	}
	wg.Wait()

}

func handleDelivery(ctx context.Context, repo repository.OrderRepository, workerID int, d amqp.Delivery) {
	orderID, err := strconv.ParseInt(string(d.Body), 10, 64)
	if err != nil {
		log.Printf("worker %d: invalid order id body %s: %v", workerID, d.Body, err)
		_ = d.Nack(false, false)
		return
	}
	_ = repo.UpdateStatus(ctx, orderID, domain.StatusProcessing)
	if err := repo.UpdateStatus(ctx, orderID, domain.StatusCompleted); err != nil {
		log.Printf("worker %d: update status order_id=%d: %v", workerID, orderID, err)
		_ = d.Nack(false, true)
		return
	}
	_ = d.Ack(false)
	log.Printf("worker %d: completed order_id=%d", workerID, orderID)
}
