package handler

import (
	"SOCIAL/internal/Utils"
	"SOCIAL/internal/store"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
)

// created so that user cannot override db or send unwanted payload like sending created at,postId etc.
type createCommentPayload struct {
	Content string `json:"content" validate:"required,max=1000"`
}

// still need to validate something lke content length
func (h *Handler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	var payload createCommentPayload
	err := Utils.ReadJSON(w, r, &payload)
	idParam := chi.URLParam(r, "postID")
	postID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	if err := Utils.Validate.Struct(payload); err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	ctx := r.Context()
	comment := &store.Comment{
		Content: payload.Content,
		UserID:  1, //change after auth
		PostID:  postID,
	}
	//add
	err = h.Store.Comments.Create(ctx, comment)
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}

	err = Utils.JsonResponse(w, http.StatusCreated, comment)
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}
}
