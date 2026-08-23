package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func AuditRoutesMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"audit_routes"}, time.Now().UTC())
}
func AuditRoutesJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
