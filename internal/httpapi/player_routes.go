package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func PlayerRoutesMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"player_routes"}, time.Now().UTC())
}
func PlayerRoutesJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
