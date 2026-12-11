package client

// Monitor as the API returns it (the fields the provider manages).
type Monitor struct {
	ID              string         `json:"id"`
	CustomerID      *int64         `json:"customer_id"`
	Name            string         `json:"name"`
	Type            string         `json:"type"`
	Target          *string        `json:"target"`
	IntervalSeconds *int64         `json:"interval_seconds"`
	LocationCodes   []string       `json:"location_codes"`
	Status          string         `json:"status"`
	IsPaused        bool           `json:"is_paused"`
	Options         map[string]any `json:"options"`
}

// StatusPageMonitor is a monitor shown on a status page.
type StatusPageMonitor struct {
	ID          string  `json:"id"`
	DisplayName *string `json:"display_name"`
	Group       *string `json:"group"`
}

// Notice is a notice on a status page (maintenance, info, incident).
type Notice struct {
	ID       int64   `json:"id"`
	Kind     string  `json:"kind"`
	Title    string  `json:"title"`
	Body     *string `json:"body"`
	StartsAt string  `json:"starts_at"`
	EndsAt   *string `json:"ends_at"`
}

// StatusPage as the API returns it.
type StatusPage struct {
	ID           int64               `json:"id"`
	CustomerID   *int64              `json:"customer_id"`
	Slug         string              `json:"slug"`
	Title        string              `json:"title"`
	Description  *string             `json:"description"`
	CustomDomain *string             `json:"custom_domain"`
	IsPublic     bool                `json:"is_public"`
	Indexing     bool                `json:"indexing"`
	Monitors     []StatusPageMonitor `json:"monitors"`
	Notices      []Notice            `json:"notices"`
	URLs         map[string]*string  `json:"urls"`
}

// NotificationChannel as the API returns it.
type NotificationChannel struct {
	ID         int64    `json:"id"`
	CustomerID *int64   `json:"customer_id"`
	Type       string   `json:"type"`
	Name       string   `json:"name"`
	Events     []string `json:"events"`
	AllEvents  bool     `json:"all_events"`
	IsActive   bool     `json:"is_active"`
	MonitorIDs []string `json:"monitor_ids"`
	ServerIDs  []string `json:"server_ids"`
}

// Location is a check location.
type Location struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Country string `json:"country"`
}

// CheckType is a monitor type.
type CheckType struct {
	Type      string  `json:"type"`
	Name      string  `json:"name"`
	Hint      *string `json:"hint"`
	Available bool    `json:"available"`
	Beta      bool    `json:"beta"`
}
