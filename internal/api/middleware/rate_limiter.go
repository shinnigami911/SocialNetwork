package middleware

import (
	"github.com/shinnigami911/SocialNetwork/internal/api/response"
	"net/http"
)

func (m *Middleware) RateLimiterMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m.Config.RateLimiterConfig.Enabled {
			if allow, retryAfter := m.RateLimiter.Allow(r.RemoteAddr); !allow {
				response.RateLimitExceededResponse(w, r, retryAfter.String(), m.LogHelper)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
