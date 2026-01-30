package middleware

import (
	"SOCIAL/internal/auth"
	"SOCIAL/internal/configs"
	"SOCIAL/internal/logger"
	"SOCIAL/internal/ratelimiter"
	"SOCIAL/internal/service"
)

type Middleware struct {
	Authenticator auth.Authenticator
	LogHelper     *logger.LogHelper // Shared dependency
	Config        *configs.Config
	Service       *service.Service
	RateLimiter   ratelimiter.Limiter
}

func NewMiddleware(authenticator auth.Authenticator, logHelper *logger.LogHelper, cfg *configs.Config, svc *service.Service, rl ratelimiter.Limiter) *Middleware {
	return &Middleware{
		Authenticator: authenticator,
		LogHelper:     logHelper,
		Config:        cfg,
		Service:       svc,
		RateLimiter:   rl,
	}
}
