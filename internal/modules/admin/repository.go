package admin

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminUser struct {
	IDAdmin      int
	Username     string
	PasswordHash string
}

type Repository interface {
	GetByUsername(ctx context.Context, username string) (*AdminUser, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) GetByUsername(ctx context.Context, username string) (*AdminUser, error) {
	var user AdminUser
	err := r.db.QueryRow(
		ctx,
		`SELECT id_admin, username, password_hash FROM admin WHERE username = $1`,
		username,
	).Scan(&user.IDAdmin, &user.Username, &user.PasswordHash)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
