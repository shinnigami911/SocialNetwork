package handler

import (
	"SOCIAL/internal/auth"
	"SOCIAL/internal/configs"
	"SOCIAL/internal/logger"
	"SOCIAL/internal/mailer"
	"SOCIAL/internal/service"
)

type Handler struct {
	LogHelper     *logger.LogHelper
	Service       *service.Service
	Config        *configs.Config
	Mailer        mailer.Client
	Authenticator auth.Authenticator
}
