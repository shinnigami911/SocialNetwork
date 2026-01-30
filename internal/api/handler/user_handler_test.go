package handler_test

import (
	"github.com/shinnigami911/SocialNetwork/internal/configs"
	"github.com/shinnigami911/SocialNetwork/internal/testutils"
	"net/http"
	"testing"
)

func TestHandler_GetUserHandler(t *testing.T) {
	redisConfig := &configs.Config{
		Rediscfg: configs.RedisConfig{
			Enabled: true,
		},
	}
	srv := testutils.NewTestServerApp(t, redisConfig)
	mux := srv.Mount()
	testToken, err := srv.Authenticator.GenerateToken(nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("should not allow unauthenticated requests", func(t *testing.T) {
		//check for 401 code
		req, err := http.NewRequest(http.MethodGet, "/v1/users/1", nil)
		if err != nil {
			t.Fatal(err)
		}
		rr := testutils.ExecuteRequest(req, mux)

		checkResponseCode(t, http.StatusUnauthorized, rr.Code)
	})

	t.Run("should allow authenticated requests", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/v1/users/1", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+testToken)
		rr := testutils.ExecuteRequest(req, mux)
		checkResponseCode(t, http.StatusOK, rr.Code)
	})
}

func checkResponseCode(t *testing.T, expected, actual int) {
	if expected != actual {
		t.Errorf("expected the response code to be %d and we got %d", expected, actual)
	}
}
