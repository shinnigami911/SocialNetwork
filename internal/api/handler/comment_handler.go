package handler

import (
	"github.com/shinnigami911/SocialNetwork/internal/api/response"
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// created so that user cannot override db or send unwanted payload like sending created at,postId etc.
type createCommentPayload struct {
	Content string `json:"content" validate:"required,max=1000"`
}

// still need to validate something lke content length
// CreateComment godoc
//
//	@Summary		Creates a comment
//	@Description	Creates a comment
//	@Tags			posts
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		createCommentPayload	true	"Comment payload"
//	@Success		201		{object}	domain.Comment
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/posts [post]
func (h *Handler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	var payload createCommentPayload
	err := response.ReadJSON(w, r, &payload)
	if err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}
	idParam := chi.URLParam(r, "postID")
	postID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}
	if err := response.Validate.Struct(payload); err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}
	ctx := r.Context()
	comment := &domain.Comment{
		Content: payload.Content,
		UserID:  1, //change after auth
		PostID:  postID,
	}
	//add
	err = h.Service.CommentService.CreateComment(ctx, comment)
	if err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}

	err = response.JsonResponse(w, http.StatusCreated, comment)
	if err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}
}
