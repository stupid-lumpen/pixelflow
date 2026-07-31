package httpdelivery

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")

	body, err := json.Marshal(data)
	if err != nil {
		slog.Error("failed to marshal response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal server error"}`))
		return
	}

	w.WriteHeader(status)

	if _, err = w.Write(body); err != nil {
		slog.Debug("failed to write response to client", "error", err)
	}
}

func respondError(w http.ResponseWriter, status int, err error) {
	var message string

	if status >= http.StatusInternalServerError {
		slog.Error("internal server error", slog.Any("error", err))
		message = "internal server error"
	} else {
		message = err.Error()
	}

	respondJSON(w, status, map[string]string{"error": message})
}
