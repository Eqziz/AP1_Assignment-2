package model

// Item represents a key-value pair accepted and returned by the API.
type Item struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// StatsResponse represents the JSON payload returned by GET /stats.
type StatsResponse struct {
	Requests      int64 `json:"requests"`
	Keys          int   `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}

// DeleteResponse represents the JSON payload returned by DELETE /data/{key}.
type DeleteResponse struct {
	Deleted string `json:"deleted"`
}

// ErrorResponse represents a JSON error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}
