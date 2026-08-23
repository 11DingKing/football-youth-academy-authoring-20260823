package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func ErrorsMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"errors"}, time.Now().UTC())
}
func ErrorsJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
