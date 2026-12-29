// Package pi is the server-side client for the Pi Platform API.
package pi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

var ErrInvalidToken = errors.New("invalid Pi access token")

type Client struct {
	APIKey  string
	BaseURL string // includes /v2
	HTTP    *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	if baseURL == "" {
		baseURL = "https://api.minepi.com/v2"
	}
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 15 * time.Second},
	}
}

type User struct {
	UID      string `json:"uid"`
	Username string `json:"username"`
}

type Payment struct {
	Identifier string          `json:"identifier"`
	UserUID    string          `json:"user_uid"`
	Amount     decimal.Decimal `json:"amount"`
	Direction  string          `json:"direction"`
	Metadata   struct {
		EscrowID int64 `json:"escrow_id"`
	} `json:"metadata"`
	Status struct {
		DeveloperApproved   bool `json:"developer_approved"`
		TransactionVerified bool `json:"transaction_verified"`
		DeveloperCompleted  bool `json:"developer_completed"`
		Cancelled           bool `json:"cancelled"`
		UserCancelled       bool `json:"user_cancelled"`
	} `json:"status"`
	Transaction *struct {
		TxID     string `json:"txid"`
		Verified bool   `json:"verified"`
	} `json:"transaction"`
}

func (p Payment) Cancelled() bool { return p.Status.Cancelled || p.Status.UserCancelled }

func (c *Client) do(ctx context.Context, method, path, auth string, body, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("pi API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized && strings.HasPrefix(auth, "Bearer ") {
		return ErrInvalidToken
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("pi API returned %d: %s", resp.StatusCode, msg)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Me verifies a user's access token and returns who it belongs to.
func (c *Client) Me(ctx context.Context, accessToken string) (User, error) {
	var u User
	err := c.do(ctx, http.MethodGet, "/me", "Bearer "+accessToken, nil, &u)
	if err == nil && u.UID == "" {
		err = ErrInvalidToken
	}
	return u, err
}

func (c *Client) payment(ctx context.Context, method, id, action string, body any) (Payment, error) {
	var p Payment
	if id == "" {
		return p, errors.New("payment ID required")
	}
	err := c.do(ctx, method, "/payments/"+url.PathEscape(id)+action, "Key "+c.APIKey, body, &p)
	return p, err
}

func (c *Client) GetPayment(ctx context.Context, id string) (Payment, error) {
	return c.payment(ctx, http.MethodGet, id, "", nil)
}

func (c *Client) ApprovePayment(ctx context.Context, id string) (Payment, error) {
	return c.payment(ctx, http.MethodPost, id, "/approve", nil)
}

func (c *Client) CompletePayment(ctx context.Context, id, txid string) (Payment, error) {
	return c.payment(ctx, http.MethodPost, id, "/complete", map[string]string{"txid": txid})
}
