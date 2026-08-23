package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func FixtureRoutesMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"fixture_routes"}, time.Now().UTC())
}
func FixtureRoutesJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
