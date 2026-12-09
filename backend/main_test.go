package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestAddSubscriptionValid tests POST /subscriptions with valid URL
func TestAddSubscriptionValid(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{},
		nextID:        1,
	}

	handler := http.HandlerFunc(addSubscription)
	body := bytes.NewBufferString(`{"url": "https://example.com/feed"}`)
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", body)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var result Subscription
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if result.URL != "https://example.com/feed" {
		t.Errorf("Expected URL 'https://example.com/feed', got '%s'", result.URL)
	}

	if result.ID == "" {
		t.Error("Expected non-empty ID")
	}

	if result.AddedAt.IsZero() {
		t.Error("Expected non-zero AddedAt timestamp")
	}
}

// TestAddSubscriptionEmpty tests POST /subscriptions with empty URL
func TestAddSubscriptionEmpty(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{},
		nextID:        1,
	}

	handler := http.HandlerFunc(addSubscription)
	body := bytes.NewBufferString(`{"url": ""}`)
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", body)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var result map[string]string
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if result["error"] == "" {
		t.Error("Expected error message")
	}
}

// TestGetSubscriptionsEmpty tests GET /subscriptions on empty store
func TestGetSubscriptionsEmpty(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{},
		nextID:        1,
	}

	handler := http.HandlerFunc(getSubscriptions)
	req := httptest.NewRequest(http.MethodGet, "/subscriptions", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var result map[string][]Subscription
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if len(result["subscriptions"]) != 0 {
		t.Errorf("Expected 0 subscriptions, got %d", len(result["subscriptions"]))
	}
}

// TestGetSubscriptionsMultiple tests GET /subscriptions returns all added subscriptions
func TestGetSubscriptionsMultiple(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{
			{ID: "1", URL: "https://example1.com/feed", AddedAt: time.Now().UTC()},
			{ID: "2", URL: "https://example2.com/feed", AddedAt: time.Now().UTC()},
		},
		nextID: 3,
	}

	handler := http.HandlerFunc(getSubscriptions)
	req := httptest.NewRequest(http.MethodGet, "/subscriptions", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var result map[string][]Subscription
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if len(result["subscriptions"]) != 2 {
		t.Errorf("Expected 2 subscriptions, got %d", len(result["subscriptions"]))
	}
}

// TestPostThenGetFlow tests complete flow: add 3 subscriptions, verify all in list
func TestPostThenGetFlow(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{},
		nextID:        1,
	}

	// Add 3 subscriptions
	urls := []string{"https://feed1.com", "https://feed2.com", "https://feed3.com"}
	for _, url := range urls {
		handler := http.HandlerFunc(addSubscription)
		body := bytes.NewBufferString(`{"url": "` + url + `"}`)
		req := httptest.NewRequest(http.MethodPost, "/subscriptions", body)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("Failed to add subscription %s: got status %d", url, w.Code)
		}
	}

	// Get all subscriptions
	handler := http.HandlerFunc(getSubscriptions)
	req := httptest.NewRequest(http.MethodGet, "/subscriptions", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	var result map[string][]Subscription
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if len(result["subscriptions"]) != 3 {
		t.Errorf("Expected 3 subscriptions, got %d", len(result["subscriptions"]))
	}

	for i, sub := range result["subscriptions"] {
		if sub.URL != urls[i] {
			t.Errorf("Expected URL %s at index %d, got %s", urls[i], i, sub.URL)
		}
	}
}

// TestDuplicateURLs tests that duplicate URLs create separate entries
func TestDuplicateURLs(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{},
		nextID:        1,
	}

	url := "https://example.com/feed"

	// Add same URL twice
	for i := 0; i < 2; i++ {
		handler := http.HandlerFunc(addSubscription)
		body := bytes.NewBufferString(`{"url": "` + url + `"}`)
		req := httptest.NewRequest(http.MethodPost, "/subscriptions", body)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("Failed to add subscription: got status %d", w.Code)
		}
	}

	// Verify both are in list as separate entries
	handler := http.HandlerFunc(getSubscriptions)
	req := httptest.NewRequest(http.MethodGet, "/subscriptions", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	var result map[string][]Subscription
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if len(result["subscriptions"]) != 2 {
		t.Errorf("Expected 2 subscriptions (duplicates as separate), got %d", len(result["subscriptions"]))
	}

	if result["subscriptions"][0].ID == result["subscriptions"][1].ID {
		t.Error("Expected different IDs for duplicate URLs")
	}
}

// TestMarkupTextRendering tests that markup-like text is returned as-is
func TestMarkupTextRendering(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{},
		nextID:        1,
	}

	markupText := `<script>alert('XSS')</script>`
	handler := http.HandlerFunc(addSubscription)
	body := bytes.NewBufferString(`{"url": "` + markupText + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", body)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var result Subscription
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if result.URL != markupText {
		t.Errorf("Expected URL to be returned as-is, got %s", result.URL)
	}
}

// TestWhitespaceOnlyRejected tests that whitespace-only input is rejected
func TestWhitespaceOnlyRejected(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{},
		nextID:        1,
	}

	handler := http.HandlerFunc(addSubscription)
	body := bytes.NewBufferString(`{"url": "   "}`)
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", body)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestInvalidJSON tests that malformed JSON returns error
func TestInvalidJSON(t *testing.T) {
	store = &SubscriptionStore{
		subscriptions: []Subscription{},
		nextID:        1,
	}

	handler := http.HandlerFunc(addSubscription)
	body := bytes.NewBufferString(`{invalid json}`)
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", body)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var result map[string]string
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if result["error"] == "" {
		t.Error("Expected error message for invalid JSON")
	}
}
