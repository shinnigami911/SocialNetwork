package handler

import (
	"SOCIAL/internal/Utils"
	"net/http"
)

func (h *Handler) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"status":  "OK",
		"env":     "dev",
		"version": "1",
	}
	err := Utils.JsonResponse(w, http.StatusOK, data)
	if err != nil {
		Utils.InternalServerError(w, r, err)
	}

}
