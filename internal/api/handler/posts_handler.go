package handler

import (
	"SOCIAL/internal/api/response"
	"SOCIAL/internal/domain"
	"SOCIAL/internal/service"
	"SOCIAL/internal/store"
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// created so that user cannot override db or send unwanted payload like sending created at,postId etc.
type createPostPayload struct {
	Title   string   `json:"title" validate:"required,max=100"`
	Content string   `json:"content" validate:"required,max=1000"`
	Tags    []string `json:"tags"`
}

type postKey string

const postCtx postKey = "post" //we do this to avoid bug : another middleware can have the same key if we directly use string which can collide

// CreatePost godoc
//
//	@Summary		Creates a post
//	@Description	Creates a post
//	@Tags			posts
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		createPostPayload	true	"Post payload"
//	@Success		201		{object}	domain.Post
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/posts [post]
func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	var payload createPostPayload
	err := response.ReadJSON(w, r, &payload)
	if err != nil {
		response.BadRequestResponse(w, r, err, *h.LogHelper)
		return
	}
	if err := response.Validate.Struct(payload); err != nil {
		response.BadRequestResponse(w, r, err, *h.LogHelper)
		return
	}
	ctx := r.Context()

	post := &domain.Post{
		Title:   payload.Title,
		Content: payload.Content,
		Tags:    payload.Tags,
		UserID:  1, //TO DO Revert back to authUser ID from ctx
	}

	err = h.Service.PostService.CreatePost(ctx, post)
	if err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}

	err = response.JsonResponse(w, http.StatusCreated, post)
	if err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}
}

// GetPost godoc
//
//	@Summary		Fetches a post
//	@Description	Fetches a post by ID
//	@Tags			posts
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"Post ID"
//	@Success		200	{object}	domain.Post
//	@Failure		404	{object}	error
//	@Failure		500	{object}	error
//	@Security		ApiKeyAuth
//	@Router			/posts/{id} [get]
func (h *Handler) GetPostHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	post := getPostFromCtx(r)
	comments, err := h.Service.CommentService.GetCommentByPostID(ctx, post.ID)
	if err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}
	post.Comments = comments

	if err := response.JsonResponse(w, http.StatusOK, post); err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}
}

// DeletePost godoc
//
//	@Summary		Deletes a post
//	@Description	Delete a post by ID
//	@Tags			posts
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"Post ID"
//	@Success		204	{object} string
//	@Failure		404	{object}	error
//	@Failure		500	{object}	error
//	@Security		ApiKeyAuth
//	@Router			/posts/{id} [delete]
func (h *Handler) DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "postID")
	postID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}
	ctx := r.Context()
	err = h.Service.PostService.DeletePost(ctx, postID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			response.NotFoundResponse(w, r, err, *h.LogHelper)
		default:
			response.InternalServerError(w, r, err, *h.LogHelper)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type UpdatePostPayload struct {
	Title   *string `json:"title" validate:"omitempty,max=100"`
	Content *string `json:"content" validate:"omitempty,max=1000"`
}

// UpdatePost godoc
//
//	@Summary		Updates a post
//	@Description	Updates a post by ID
//	@Tags			posts
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int					true	"Post ID"
//	@Param			payload	body		UpdatePostPayload	true	"Post payload"
//	@Success		200		{object}	domain.Post
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		404		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/posts/{id} [patch]
func (h *Handler) UpdatePostHandler(w http.ResponseWriter, r *http.Request) {
	post := getPostFromCtx(r)
	var payload UpdatePostPayload

	err := response.ReadJSON(w, r, &payload)
	if err != nil {
		response.BadRequestResponse(w, r, err, *h.LogHelper)
		return
	}
	if err := response.Validate.Struct(payload); err != nil {
		response.BadRequestResponse(w, r, err, *h.LogHelper)
		return
	}

	err = h.Service.PostService.UpdatePost(r.Context(), service.UpdatePostParams{
		Title:   payload.Title,
		Content: payload.Content,
	})

	if err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}
	if err := response.JsonResponse(w, http.StatusOK, post); err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}

}

func (h *Handler) PostContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idParam := chi.URLParam(r, "postID")
		postID, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			response.InternalServerError(w, r, err, *h.LogHelper)
			return
		}
		ctx := r.Context()
		post, err := h.Service.PostService.GetPostByID(ctx, postID)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				response.NotFoundResponse(w, r, err, *h.LogHelper)
			default:
				response.InternalServerError(w, r, err, *h.LogHelper)
			}
			return
		}
		ctx = context.WithValue(ctx, postCtx, post)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getPostFromCtx(r *http.Request) *domain.Post {
	post, _ := r.Context().Value(postCtx).(*domain.Post)
	return post
}
