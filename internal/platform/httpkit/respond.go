package httpkit

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type envelope struct {
	OK    bool      `json:"ok"`
	Data  any       `json:"data,omitempty"`
	Error *apiError `json:"error,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data any) {
	write(w, status, envelope{OK: status < 400, Data: data})
}

func Error(w http.ResponseWriter, err error) {
	if ae, ok := err.(*AppError); ok {
		write(w, ae.Status, envelope{OK: false, Error: &apiError{
			Code: ae.Code, Message: ae.Message, Fields: ae.Fields,
		}})
		return
	}
	slog.Error("unhandled error", "err", err)
	write(w, http.StatusInternalServerError, envelope{OK: false, Error: &apiError{
		Code: "INTERNAL", Message: "internal server error",
	}})
}

func write(w http.ResponseWriter, status int, body envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
