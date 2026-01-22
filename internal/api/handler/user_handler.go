package handler

import (
	"SOCIAL/internal/api/response"
	"SOCIAL/internal/domain"
	"SOCIAL/internal/store"
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type userKey string

const userCtx userKey = "user"

// GetUser godoc
//
//	@Summary		Fetches a user profile
//	@Description	Fetches a user profile by ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"User ID"
//	@Success		200	{object}	domain.User
//	@Failure		400	{object}	error
//	@Failure		404	{object}	error
//	@Failure		500	{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/{id} [get]
func (h *Handler) GetUserHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	err := response.JsonResponse(w, http.StatusOK, *user)
	if err != nil {
		return
	}
}

type FollowerUser struct {
	UserID int64 `json:"user_id"`
}

// FollowUser godoc
//
//	@Summary		Follows a user
//	@Description	Follows a user by ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			userID	path		int		true	"User ID"
//	@Success		204		{string}	string	"User followed"
//	@Failure		400		{object}	error	"User payload missing"
//	@Failure		404		{object}	error	"User not found"
//	@Security		ApiKeyAuth
//	@Router			/users/{userID}/follow [put]
func (h *Handler) FollowUserHandler(w http.ResponseWriter, r *http.Request) {
	followee := getUserFromCtx(r)
	//TO DO Revert back to authUser ID from ctx
	var payload FollowerUser
	if err := response.ReadJSON(w, r, &payload); err != nil {
		response.BadRequestResponse(w, r, err, *h.LogHelper)
		return
	}
	ctx := r.Context()
	if err := h.Service.FollowerService.FollowUser(ctx, followee.ID, payload.UserID); err != nil {
		switch {
		case errors.Is(err, store.ErrConflict):
			response.ConflictResponse(w, r, err, *h.LogHelper)
			return
		default:
			response.InternalServerError(w, r, err, *h.LogHelper)
			return
		}
	}
	err := response.JsonResponse(w, http.StatusNoContent, nil)
	if err != nil {
		return
	}
}

// UnfollowUser gdoc
//
//	@Summary		Unfollow a user
//	@Description	Unfollow a user by ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			userID	path		int		true	"User ID"
//	@Success		204		{string}	string	"User unfollowed"
//	@Failure		400		{object}	error	"User payload missing"
//	@Failure		404		{object}	error	"User not found"
//	@Security		ApiKeyAuth
//	@Router			/users/{userID}/unfollow [put]
func (h *Handler) UnfollowUserHandler(w http.ResponseWriter, r *http.Request) {
	unfollowedUser := getUserFromCtx(r)
	//TO DO Revert back to authUser ID from ctx
	var payload FollowerUser
	if err := response.ReadJSON(w, r, &payload); err != nil {
		response.BadRequestResponse(w, r, err, *h.LogHelper)
		return
	}
	ctx := r.Context()
	if err := h.Service.FollowerService.UnfollowUser(ctx, unfollowedUser.ID, payload.UserID); err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}

	err := response.JsonResponse(w, http.StatusNoContent, nil)
	if err != nil {
		return
	}

}

// ActivateUser godoc
//
//	@Summary		Activates/Register a user
//	@Description	Activates/Register a user by invitation token
//	@Tags			users
//	@Produce		json
//	@Param			token	path		string	true	"Invitation token"
//	@Success		204		{string}	string	"User activated"
//	@Failure		404		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/activate/{token} [put]
func (h *Handler) ActivateUserHandler(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	ctx := r.Context()
	err := h.Service.UserService.ActivateUser(ctx, token)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			response.NotFoundResponse(w, r, err, *h.LogHelper)
		default:
			response.InternalServerError(w, r, err, *h.LogHelper)
		}
		return
	}
	if err := response.JsonResponse(w, http.StatusNoContent, nil); err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
	}
	return
}

func (h *Handler) UserContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idParam := chi.URLParam(r, "userID")
		userID, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			response.InternalServerError(w, r, err, *h.LogHelper)
			return
		}
		ctx := r.Context()
		user, err := h.Service.UserService.GetUserByID(ctx, userID)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				response.NotFoundResponse(w, r, err, *h.LogHelper)
			default:
				response.InternalServerError(w, r, err, *h.LogHelper)
			}
			return
		}
		ctx = context.WithValue(ctx, userCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getUserFromCtx(r *http.Request) *domain.User {
	user, _ := r.Context().Value(userCtx).(*domain.User)
	return user
}
