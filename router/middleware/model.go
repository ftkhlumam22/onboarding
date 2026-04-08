package middleware

import "net/http"

type MiddlewareInterface interface {
	UserMiddleware(next http.Handler) http.Handler
}

type Middleware struct {
}
