package interaction

import (
	"context"
	"errors"
	"time"

	"backend-jokes4bapak/internal/shared/logger"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Repository interface {
	CreateInteraction(ctx context.Context, idJoke int, guestID, jenis string) error
	CheckDuplicateInteraction(ctx context.Context, guestID string, idJoke int, jenis string) (bool, error)
	GetRecentInteractions(ctx context.Context, duration time.Duration) ([]Interaction, error)
	GetInteractionsSince(ctx context.Context, since time.Time) ([]Interaction, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) CreateInteraction(ctx context.Context, idJoke int, guestID, jenis string) error {
	_, err := r.db.Exec(ctx, queryCreateInteraction, idJoke, guestID, jenis)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateInteraction
		}
		logger.Log.Error("database query failed", zap.Error(err), zap.String("query", "CreateInteraction"))
	}
	return err
}

func (r *repository) CheckDuplicateInteraction(ctx context.Context, guestID string, idJoke int, jenis string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, queryCheckDuplicateInteraction, guestID, idJoke, jenis).Scan(&exists)
	if err != nil {
		logger.Log.Error("database query failed", zap.Error(err), zap.String("query", "CheckDuplicateInteraction"))
	}
	return exists, err
}

func (r *repository) GetRecentInteractions(ctx context.Context, duration time.Duration) ([]Interaction, error) {
	seconds := int(duration.Seconds())
	rows, err := r.db.Query(ctx, queryGetRecentInteractions, seconds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var interactions []Interaction
	for rows.Next() {
		var i Interaction
		if err := rows.Scan(&i.IDInteraction, &i.IDJoke, &i.GuestID, &i.JenisInteraksi, &i.CreatedAt); err != nil {
			return nil, err
		}
		interactions = append(interactions, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return interactions, nil
}

func (r *repository) GetInteractionsSince(ctx context.Context, since time.Time) ([]Interaction, error) {
	rows, err := r.db.Query(ctx, queryGetInteractionsSince, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var interactions []Interaction
	for rows.Next() {
		var i Interaction
		if err := rows.Scan(&i.IDInteraction, &i.IDJoke, &i.GuestID, &i.JenisInteraksi, &i.CreatedAt); err != nil {
			return nil, err
		}
		interactions = append(interactions, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return interactions, nil
}
