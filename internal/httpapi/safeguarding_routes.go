package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func SafeguardingRoutesMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"safeguarding_routes"}, time.Now().UTC())
}
func SafeguardingRoutesJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
