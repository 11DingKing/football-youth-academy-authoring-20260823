package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func AuthMiddlewareMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"auth_middleware"}, time.Now().UTC())
}
func AuthMiddlewareJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
