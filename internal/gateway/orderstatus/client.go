package orderstatus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var ErrOrderNotFound = errors.New("order not found")

// Client fetches order status from service-order HTTP API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, timeout time.Duration) (*Client, error) {
	trimmed := strings.TrimRight(baseURL, "/")
	if trimmed == "" {
		return nil, errors.New("order gateway base URL is empty")
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Client{
		baseURL: trimmed,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

type orderResponse struct {
	Status string `json:"status"`
}

func (c *Client) GetStatus(ctx context.Context, orderID string) (string, error) {
	if orderID == "" {
		return "", errors.New("order_id is empty")
	}

	url := fmt.Sprintf("%s/public/api/v1/order/%s", c.baseURL, orderID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var payload orderResponse
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			return "", err
		}
		if payload.Status == "" {
			return "", errors.New("order status is empty")
		}
		return payload.Status, nil
	case http.StatusNotFound:
		return "", ErrOrderNotFound
	default:
		return "", fmt.Errorf("unexpected status: %s", resp.Status)
	}
}
