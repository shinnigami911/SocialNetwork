package handler

import (
	"github.com/shinnigami911/SocialNetwork/internal/api/response"
	"net/http"
)

// healthcheckHandler godoc
//
//	@Summary		Healthcheck
//	@Description	Healthcheck endpoint
//	@Tags			ops
//	@Produce		json
//	@Success		200	{object}	string	"ok"
//	@Router			/health [get]
func (h *Handler) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"status":  "OK",
		"env":     "dev",
		"version": "1",
	}
	err := response.JsonResponse(w, http.StatusOK, data)
	if err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
	}

}
