package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func RequestContextMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"request_context"}, time.Now().UTC())
}
func RequestContextJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
