package middleware_test

import (
	"github.com/shinnigami911/SocialNetwork/internal/configs"
	"github.com/shinnigami911/SocialNetwork/internal/testutils"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMiddleware_RateLimiterMiddleware(t *testing.T) {
	cfg := &configs.Config{
		RateLimiterConfig: configs.RateLimiterConfig{
			RequestsPerTimeFrame: 20,
			TimeFrame:            time.Second * 5,
			Enabled:              true,
		},
		Addr: ":8080",
	}

	srv := testutils.NewTestServerApp(t, cfg)
	testServer := httptest.NewServer(srv.Mount())
	defer testServer.Close()

	client := &http.Client{}
	mockIp := "192.168.1.1"
	marginError := 10

	for i := 0; i < cfg.RateLimiterConfig.RequestsPerTimeFrame+marginError; i++ {
		req, err := http.NewRequest("GET", testServer.URL+"/v1/health", nil)
		if err != nil {
			t.Fatalf("could not create request: %v", err)
		}

		req.Header.Set("X-Forwarded-For", mockIp)

		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("could not send request: %v", err)
		}
		defer resp.Body.Close()

		if i < cfg.RateLimiterConfig.RequestsPerTimeFrame {
			if resp.StatusCode != http.StatusOK {
				t.Errorf("expected Status OK: got %v", resp.StatusCode)
			}
		} else {
			if resp.StatusCode != http.StatusTooManyRequests {
				t.Errorf("expected Status TooManyRequests: got %v", resp.StatusCode)
			}
		}
	}

}
