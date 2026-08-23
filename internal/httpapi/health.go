package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func HealthMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"health"}, time.Now().UTC())
}
func HealthJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
