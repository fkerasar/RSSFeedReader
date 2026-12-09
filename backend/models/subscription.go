package main

import (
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
