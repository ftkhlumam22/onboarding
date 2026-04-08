package helper

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type APIResponse struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data,omitempty"`
	Error  string      `json:"error,omitempty"`
	Code   int         `json:"code"`
}

func WriteJSON(w http.ResponseWriter, code int, data interface{}) {
	response := APIResponse{
		Code:   code,
		Status: http.StatusText(code),
		Data:   data,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(response)
}

func WriteError(w http.ResponseWriter, code int, message string) {
	response := APIResponse{
		Code:   code,
		Status: http.StatusText(code),
		Error:  message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(response)
}

func DecodeJSON(r *http.Request, dst interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}
