package response

import (
	"SOCIAL/internal/logger"
	"net/http"
)

func InternalServerError(w http.ResponseWriter, r *http.Request, err error, logHelper logger.LogHelper) {
	logHelper.Logger.Errorw("internal error", "method", r.Method, "path", r.URL.Path, "error", err.Error())
	WriteJSONError(w, http.StatusInternalServerError, "the server encountered a problem")
}

func BadRequestResponse(w http.ResponseWriter, r *http.Request, err error, logHelper logger.LogHelper) {
	logHelper.Logger.Warnf("bad request", "method", r.Method, "path", r.URL.Path, "error", err.Error())

	WriteJSONError(w, http.StatusBadRequest, err.Error())
}

func NotFoundResponse(w http.ResponseWriter, r *http.Request, err error, logHelper logger.LogHelper) {
	logHelper.Logger.Warnf("not found error", "method", r.Method, "path", r.URL.Path, "error", err.Error())
	WriteJSONError(w, http.StatusBadRequest, "not found")
}

func ConflictResponse(w http.ResponseWriter, r *http.Request, err error, logHelper logger.LogHelper) {
	logHelper.Logger.Errorf("conflict response", "method", r.Method, "path", r.URL.Path, "error", err.Error())
	WriteJSONError(w, http.StatusConflict, err.Error())
}
