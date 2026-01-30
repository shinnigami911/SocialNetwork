package store

import (
	"github.com/shinnigami911/SocialNetwork/internal/domain"
	"context"
	"database/sql"
)

type RoleStore struct {
	db *sql.DB
}

func (s *RoleStore) GetByName(ctx context.Context, roleName string) (*domain.Role, error) {
	query := `SELECT id, level, description, name FROM roles WHERE name = $1`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeoutDuration)
	defer cancel()

	var role domain.Role
	err := s.db.QueryRowContext(ctx, query, roleName).Scan(
		&role.ID,
		&role.Level,
		&role.Description,
		&role.Name,
	)

	if err != nil {
		return nil, err
	}

	return &role, nil
}
