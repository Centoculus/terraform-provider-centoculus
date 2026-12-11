package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// fakeAPI is an in-memory stand-in for the Centoculus API, as far as the
// provider uses it. It answers like the real API: {"data": …}, 404 for
// unknown ids, 401 without the token.
type fakeAPI struct {
	mu          sync.Mutex
	nextID      int
	monitors    map[string]map[string]any
	statusPages map[string]map[string]any
	notices     map[string][]map[string]any
	channels    map[string]map[string]any
	calls       []string
}

func newFakeAPI(t *testing.T) (*fakeAPI, *httptest.Server) {
	t.Helper()
	api := &fakeAPI{nextID: 100, monitors: map[string]map[string]any{}, statusPages: map[string]map[string]any{}, notices: map[string][]map[string]any{}, channels: map[string]map[string]any{}}
	server := httptest.NewServer(http.HandlerFunc(api.serve))
	t.Cleanup(server.Close)

	return api, server
}

func (f *fakeAPI) id() string {
	f.nextID++

	return strconv.Itoa(f.nextID)
}

func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if status == http.StatusNoContent {
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func notFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"message":"Not found."}`))
}

func (f *fakeAPI) serve(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer test-token" {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Unauthenticated."}`))
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)

	var body map[string]any
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1"), "/"), "/")

	switch {
	case parts[0] == "locations":
		reply(w, 200, []map[string]any{{"code": "eu", "name": "Europe", "country": "DE", "flag": "", "capabilities": []string{}}, {"code": "ca", "name": "Canada", "country": "CA"}})
	case parts[0] == "check-types":
		reply(w, 200, map[string]any{"types": []map[string]any{{"type": "http", "name": "Website", "available": true, "beta": false}, {"type": "blacklist", "name": "Blacklist", "available": false, "beta": true}}})
	case parts[0] == "monitors":
		f.serveMonitors(w, r, parts, body)
	case parts[0] == "status-pages":
		f.serveStatusPages(w, r, parts, body)
	case parts[0] == "notification-channels":
		f.serveChannels(w, r, parts, body)
	default:
		notFound(w)
	}
}

func (f *fakeAPI) serveMonitors(w http.ResponseWriter, r *http.Request, parts []string, body map[string]any) {
	if len(parts) == 1 && r.Method == http.MethodPost {
		id := "mon-" + f.id()
		monitor := map[string]any{"id": id, "customer_id": 7, "name": body["name"], "type": body["type"], "target": body["target"], "interval_seconds": 60.0, "location_codes": []any{"eu"}, "status": "pending", "is_paused": false}
		if value, ok := body["interval_seconds"]; ok {
			monitor["interval_seconds"] = value
		}
		if value, ok := body["locations"]; ok {
			monitor["location_codes"] = value
		}
		if monitor["type"] == "heartbeat" {
			monitor["target"] = "https://app.centoculus.com/hb/" + id
		}
		f.monitors[id] = monitor
		reply(w, 201, monitor)
		return
	}
	monitor, ok := f.monitors[parts[1]]
	if !ok {
		notFound(w)
		return
	}
	switch {
	case len(parts) == 3 && parts[2] == "pause":
		monitor["is_paused"], monitor["status"] = true, "paused"
		reply(w, 200, monitor)
	case len(parts) == 3 && parts[2] == "resume":
		monitor["is_paused"], monitor["status"] = false, "pending"
		reply(w, 200, monitor)
	case r.Method == http.MethodGet:
		reply(w, 200, monitor)
	case r.Method == http.MethodPut:
		for _, key := range []string{"name", "target", "interval_seconds"} {
			if value, ok := body[key]; ok {
				monitor[key] = value
			}
		}
		if value, ok := body["locations"]; ok {
			monitor["location_codes"] = value
		}
		reply(w, 200, monitor)
	case r.Method == http.MethodDelete:
		delete(f.monitors, parts[1])
		reply(w, 204, nil)
	}
}

