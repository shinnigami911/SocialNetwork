package logger

import "go.uber.org/zap"

type LogHelper struct {
	Logger *zap.SugaredLogger
}

func NewLogger() *LogHelper {
	logger := zap.Must(zap.NewProduction()).Sugar()
	return &LogHelper{
		Logger: logger,
	}
}
