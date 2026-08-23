package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

func TrainingRoutesMarker(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ n string }{"training_routes"}, time.Now().UTC())
}
func TrainingRoutesJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
