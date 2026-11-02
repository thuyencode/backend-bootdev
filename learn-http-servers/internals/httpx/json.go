package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

type errorResponseBody struct {
	Error string `json:"error"`
}

func WriteInternalServerErrorResponse(w http.ResponseWriter, message string, err error) {
	slog.Error(strings.ToLower(message), "err", err)
	WriteJSONResponse(w, errorResponseBody{message}, http.StatusInternalServerError)
}

func WriteErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	WriteJSONResponse(w, errorResponseBody{message}, statusCode)
}

func WriteJSONResponse(w http.ResponseWriter, value any, statusCode int) {
	w.Header().Set("Content-Type", "application/json")

	resBody, err := json.Marshal(value)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		slog.Error("marshal value to JSON", "err", err)
		return
	}

	w.WriteHeader(statusCode)
	if _, err := w.Write(resBody); err != nil {
		slog.Error("write response body", "err", err)
	}
}
