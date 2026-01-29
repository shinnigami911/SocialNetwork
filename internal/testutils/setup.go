package testutils

import (
	"SOCIAL/internal/auth"
	"SOCIAL/internal/configs"
	"SOCIAL/internal/logger"
	"SOCIAL/internal/server"
	"SOCIAL/internal/service"
	"SOCIAL/internal/store"
	"SOCIAL/internal/store/cache"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"testing"
)

func NewTestServerApp(t *testing.T) *server.Server {
	t.Helper()
	//zapLogger := zap.NewNop().Sugar()
	zapLogger := zap.Must(zap.NewProduction()).Sugar()
	mockStore := store.NewMockStore()
	mockCacheStore := cache.NewMockStore()
	logHelper := &logger.LogHelper{
		Logger: zapLogger,
	}
	testAuth := &auth.MockAuthenticator{}
	config, _ := configs.LoadConfig()
	svc := service.NewService(mockStore, mockCacheStore)
	return &server.Server{
		LogHelper:     logHelper,
		Store:         mockStore,
		Cache:         mockCacheStore,
		Authenticator: testAuth,
		Config:        config,
		Service:       svc,
	}
}

func ExecuteRequest(req *http.Request, mux http.Handler) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}
