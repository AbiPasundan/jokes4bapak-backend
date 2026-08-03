package trending

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	UpsertDailyStats(ctx context.Context, idJoke int, date time.Time, view, reaction, share int, score float64) error
	GetTrendingJokes(ctx context.Context, startDate time.Time) ([]TrendingJoke, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) UpsertDailyStats(ctx context.Context, idJoke int, date time.Time, view, reaction, share int, score float64) error {
	_, err := r.db.Exec(ctx, queryUpsertDailyStats, idJoke, date, view, reaction, share, score)
	return err
}

func (r *repository) GetTrendingJokes(ctx context.Context, startDate time.Time) ([]TrendingJoke, error) {
	rows, err := r.db.Query(ctx, queryGetTrendingJokes, startDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []TrendingJoke
	for rows.Next() {
		var t TrendingJoke
		if err := rows.Scan(&t.IDJoke, &t.KontenJoke, &t.CreatedAt, &t.TotalScore); err != nil {
			return nil, err
		}
		trends = append(trends, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return trends, nil
}
