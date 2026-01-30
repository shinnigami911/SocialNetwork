package handler

import (
	"context"
	"errors"
	"github.com/shinnigami911/SocialNetwork/internal/api/response"
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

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
	idParam := chi.URLParam(r, "userID")
	userID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || userID < 1 {
		response.BadRequestResponse(w, r, err, h.LogHelper)
	}
	ctx := r.Context()
	isRedisEnabled := h.Config.Rediscfg.Enabled
	user, err := h.Service.UserService.GetUserByID(ctx, userID, isRedisEnabled)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			response.NotFoundResponse(w, r, err, h.LogHelper)
		default:
			response.InternalServerError(w, r, err, h.LogHelper)
		}
		return
	}

	err = response.JsonResponse(w, http.StatusOK, *user)
	if err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}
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
	followerID := getUserFromCtx(r)

	followeeID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
	}
	ctx := r.Context()
	if err := h.Service.FollowerService.FollowUser(ctx, followeeID, followerID.ID); err != nil {
		switch {
		case errors.Is(err, store.ErrConflict):
			response.ConflictResponse(w, r, err, h.LogHelper)
			return
		default:
			response.InternalServerError(w, r, err, h.LogHelper)
			return
		}
	}
	err = response.JsonResponse(w, http.StatusNoContent, nil)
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
	follower := getUserFromCtx(r)

	followeeID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
	}

	ctx := r.Context()
	if err := h.Service.FollowerService.UnfollowUser(ctx, followeeID, follower.ID); err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}

	err = response.JsonResponse(w, http.StatusNoContent, nil)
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
			response.NotFoundResponse(w, r, err, h.LogHelper)
		default:
			response.InternalServerError(w, r, err, h.LogHelper)
		}
		return
	}
	if err := response.JsonResponse(w, http.StatusNoContent, nil); err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
	}
}

func (h *Handler) GetUserPostsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}

	posts, err := h.Service.PostService.GetPostsByUserID(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}

	if err := response.JsonResponse(w, http.StatusOK, posts); err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}
}

type UpdateUserPayload struct {
	Username *string `json:"username" validate:"omitempty,max=100"`
	Email    *string `json:"email" validate:"omitempty,email"`
}

// UpdateUser godoc
//
//	@Summary		Update user profile
//	@Description	Update the logged in user profile
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		UpdateUserPayload	true	"user payload"
//	@Success		200		{object}	domain.User
//	@Failure		400		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/update [patch]
func (h *Handler) UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	user := getUserFromCtx(r)
	var payload UpdateUserPayload
	if err := response.ReadJSON(w, r, &payload); err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}

	if err := response.Validate.Struct(payload); err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}

	if payload.Username != nil {
		user.Username = *payload.Username
	}
	if payload.Email != nil {
		user.Email = *payload.Email
	}

	err := h.Service.UserService.UpdateUser(r.Context(), user)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrDuplicateEmail):
			response.BadRequestResponse(w, r, err, h.LogHelper)
		case errors.Is(err, store.ErrDuplicateUsername):
			response.BadRequestResponse(w, r, err, h.LogHelper)
		default:
			response.InternalServerError(w, r, err, h.LogHelper)
		}
		return
	}

	if err := response.JsonResponse(w, http.StatusOK, user); err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}
}

func (h *Handler) UserContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idParam := chi.URLParam(r, "userID")
		userID, err := strconv.ParseInt(idParam, 10, 64)
		if err != nil {
			response.InternalServerError(w, r, err, h.LogHelper)
			return
		}
		ctx := r.Context()
		isRedisEnabled := h.Config.Rediscfg.Enabled
		user, err := h.Service.UserService.GetUserByID(ctx, userID, isRedisEnabled)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				response.NotFoundResponse(w, r, err, h.LogHelper)
			default:
				response.InternalServerError(w, r, err, h.LogHelper)
			}
			return
		}
		ctx = context.WithValue(ctx, domain.UserCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getUserFromCtx(r *http.Request) *domain.User {
	user, _ := r.Context().Value(domain.UserCtx).(*domain.User)
	return user
}
