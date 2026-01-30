package handler

import (
	"github.com/shinnigami911/SocialNetwork/internal/auth"
	"github.com/shinnigami911/SocialNetwork/internal/configs"
	"github.com/shinnigami911/SocialNetwork/internal/logger"
	"github.com/shinnigami911/SocialNetwork/internal/mailer"
	"github.com/shinnigami911/SocialNetwork/internal/service"
)

type Handler struct {
	LogHelper     *logger.LogHelper
	Service       *service.Service
	Config        *configs.Config
	Mailer        mailer.Client
	Authenticator auth.Authenticator
}
