package handler

import (
	"SOCIAL/internal/api/response"
	"SOCIAL/internal/domain"
	"SOCIAL/internal/store"
	"crypto/sha256"
	"encoding/hex"
	"github.com/google/uuid"
	"net/http"
)

type RegisterUserPayload struct {
	Username string `json:"username" validate:"required,max=100"`
	Email    string `json:"email" validate:"required,max=255"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

// registerUserHandler godoc
//
//	@Summary		Register a user
//	@Description	Register a user
//	@Tags			authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		RegisterUserPayload	true	"User credentials"
//	@Success		201		{object}	domain.User   "User Registered"
//	@Failure		400		{object}	error
//	@Failure		500		{object}	error
//	@Router			/authentication/{users} [post]
func (h *Handler) RegisterUserHandler(w http.ResponseWriter, r *http.Request) {
	var payload RegisterUserPayload
	err := response.ReadJSON(w, r, payload)
	if err != nil {
		response.BadRequestResponse(w, r, err, *h.LogHelper)
		return
	}

	if err = response.Validate.Struct(payload); err != nil {
		response.BadRequestResponse(w, r, err, *h.LogHelper)
		return
	}

	user := domain.User{
		Username: payload.Username,
		Email:    payload.Email,
	}
	//hash the user password
	if err := user.Password.Set(payload.Password); err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}
	ctx := r.Context()

	plainToken := uuid.New().String()
	//store the token hash
	hash := sha256.Sum256([]byte(plainToken))
	tokenHash := hex.EncodeToString(hash[:])
	//store the user
	err = h.Service.AuthService.CreateAndInviteUser(ctx, &user, tokenHash, h.Config.Mail.Exp)
	if err != nil {
		switch err {
		case store.ErrDuplicateEmail:
			response.BadRequestResponse(w, r, err, *h.LogHelper)
		case store.ErrDuplicateUsername:
			response.BadRequestResponse(w, r, err, *h.LogHelper)
		default:
			response.InternalServerError(w, r, err, *h.LogHelper)
		}
		return
	}
	//send email

	if err := response.JsonResponse(w, http.StatusCreated, nil); err != nil {
		response.InternalServerError(w, r, err, *h.LogHelper)
		return
	}

}
