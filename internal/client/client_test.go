package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRetriesAndErrors(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("token not sent")
		}
		switch calls {
		case 1:
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
		case 2:
			w.WriteHeader(502)
		case 3:
			w.Write([]byte(`{"data":{"id":"m-1","name":"Shop","type":"http","status":"up","is_paused":false}}`))
		default:
			w.WriteHeader(422)
			w.Write([]byte(`{"message":"The name field is required.","errors":{"name":["The name field is required."]}}`))
		}
	}))
	defer server.Close()

	api := New(server.URL+"/api/v1/", "secret", "test")
	api.Sleep = func(time.Duration) {}

	var monitor Monitor
	if err := api.Data(context.Background(), "GET", "/monitors/m-1", nil, &monitor); err != nil {
		t.Fatal(err)
	}
	if monitor.Name != "Shop" || calls != 3 {
		t.Fatalf("got %+v after %d calls", monitor, calls)
	}

	err := api.Data(context.Background(), "POST", "/monitors", map[string]any{}, nil)
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.Status != 422 || apiErr.Errors["name"][0] != "The name field is required." {
		t.Fatalf("unexpected error %v", err)
	}
	if IsNotFound(err) {
		t.Fatal("422 is not a 404")
	}
}

func TestDefaultBaseURL(t *testing.T) {
	if New("", "t", "ua").BaseURL != DefaultBaseURL {
		t.Fatal("empty base URL must mean the Centoculus cloud")
	}
}
