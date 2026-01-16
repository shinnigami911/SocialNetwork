package handler

import (
	"SOCIAL/internal/Utils"
	"net/http"
)

func (h *Handler) GetUserFeedHandler(w http.ResponseWriter, r *http.Request) {
	//var options pagination.PaginatedFeedQuery
	//if err := Utils.Validate.Struct(options); err != nil {
	//	Utils.BadRequestResponse(w, r, err)
	//	return
	//}
	ctx := r.Context()
	//TO DO Revert back to authUser ID from ctx
	feed, err := h.Store.Posts.GetUserFeed(ctx, int64(21))
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}

	if err := Utils.JsonResponse(w, http.StatusOK, feed); err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}
}
