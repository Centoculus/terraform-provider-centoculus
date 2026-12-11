// Package client is a small client of the Centoculus API, as far as the
// provider needs it: JSON requests with token, retries on 429/5xx and
// typed errors.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the API of the Centoculus cloud.
const DefaultBaseURL = "https://app.centoculus.com/api/v1"

// Client talks to the Centoculus API.
type Client struct {
	BaseURL    string
	Token      string
	UserAgent  string
	HTTP       *http.Client
	MaxRetries int
	// Sleep waits between retries; tests replace it.
	Sleep func(time.Duration)
}

// New returns a client for the base URL (empty: the Centoculus cloud).
func New(baseURL, token, userAgent string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		Token:      token,
		UserAgent:  userAgent,
		HTTP:       &http.Client{Timeout: 30 * time.Second},
		MaxRetries: 3,
		Sleep:      time.Sleep,
	}
}

// APIError is an error answer of the API.
type APIError struct {
	Status  int
	Message string
	Errors  map[string][]string
}

func (e *APIError) Error() string {
	parts := []string{fmt.Sprintf("Centoculus API answered %d: %s", e.Status, e.Message)}
	for field, messages := range e.Errors {
		parts = append(parts, fmt.Sprintf("%s: %s", field, strings.Join(messages, " ")))
	}

	return strings.Join(parts, "\n")
}

// IsNotFound says whether err is a 404 answer (deleted outside Terraform).
func IsNotFound(err error) bool {
	var apiErr *APIError

	return errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound
}

// Do sends a request and decodes the answer's JSON into out (may be nil).
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	target := c.BaseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}

	for attempt := 0; ; attempt++ {
		var reader io.Reader
		if payload != nil {
			reader = bytes.NewReader(payload)
		}

		request, err := http.NewRequestWithContext(ctx, method, target, reader)
		if err != nil {
			return err
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("Authorization", "Bearer "+c.Token)
		request.Header.Set("User-Agent", c.UserAgent)
		if payload != nil {
			request.Header.Set("Content-Type", "application/json")
		}

		response, err := c.HTTP.Do(request)
		if err != nil {
			if attempt < c.MaxRetries && ctx.Err() == nil {
				c.Sleep(backoff(attempt, ""))
				continue
			}

			return fmt.Errorf("Centoculus API not reachable: %w", err)
		}

		data, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			return err
		}

		if response.StatusCode >= 200 && response.StatusCode < 300 {
			if out == nil || len(data) == 0 || response.StatusCode == http.StatusNoContent {
				return nil
			}

			return json.Unmarshal(data, out)
		}

		if retryable(response.StatusCode) && attempt < c.MaxRetries {
			c.Sleep(backoff(attempt, response.Header.Get("Retry-After")))
			continue
		}

		apiErr := &APIError{Status: response.StatusCode, Message: http.StatusText(response.StatusCode)}
		var decoded struct {
			Message string              `json:"message"`
			Errors  map[string][]string `json:"errors"`
		}
		if json.Unmarshal(data, &decoded) == nil {
			if decoded.Message != "" {
				apiErr.Message = decoded.Message
			}
			apiErr.Errors = decoded.Errors
		}

		return apiErr
	}
}

// Data sends a request and decodes the "data" member of the answer into out.
func (c *Client) Data(ctx context.Context, method, path string, body, out any) error {
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := c.Do(ctx, method, path, nil, body, &envelope); err != nil {
		return err
	}
	if out == nil || len(envelope.Data) == 0 {
		return nil
	}

	return json.Unmarshal(envelope.Data, out)
}

func retryable(status int) bool {
	switch status {
	case 408, 425, 429, 500, 502, 503, 504:
		return true
	}

	return false
}

func backoff(attempt int, retryAfter string) time.Duration {
	if seconds, err := strconv.ParseFloat(retryAfter, 64); err == nil && seconds >= 0 {
		return time.Duration(math.Min(seconds, 60) * float64(time.Second))
	}

	return time.Duration(math.Min(500*math.Pow(2, float64(attempt)), 8000)) * time.Millisecond
}
