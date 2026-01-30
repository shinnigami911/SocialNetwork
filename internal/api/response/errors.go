package response

import (
	"github.com/shinnigami911/SocialNetwork/internal/logger"
	"net/http"
)

func InternalServerError(w http.ResponseWriter, r *http.Request, err error, logHelper *logger.LogHelper) {
	logHelper.Logger.Errorw("internal error", "method", r.Method, "path", r.URL.Path, "error", err.Error())
	WriteJSONError(w, http.StatusInternalServerError, "the server encountered a problem")
}

func BadRequestResponse(w http.ResponseWriter, r *http.Request, err error, logHelper *logger.LogHelper) {
	logHelper.Logger.Warnf("bad request", "method", r.Method, "path", r.URL.Path, "error", err.Error())

	WriteJSONError(w, http.StatusBadRequest, err.Error())
}

func NotFoundResponse(w http.ResponseWriter, r *http.Request, err error, logHelper *logger.LogHelper) {
	logHelper.Logger.Warnf("not found error", "method", r.Method, "path", r.URL.Path, "error", err.Error())
	WriteJSONError(w, http.StatusNotFound, "not found")
}

func ConflictResponse(w http.ResponseWriter, r *http.Request, err error, logHelper *logger.LogHelper) {
	logHelper.Logger.Errorf("conflict response", "method", r.Method, "path", r.URL.Path, "error", err.Error())
	WriteJSONError(w, http.StatusConflict, err.Error())
}

func UnAuthorizedErrorResponse(w http.ResponseWriter, r *http.Request, err error, logHelper *logger.LogHelper) {
	logHelper.Logger.Errorf("unauthorized error", "method", r.Method, "path", r.URL.Path, "error", err.Error())
	WriteJSONError(w, http.StatusUnauthorized, "unauthorized")
}

func UnAuthorizedBasicErrorResponse(w http.ResponseWriter, r *http.Request, err error, logHelper *logger.LogHelper) {
	logHelper.Logger.Errorf("unauthorized error", "method", r.Method, "path", r.URL.Path, "error", err.Error())
	w.Header().Set("WWW-Authenticate", `Basic realm="restricted", charset="UTF-8"`)
	WriteJSONError(w, http.StatusUnauthorized, "unauthorized")
}

func ForbiddenResponse(w http.ResponseWriter, r *http.Request, logHelper *logger.LogHelper) {
	logHelper.Logger.Warnw("forbidden", "method", r.Method, "path", r.URL.Path, "error")
	WriteJSONError(w, http.StatusForbidden, "forbidden")
}

func RateLimitExceededResponse(w http.ResponseWriter, r *http.Request, retryAfterTime string, logHelper *logger.LogHelper) {
	logHelper.Logger.Warnw("api limit reached", "method", r.Method, "path", r.URL.Path)
	w.Header().Set("Retry-After", retryAfterTime)
	WriteJSONError(w, http.StatusTooManyRequests, "forbidden")
}
