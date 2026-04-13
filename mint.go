// Package mint provides a thin client for the Vylth Mint billing API.
//
// Usage:
//
//	client := mint.New("https://api.mint.vylth.com", os.Getenv("MINT_API_KEY"))
//	err := client.TrackEvent(ctx, "api_request", customerID, map[string]interface{}{"count": 1})
package mint

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is the Vylth Mint API client.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// New creates a new Mint client.
func New(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// TrackEvent fires a single usage event to Mint.
// code is the billable metric code (e.g. "api_request", "wallet_created").
// customerID is the product's external customer ID registered in Mint.
// properties are additional event dimensions (e.g. {"count": 1}).
func (c *Client) TrackEvent(ctx context.Context, code string, customerID string, properties map[string]interface{}) error {
	payload := map[string]interface{}{
		"event": map[string]interface{}{
			"transaction_id":      newTransactionID(),
			"external_customer_id": customerID,
			"code":                code,
			"timestamp":           time.Now().Unix(),
			"properties":          properties,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("mint: marshal event: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/events", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("mint: build request: %w", err)
	}
	c.setHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("mint: POST event: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("mint: POST event returned %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

// GetSubscription returns the active subscription for a customer.
// Returns nil, nil if the customer has no active subscription.
func (c *Client) GetSubscription(ctx context.Context, customerID string) (*Subscription, error) {
	url := fmt.Sprintf("%s/api/v1/subscriptions?external_customer_id=%s&status=active", c.baseURL, customerID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("mint: build request: %w", err)
	}
	c.setHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mint: GET subscriptions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("mint: GET subscriptions returned %d: %s", resp.StatusCode, string(b))
	}

	var result struct {
		Subscriptions []Subscription `json:"subscriptions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("mint: decode subscriptions: %w", err)
	}
	if len(result.Subscriptions) == 0 {
		return nil, nil
	}
	return &result.Subscriptions[0], nil
}

// GetUsage returns the current billing period usage for a customer.
func (c *Client) GetUsage(ctx context.Context, customerID string) (*Usage, error) {
	url := fmt.Sprintf("%s/api/v1/customers/%s/current_usage", c.baseURL, customerID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("mint: build request: %w", err)
	}
	c.setHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mint: GET current_usage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("mint: GET current_usage returned %d: %s", resp.StatusCode, string(b))
	}

	var result struct {
		CustomerUsage Usage `json:"customer_usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("mint: decode usage: %w", err)
	}
	return &result.CustomerUsage, nil
}

func (c *Client) setHeaders(r *http.Request) {
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+c.apiKey)
}

// newTransactionID generates a random hex string for deduplicating events.
func newTransactionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
