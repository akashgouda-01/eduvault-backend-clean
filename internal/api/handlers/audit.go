package handlers

import (
	"encoding/json"
	"net/http"
)

// AuditLog represents a simple audit log record.
type AuditLog struct {
	ID        int    `json:"id"`
	Timestamp string `json:"timestamp"`
	Action    string `json:"action"`
	User      string `json:"user"`
}

// GetAuditLogs serves a list of audit logs.
// For demonstration, this returns mock data.
func GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	logs := []AuditLog{
		{ID: 1, Timestamp: "2024-06-11T12:00:00Z", Action: "login", User: "alice"},
		{ID: 2, Timestamp: "2024-06-11T12:10:00Z", Action: "logout", User: "bob"},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

// TODO: implementation coming soon
