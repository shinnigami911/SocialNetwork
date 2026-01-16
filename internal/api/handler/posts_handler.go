package handler

import (
	"SOCIAL/internal/Utils"
	"SOCIAL/internal/store"
	"context"
	"errors"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
)

// created so that user cannot override db or send unwanted payload like sending created at,postId etc.
type createPostPayload struct {
	Title   string   `json:"title" validate:"required,max=100"`
	Content string   `json:"content" validate:"required,max=1000"`
	Tags    []string `json:"tags"`
}

type postKey string

const postCtx postKey = "post" //we do this to avoid bug : another middleware can have the same key if we directly use string which can collide

// still need to validate something lke content length
func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	var payload createPostPayload
	err := Utils.ReadJSON(w, r, &payload)
	if err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	if err := Utils.Validate.Struct(payload); err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	ctx := r.Context()
	post := &store.Post{
		Title:   payload.Title,
		Content: payload.Content,
		Tags:    payload.Tags,
		UserID:  1, //TO DO Revert back to authUser ID from ctx
	}
	err = h.Store.Posts.Create(ctx, post)
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}

	err = Utils.JsonResponse(w, http.StatusCreated, post)
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}
}

func (h *Handler) GetPostHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	post := getPostFromCtx(r)
	comments, err := h.Store.Comments.GetByPostID(ctx, post.ID)
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}
	post.Comments = comments

	if err := Utils.JsonResponse(w, http.StatusOK, post); err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}
}

func (h *Handler) DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "postID")
	postID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}
	ctx := r.Context()
	err = h.Store.Posts.Delete(ctx, postID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			Utils.NotFoundResponse(w, r, err)
		default:
			Utils.InternalServerError(w, r, err)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type UpdatePostPayload struct {
	Title   *string `json:"title" validate:"omitempty,max=100"`
	Content *string `json:"content" validate:"omitempty,max=1000"`
}

func (h *Handler) UpdatePostHandler(w http.ResponseWriter, r *http.Request) {
	post := getPostFromCtx(r)
	var payload UpdatePostPayload

	err := Utils.ReadJSON(w, r, &payload)
	if err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	if err := Utils.Validate.Struct(payload); err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	if payload.Content != nil {
		post.Content = *payload.Content
	}

	if payload.Title != nil {
		post.Title = *payload.Title
	}

	err = h.Store.Posts.Update(r.Context(), post)
	if err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}
	if err := Utils.JsonResponse(w, http.StatusOK, post); err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}

}

func (h *Handler) PostContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idParam := chi.URLParam(r, "postID")
		postID, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			Utils.InternalServerError(w, r, err)
			return
		}
		ctx := r.Context()
		post, err := h.Store.Posts.GetByID(ctx, postID)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				Utils.NotFoundResponse(w, r, err)
			default:
				Utils.InternalServerError(w, r, err)
			}
			return
		}
		ctx = context.WithValue(ctx, postCtx, post)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getPostFromCtx(r *http.Request) *store.Post {
	post, _ := r.Context().Value(postCtx).(*store.Post)
	return post
}
