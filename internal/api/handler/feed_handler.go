package handler

import (
	"github.com/shinnigami911/SocialNetwork/internal/api/response"
	"github.com/shinnigami911/SocialNetwork/internal/pagination"
	"net/http"
)

// getUserFeedHandler godoc
//
//	@Summary		Fetches the user feed
//	@Description	Fetches the user feed
//	@Tags			feed
//	@Accept			json
//	@Produce		json
//	@Param			since	query		string	false	"Since"
//	@Param			until	query		string	false	"Until"
//	@Param			limit	query		int		false	"Limit"
//	@Param			offset	query		int		false	"Offset"
//	@Param			sort	query		string	false	"Sort"
//	@Param			tags	query		string	false	"Tags"
//	@Param			search	query		string	false	"Search"
//	@Success		200		{object}	[]domain.PostWithMetadata
//	@Failure		400		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/feed [get]
func (h *Handler) GetUserFeedHandler(w http.ResponseWriter, r *http.Request) {
	fq := pagination.PaginatedFeedQuery{
		Limit:  20,
		Offset: 0,
		Sort:   "desc",
	}

	fq, err := fq.Parse(r)
	if err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}

	if err := response.Validate.Struct(fq); err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}
	ctx := r.Context()
	user := getUserFromCtx(r)

	feed, err := h.Service.PostService.GetUserFeedWithPosts(ctx, user.ID, fq)
	if err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}

	if err := response.JsonResponse(w, http.StatusOK, feed); err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}
}
