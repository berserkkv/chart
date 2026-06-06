package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const (
	baseURL       = "https://fapi.binance.com"
	klinesPath    = "/fapi/v1/klines"
	maxKlineLimit = 1500
)

// Client fetches Binance Futures market data with adaptive rate-limit handling.
type Client struct {
	httpClient *http.Client
	mu         sync.Mutex
	backoff    time.Duration
}

// NewClient creates a Binance Futures API client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		backoff:    0,
	}
}

// KlineRequest describes a paginated klines query.
type KlineRequest struct {
	Symbol    string
	Interval  string
	StartTime int64
	EndTime   int64
	Limit     int
}

// RawKline is the Binance kline array response element.
type RawKline []interface{}

// FetchKlines retrieves one page of klines from Binance Futures.
func (c *Client) FetchKlines(ctx context.Context, req KlineRequest) ([]RawKline, error) {
	if req.Limit <= 0 || req.Limit > maxKlineLimit {
		req.Limit = maxKlineLimit
	}

	params := url.Values{}
	params.Set("symbol", req.Symbol)
	params.Set("interval", req.Interval)
	params.Set("limit", strconv.Itoa(req.Limit))
	if req.StartTime > 0 {
		params.Set("startTime", strconv.FormatInt(req.StartTime, 10))
	}
	if req.EndTime > 0 {
		params.Set("endTime", strconv.FormatInt(req.EndTime, 10))
	}

	endpoint := baseURL + klinesPath + "?" + params.Encode()

	for attempt := 0; attempt < 8; attempt++ {
		c.waitBackoff(ctx)

		httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}

		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			return nil, err
		}

		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == 418 {
			retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
			c.increaseBackoff(retryAfter)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("binance klines %s: %s", resp.Status, string(body))
		}

		c.resetBackoff()

		var raw []RawKline
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, fmt.Errorf("decode klines: %w", err)
		}
		return raw, nil
	}

	return nil, fmt.Errorf("binance rate limit exceeded after retries")
}

func (c *Client) waitBackoff(ctx context.Context) {
	c.mu.Lock()
	d := c.backoff
	c.mu.Unlock()
	if d <= 0 {
		return
	}
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func (c *Client) increaseBackoff(retryAfter time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if retryAfter > 0 {
		c.backoff = retryAfter
		return
	}
	if c.backoff <= 0 {
		c.backoff = 500 * time.Millisecond
		return
	}
	c.backoff = min(c.backoff*2, 30*time.Second)
}

func (c *Client) resetBackoff() {
	c.mu.Lock()
	c.backoff = 0
	c.mu.Unlock()
}

func parseRetryAfter(v string) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		d := time.Until(t)
		if d > 0 {
			return d
		}
	}
	return 0
}
