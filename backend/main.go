package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Subscription represents a feed subscription
type Subscription struct {
	ID      string    `json:"id"`
	URL     string    `json:"url"`
	AddedAt time.Time `json:"added_at"`
}

// SubscriptionStore manages subscriptions in memory
type SubscriptionStore struct {
	mu            sync.Mutex
	subscriptions []Subscription
	nextID        int64
}

var store = &SubscriptionStore{
	subscriptions: []Subscription{},
	nextID:        1,
}

// corsMiddleware adds CORS headers to responses
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allowedOrigin := "http://localhost:3000"
		origin := r.Header.Get("Origin")
		if origin == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}

// addSubscription handles POST /subscriptions
func addSubscription(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"error": "Invalid JSON in request body"}`)
		return
	}

	if strings.TrimSpace(req.URL) == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"error": "URL is required and must not be empty"}`)
		return
	}

	store.mu.Lock()
	sub := Subscription{
		ID:      fmt.Sprintf("%d", store.nextID),
		URL:     req.URL,
		AddedAt: time.Now().UTC(),
	}
	store.subscriptions = append(store.subscriptions, sub)
	store.nextID++
	store.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

// getSubscriptions handles GET /subscriptions
func getSubscriptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	store.mu.Lock()
	list := make([]Subscription, len(store.subscriptions))
	copy(list, store.subscriptions)
	store.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{"subscriptions": list})
}

// subscriptionsHandler routes POST and GET to appropriate handlers
func subscriptionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		addSubscription(w, r)
	} else if r.Method == http.MethodGet {
		getSubscriptions(w, r)
	} else if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
	} else {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/subscriptions", corsMiddleware(subscriptionsHandler))

	fmt.Println("RSS Reader API starting on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
