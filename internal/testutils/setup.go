package testutils

import (
	"SOCIAL/internal/auth"
	"SOCIAL/internal/configs"
	"SOCIAL/internal/logger"
	"SOCIAL/internal/ratelimiter"
	"SOCIAL/internal/server"
	"SOCIAL/internal/service"
	"SOCIAL/internal/store"
	"SOCIAL/internal/store/cache"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"testing"
)

func NewTestServerApp(t *testing.T, cfg *configs.Config) *server.Server {
	t.Helper()
	//zapLogger := zap.NewNop().Sugar()
	zapLogger := zap.Must(zap.NewProduction()).Sugar()
	mockStore := store.NewMockStore()
	mockCacheStore := cache.NewMockStore()
	logHelper := &logger.LogHelper{
		Logger: zapLogger,
	}
	testAuth := &auth.MockAuthenticator{}
	svc := service.NewService(mockStore, mockCacheStore)
	// Rate limiter
	rateLimiter := ratelimiter.NewFixedWindowLimiter(
		cfg.RateLimiterConfig.RequestsPerTimeFrame,
		cfg.RateLimiterConfig.TimeFrame,
	)

	return &server.Server{
		LogHelper:     logHelper,
		Store:         mockStore,
		Cache:         mockCacheStore,
		Authenticator: testAuth,
		Config:        cfg,
		Service:       svc,
		RateLimiter:   rateLimiter,
	}
}

func ExecuteRequest(req *http.Request, mux http.Handler) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}
