package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync/atomic"
)

func NewHandler(logger *slog.Logger, readiness *atomic.Bool) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /live", live)
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ready(w, r, readiness)
	})

	products := map[string]Product{
		"1": {ID: "1", Name: "Product 1"},
		"2": {ID: "2", Name: "Product 2"},
		"3": {ID: "3", Name: "Product 3"},
	}

	mux.HandleFunc("GET /v1/products/{id}", func(w http.ResponseWriter, r *http.Request) {
		getProduct(w, r, products)
	})

	return requestMetadata(
		requestLogging(logger, mux),
	)
}

func live(w http.ResponseWriter, _ *http.Request) {
	writeHealthResponse(w, "live", http.StatusOK)
}

func ready(w http.ResponseWriter, _ *http.Request, readiness *atomic.Bool) {
	if readiness.Load() {
		writeHealthResponse(w, "ready", http.StatusOK)
	} else {
		writeHealthResponse(w, "not_ready", http.StatusServiceUnavailable)
	}
}

func getProduct(w http.ResponseWriter, r *http.Request, products map[string]Product) {
	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("id")

	if item, ok := products[id]; ok {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(item)
	} else {
		missingProduct(w, r)
	}
}

func missingProduct(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotFound)

	_ = json.NewEncoder(w).Encode(errorResponse{
		Error: "product not found",
	})
}

func writeHealthResponse(w http.ResponseWriter, status string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(healthResponse{
		Status: status,
	})
}

type healthResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type Product struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
