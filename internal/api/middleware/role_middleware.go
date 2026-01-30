package middleware

import (
	"github.com/shinnigami911/SocialNetwork/internal/api/response"
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"context"
	"net/http"
)

func (m *Middleware) CheckPostOwnership(requiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//check if it is this users' post
		ctx := r.Context()
		user, _ := ctx.Value(domain.UserCtx).(*domain.User)
		post, _ := ctx.Value(domain.PostCtx).(*domain.Post)
		if post.UserID == user.ID {
			next.ServeHTTP(w, r)
			return
		}

		//role precedence
		allowed, err := m.checkRolePrecedence(ctx, user, requiredRole)
		if err != nil {
			response.InternalServerError(w, r, err, m.LogHelper)
		}

		if !allowed {
			response.ForbiddenResponse(w, r, m.LogHelper)
			return
		}
		next.ServeHTTP(w, r)

	})
}

func (m *Middleware) checkRolePrecedence(ctx context.Context, user *domain.User, requiredRole string) (bool, error) {
	role, err := m.Service.RoleService.GetRoleByName(ctx, requiredRole)
	if err != nil {
		return false, err
	}
	return user.Role.Level >= role.Level, nil
}
