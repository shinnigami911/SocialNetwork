package handler

import (
	"github.com/shinnigami911/SocialNetwork/internal/api/response"
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"github.com/shinnigami911/SocialNetwork/internal/mailer"
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type RegisterUserPayload struct {
	Username string `json:"username" validate:"required,max=100"`
	Email    string `json:"email" validate:"required,max=255"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type UserWithToken struct {
	*domain.User
	Token string `json:"token"`
}

// RegisterUser godoc
//
//	@Summary		Register a user
//	@Description	Register a user
//	@Tags			authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		RegisterUserPayload	true	"User credentials"
//	@Success		201		{object}	UserWithToken		"User Registered"
//	@Failure		400		{object}	error
//	@Failure		500		{object}	error
//	@Router			/authentication/user [post]
func (h *Handler) RegisterUserHandler(w http.ResponseWriter, r *http.Request) {
	var payload RegisterUserPayload
	err := response.ReadJSON(w, r, &payload)
	if err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}

	if err = response.Validate.Struct(payload); err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}

	user := &domain.User{
		Username: payload.Username,
		Email:    payload.Email,
		Role: domain.Role{
			Name: "user",
		},
	}
	//hash the user password
	if err := user.Password.Set(payload.Password); err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}
	ctx := r.Context()

	plainToken := uuid.New().String()
	//store the token hash
	hash := sha256.Sum256([]byte(plainToken))
	tokenHash := hex.EncodeToString(hash[:])
	//store the user
	err = h.Service.AuthService.CreateAndInviteUser(ctx, user, tokenHash, h.Config.Mail.Exp)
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
	activationURL := fmt.Sprintf("%s/confirm/%s", h.Config.FrontendURL, plainToken)
	isProdEnv := h.Config.Env == "prod"
	vars := struct {
		Username      string
		ActivationURL string
	}{
		Username:      user.Username,
		ActivationURL: activationURL,
	}
	//send email
	status, err := h.Mailer.Send(mailer.UserWelcomeTemplate, user.Username, user.Email, vars, !isProdEnv)
	if err != nil {
		h.LogHelper.Logger.Errorw("error sending welcome email", "error", err)
		//rollback user creation if email fails (SAGA Pattern)
		if err := h.Service.UserService.Delete(ctx, user.ID); err != nil {
			h.LogHelper.Logger.Errorw("error deleting user", "error", err)
		}
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}
	h.LogHelper.Logger.Infow("Email Sent", "status code", status)
	userWithToken := UserWithToken{
		User:  user,
		Token: plainToken,
	}
	if err := response.JsonResponse(w, http.StatusCreated, userWithToken); err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}

}

type CreateUserTokenPayload struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

// createTokenHandler godoc
//
//	@Summary		Creates a token
//	@Description	Creates a token for a user
//	@Tags			authentication
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		CreateUserTokenPayload	true	"User credentials"
//	@Success		200		{string}	string					"Token"
//	@Failure		400		{object}	error
//	@Failure		401		{object}	error
//	@Failure		500		{object}	error
//	@Router			/authentication/token [post]
func (h *Handler) CreateTokenHandler(w http.ResponseWriter, r *http.Request) {
	//parse payload credentials
	var payload CreateUserTokenPayload
	err := response.ReadJSON(w, r, &payload)
	if err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}

	if err = response.Validate.Struct(payload); err != nil {
		response.BadRequestResponse(w, r, err, h.LogHelper)
		return
	}

	//fetch the user if exists or not
	ctx := r.Context()
	user, err := h.Service.UserService.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			response.UnAuthorizedErrorResponse(w, r, err, h.LogHelper)
		default:
			response.InternalServerError(w, r, err, h.LogHelper)
		}
		return
	}

	if err := user.Password.Compare(payload.Password); err != nil {
		response.UnAuthorizedErrorResponse(w, r, err, h.LogHelper)
		return
	}
	//generate the token --> add claims
	claims := jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(h.Config.Auth.TokenAuthConfig.Expiry).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"iss": h.Config.Auth.TokenAuthConfig.Iss,
		"aud": h.Config.Auth.TokenAuthConfig.Iss,
	}
	token, err := h.Authenticator.GenerateToken(claims)
	if err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
	}
	//send it to the client
	if err := response.JsonResponse(w, http.StatusCreated, token); err != nil {
		response.InternalServerError(w, r, err, h.LogHelper)
		return
	}
}
