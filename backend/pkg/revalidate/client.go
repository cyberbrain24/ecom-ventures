// Package revalidate triggers on-demand Next.js storefront cache invalidation
// when store products, categories, prices, stock, or themes change.
package revalidate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Client sends signed revalidation requests to the Next.js storefront endpoint.
type Client struct {
	baseURL    string
	secret     string
	httpClient *http.Client
}

// NewFromEnv builds a Client from STOREFRONT_INTERNAL_URL and REVALIDATE_SECRET.
// Returns nil when either variable is unset so callers can safely treat it as a no-op.
func NewFromEnv() *Client {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("STOREFRONT_INTERNAL_URL")), "/")
	secret := strings.TrimSpace(os.Getenv("REVALIDATE_SECRET"))
	if base == "" || secret == "" {
		return nil
	}
	return &Client{
		baseURL:    base,
		secret:     secret,
		httpClient: &http.Client{Timeout: 4 * time.Second},
	}
}

// Revalidate requests invalidation of the provided cache tags and/or paths.
func (c *Client) Revalidate(ctx context.Context, tags, paths []string) error {
	if c == nil || (len(tags) == 0 && len(paths) == 0) {
		return nil
	}

	payload := map[string][]string{
		"tags":  tags,
		"paths": paths,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("revalidate: encoding payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/revalidate", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("revalidate: building request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.secret)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("revalidate: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("revalidate: storefront returned HTTP %d", resp.StatusCode)
	}
	return nil
}
