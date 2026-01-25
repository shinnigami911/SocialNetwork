package middleware

import (
	"SOCIAL/internal/api/response"
	"SOCIAL/internal/logger"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
)

func AuthTokenMiddleware(logHelper *logger.LogHelper) func(handler http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			//read the auth header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.UnAuthorizedErrorResponse(w, r, fmt.Errorf("authorization header is missing"), logHelper)
				return
			}

			//parse it -> get token
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				response.UnAuthorizedErrorResponse(w, r, fmt.Errorf("authorization header is malformed"), logHelper)
				return
			}

			token := parts[1]

			jwtToken, err := jwt.
				next.ServeHTTP(w, r)
		})
	}
}
func BasicAuthMiddleware(username string, password string, logHelper *logger.LogHelper) func(handler http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			//read the auth header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.UnAuthorizedBasicErrorResponse(w, r, fmt.Errorf("authorization header is missing"), logHelper)
				return
			}
			//parse it -> get base64
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Basic" {
				response.UnAuthorizedBasicErrorResponse(w, r, fmt.Errorf("authorization header is malformed"), logHelper)
				return
			}
			//decode it
			decoded, err := base64.StdEncoding.DecodeString(parts[1])
			if err != nil {
				response.UnAuthorizedBasicErrorResponse(w, r, err, logHelper)
				return
			}
			//check the credential in db or cache
			creds := strings.SplitN(string(decoded), ":", 2)
			if len(creds) != 2 || creds[0] != username || creds[1] != password {
				response.UnAuthorizedBasicErrorResponse(w, r, fmt.Errorf("invalid credentials"), logHelper)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
