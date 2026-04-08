package middleware

import (
	"context"
	"fmt"
	"net/http"
)

func (m Middleware) UserMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		authHeader := request.Header.Get("Authorization")

		ctxValue := context.WithValue(request.Context(), "user_id", authHeader)
		fmt.Println(ctxValue.Value("user_id"))
		next.ServeHTTP(writer, request.WithContext(ctxValue))
	})
}
