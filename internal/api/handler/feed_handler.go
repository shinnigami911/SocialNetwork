package handler

import (
	"SOCIAL/internal/Utils"
	"SOCIAL/internal/pagination"
	"net/http"
)

func (h *Handler) GetUserFeedHandler(w http.ResponseWriter, r *http.Request) {
	fq := pagination.PaginatedFeedQuery{
		Limit:  20,
		Offset: 0,
		Sort:   "desc",
	}

	fq, err := fq.Parse(r)
	if err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}

	if err := Utils.Validate.Struct(fq); err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	ctx := r.Context()
	//TO DO Revert back to authUser ID from ctx
	feed, err := h.Store.Posts.GetUserFeed(ctx, int64(21), fq)
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}

	if err := Utils.JsonResponse(w, http.StatusOK, feed); err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}
}
