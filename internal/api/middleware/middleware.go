package middleware

import (
	"github.com/shinnigami911/SocialNetwork/internal/auth"
	"github.com/shinnigami911/SocialNetwork/internal/configs"
	"github.com/shinnigami911/SocialNetwork/internal/logger"
	"github.com/shinnigami911/SocialNetwork/internal/ratelimiter"
	"github.com/shinnigami911/SocialNetwork/internal/service"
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
