package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Errors  any    `json:"errors"`
}

func WriteJSON(w http.ResponseWriter, status int, message string, data, errors any) error {
	var body bytes.Buffer
	if err := json.NewEncoder(&body).Encode(Envelope{
		Success: status >= http.StatusOK && status < http.StatusMultipleChoices,
		Message: message,
		Data:    data,
		Errors:  errors,
	}); err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, err := w.Write(body.Bytes())
	return err
}
