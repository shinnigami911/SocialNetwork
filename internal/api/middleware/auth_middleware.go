package middleware

import (
	"github.com/shinnigami911/SocialNetwork/internal/api/response"
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"context"
	"encoding/base64"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"strconv"
	"strings"
)

func (m *Middleware) AuthTokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//read the auth header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.UnAuthorizedErrorResponse(w, r, fmt.Errorf("authorization header is missing"), m.LogHelper)
			return
		}

		//parse it -> get token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.UnAuthorizedErrorResponse(w, r, fmt.Errorf("authorization header is malformed"), m.LogHelper)
			return
		}

		token := parts[1]
		jwtToken, err := m.Authenticator.ValidateToken(token)
		if err != nil {
			response.UnAuthorizedErrorResponse(w, r, err, m.LogHelper)
			return
		}

		claims := jwtToken.Claims.(jwt.MapClaims)

		//JWT claims are decoded into map[string]interface{}, numbers become float64 by default
		userID, err := strconv.ParseInt(fmt.Sprintf("%.f", claims["sub"]), 10, 64)
		if err != nil {
			response.UnAuthorizedErrorResponse(w, r, err, m.LogHelper)
			return
		}
		ctx := r.Context()
		isRedisEnabled := m.Config.Rediscfg.Enabled
		user, err := m.Service.UserService.GetUserByID(ctx, userID, isRedisEnabled)
		if err != nil {
			response.UnAuthorizedErrorResponse(w, r, err, m.LogHelper)
			return
		}
		ctx = context.WithValue(ctx, domain.UserCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// middleware factory ideally should be used when external params need to be passed, used here just as an example
func (m *Middleware) BasicAuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			//read the auth header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.UnAuthorizedBasicErrorResponse(w, r, fmt.Errorf("authorization header is missing"), m.LogHelper)
				return
			}
			//parse it -> get base64
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Basic" {
				response.UnAuthorizedBasicErrorResponse(w, r, fmt.Errorf("authorization header is malformed"), m.LogHelper)
				return
			}
			//decode it
			decoded, err := base64.StdEncoding.DecodeString(parts[1])
			if err != nil {
				response.UnAuthorizedBasicErrorResponse(w, r, err, m.LogHelper)
				return
			}
			//check the credential in db or cache
			username := m.Config.Auth.BasicAuthConfig.Username
			password := m.Config.Auth.BasicAuthConfig.Password
			creds := strings.SplitN(string(decoded), ":", 2)
			if len(creds) != 2 || creds[0] != username || creds[1] != password {
				response.UnAuthorizedBasicErrorResponse(w, r, fmt.Errorf("invalid credentials"), m.LogHelper)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