func (f *fakeAPI) serveStatusPages(w http.ResponseWriter, r *http.Request, parts []string, body map[string]any) {
	if len(parts) == 1 && r.Method == http.MethodPost {
		id := f.id()
		page := map[string]any{"id": json.Number(id), "customer_id": 7}
		f.statusPages[id] = page
		f.updatePage(page, body)
		reply(w, 201, page)
		return
	}
	page, ok := f.statusPages[parts[1]]
	if !ok {
		notFound(w)
		return
	}
	if len(parts) >= 3 && parts[2] == "notices" {
		f.serveNotices(w, r, parts, body)
		return
	}
	switch r.Method {
	case http.MethodGet:
		page["notices"] = f.notices[parts[1]]
		if page["notices"] == nil {
			page["notices"] = []any{}
		}
		reply(w, 200, page)
	case http.MethodPut:
		f.updatePage(page, body)
		reply(w, 200, page)
	case http.MethodDelete:
		delete(f.statusPages, parts[1])
		reply(w, 204, nil)
	}
}

func (f *fakeAPI) updatePage(page, body map[string]any) {
	for _, key := range []string{"slug", "title", "description", "custom_domain", "is_public", "indexing"} {
		if value, ok := body[key]; ok {
			page[key] = value
		}
	}
	monitors := []map[string]any{}
	if items, ok := body["monitors"].([]any); ok {
		for _, item := range items {
			entry := item.(map[string]any)
			monitors = append(monitors, map[string]any{"id": entry["id"], "name": "Monitor", "display_name": entry["display_name"], "group": entry["group"]})
		}
	}
	page["monitors"] = monitors
	page["urls"] = map[string]any{"path": fmt.Sprintf("https://app.centoculus.com/s/%v", page["slug"]), "subdomain": nil, "custom": nil}
}

func (f *fakeAPI) serveNotices(w http.ResponseWriter, r *http.Request, parts []string, body map[string]any) {
	pageID := parts[1]
	// The API writes times with microseconds; the provider must not see that as a change.
	stamp := func(value any) any {
		if text, ok := value.(string); ok && strings.HasSuffix(text, "Z") {
			return strings.TrimSuffix(text, "Z") + ".000000Z"
		}
		return value
	}
	if len(parts) == 3 && r.Method == http.MethodPost {
		id, _ := strconv.Atoi(f.id())
		notice := map[string]any{"id": id, "status_page_id": pageID, "kind": body["kind"], "title": body["title"], "body": body["body"], "starts_at": stamp(body["starts_at"]), "ends_at": stamp(body["ends_at"])}
		f.notices[pageID] = append(f.notices[pageID], notice)
		reply(w, 201, notice)
		return
	}
	for index, notice := range f.notices[pageID] {
		if fmt.Sprint(notice["id"]) != parts[3] {
			continue
		}
		if r.Method == http.MethodDelete {
			f.notices[pageID] = append(f.notices[pageID][:index], f.notices[pageID][index+1:]...)
			reply(w, 204, nil)
			return
		}
		for _, key := range []string{"kind", "title", "body"} {
			notice[key] = body[key]
		}
		notice["starts_at"], notice["ends_at"] = stamp(body["starts_at"]), stamp(body["ends_at"])
		reply(w, 200, notice)
		return
	}
	notFound(w)
}

func (f *fakeAPI) serveChannels(w http.ResponseWriter, r *http.Request, parts []string, body map[string]any) {
	apply := func(channel map[string]any) {
		for _, key := range []string{"name", "is_active", "monitor_ids", "server_ids"} {
			if value, ok := body[key]; ok {
				channel[key] = value
			}
		}
		channel["events"], channel["all_events"] = body["events"], body["events"] == nil
		if body["events"] == nil {
			channel["events"] = []string{"down", "recovered"}
		}
		// Secrets come back masked, as the real API does.
		channel["config"] = map[string]any{"url": "https://hooks.slack.com/…"}
	}
	if len(parts) == 1 && r.Method == http.MethodPost {
		id, _ := strconv.Atoi(f.id())
		channel := map[string]any{"id": id, "customer_id": 7, "type": body["type"]}
		apply(channel)
		f.channels[strconv.Itoa(id)] = channel
		reply(w, 201, channel)
		return
	}
	channel, ok := f.channels[parts[1]]
	if !ok {
		notFound(w)
		return
	}
	switch r.Method {
	case http.MethodGet:
		reply(w, 200, channel)
	case http.MethodPut:
		apply(channel)
		reply(w, 200, channel)
	case http.MethodDelete:
		delete(f.channels, parts[1])
		reply(w, 204, nil)
	}
}
