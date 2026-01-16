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

type userKey string

const userCtx userKey = "user"

func (h *Handler) GetUserHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	err := Utils.JsonResponse(w, http.StatusOK, *user)
	if err != nil {
		return
	}
}

type FollowerUser struct {
	UserID int64 `json:"user_id"`
}

func (h *Handler) FollowUserHandler(w http.ResponseWriter, r *http.Request) {
	followee := getUserFromCtx(r)
	//TO DO Revert back to authUser ID from ctx
	var payload FollowerUser
	if err := Utils.ReadJSON(w, r, &payload); err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	ctx := r.Context()
	if err := h.Store.Followers.Follow(ctx, followee.ID, payload.UserID); err != nil {
		switch {
		case errors.Is(err, store.ErrConflict):
			Utils.ConflictResponse(w, r, err)
			return
		default:
			Utils.InternalServerError(w, r, err)
			return
		}
	}
	err := Utils.JsonResponse(w, http.StatusNoContent, nil)
	if err != nil {
		return
	}
}

func (h *Handler) UnfollowUserHandler(w http.ResponseWriter, r *http.Request) {
	unfollowedUser := getUserFromCtx(r)
	//TO DO Revert back to authUser ID from ctx
	var payload FollowerUser
	if err := Utils.ReadJSON(w, r, &payload); err != nil {
		Utils.BadRequestResponse(w, r, err)
		return
	}
	ctx := r.Context()
	if err := h.Store.Followers.Unfollow(ctx, unfollowedUser.ID, payload.UserID); err != nil {
		Utils.InternalServerError(w, r, err)
		return
	}

	err := Utils.JsonResponse(w, http.StatusNoContent, nil)
	if err != nil {
		return
	}

}

func (h *Handler) UserContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idParam := chi.URLParam(r, "userID")
		userID, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			Utils.InternalServerError(w, r, err)
			return
		}
		ctx := r.Context()
		user, err := h.Store.Users.GetByID(ctx, userID)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				Utils.NotFoundResponse(w, r, err)
			default:
				Utils.InternalServerError(w, r, err)
			}
			return
		}
		ctx = context.WithValue(ctx, userCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getUserFromCtx(r *http.Request) *store.User {
	user, _ := r.Context().Value(userCtx).(*store.User)
	return user
}
