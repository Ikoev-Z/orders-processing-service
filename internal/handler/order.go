package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"test-project/internal/domain"
	"test-project/internal/queue"
	"test-project/internal/repository"
)

func CreateOrder(repo repository.OrderRepository, producer *queue.Producer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		order := domain.NewOrder(req.Payload)
		if err := repo.Create(r.Context(), order); err != nil {
			log.Printf("create order error: %v", err)
			http.Error(w, "create failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if err := producer.PublishOrderID(r.Context(), order.ID); err != nil {
			log.Printf("publish order_id=%d error: %v", order.ID, err)
			http.Error(w, "queue publish failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":     order.ID,
			"status": order.Status,
		})
	}
}
