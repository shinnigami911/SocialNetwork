package handler

import (
	"SOCIAL/internal/logger"
	"SOCIAL/internal/store"
)

type Handler struct {
	Store     store.Storage
	LogHelper *logger.LogHelper
}
