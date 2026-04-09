package helper

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func ParsePathInt64(r *http.Request, key string) (int64, error) {
	rawValue := chi.URLParam(r, key)
	if rawValue == "" {
		return 0, errors.New("missing path parameter: " + key)
	}

	value, err := strconv.ParseInt(rawValue, 10, 64)
	if err != nil {
		return 0, errors.New(key + " must be a valid integer")
	}

	return value, nil
}

func NormalizeLower(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
