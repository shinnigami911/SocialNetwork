package middleware

import (
	"SOCIAL/internal/auth"
	"SOCIAL/internal/configs"
	"SOCIAL/internal/logger"
	"SOCIAL/internal/service"
)

type AuthMiddleware struct {
	Authenticator auth.Authenticator
	LogHelper     *logger.LogHelper // Shared dependency
	Config        *configs.Config
	Service       *service.Service
}

func NewAuthMiddleware(authenticator auth.Authenticator, logHelper *logger.LogHelper, cfg *configs.Config, svc *service.Service) *AuthMiddleware {
	return &AuthMiddleware{
		Authenticator: authenticator,
		LogHelper:     logHelper,
		Config:        cfg,
		Service:       svc,
	}
}
