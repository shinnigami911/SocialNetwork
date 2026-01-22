package handler

import (
	"SOCIAL/internal/configs"
	"SOCIAL/internal/logger"
	"SOCIAL/internal/service"
)

type Handler struct {
	LogHelper *logger.LogHelper
	Service   service.Service
	Config    configs.Config
}
