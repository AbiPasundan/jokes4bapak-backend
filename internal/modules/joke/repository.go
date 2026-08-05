package joke

import (
	"context"
	"strings"

	"backend-jokes4bapak/internal/shared/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type Repository interface {
	GetJokes(ctx context.Context, catID string, search string, limit, offset int) ([]Joke, int, error)
	GetJokeByID(ctx context.Context, id int) (*Joke, error)
	GetRandomJoke(ctx context.Context) (*Joke, error)
	CreateJoke(ctx context.Context, konten string, catID string) (*Joke, error)
	UpdateJoke(ctx context.Context, id int, konten string, catID string) error
	DeleteJoke(ctx context.Context, id int) error
	GetCategories(ctx context.Context) ([]Category, error)
	GetJokesByCategoryID(ctx context.Context, catID string) ([]Joke, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) GetJokes(ctx context.Context, catID string, search string, limit, offset int) ([]Joke, int, error) {
	escapedSearch := likeEscaper.Replace(search)
	rows, err := r.db.Query(ctx, queryGetJokes, catID, escapedSearch, limit, offset)
	if err != nil {
		logger.Log.Error("database query failed", zap.Error(err), zap.String("query", "GetJokes"))
		return nil, 0, err
	}
	defer rows.Close()

	var jokes []Joke
	for rows.Next() {
		var j Joke
		if err := rows.Scan(&j.IDJoke, &j.KontenJoke, &j.CreatedAt, &j.NamaKategori, &j.IDKategori); err != nil {
			return nil, 0, err
		}
		jokes = append(jokes, j)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var count int
	err = r.db.QueryRow(ctx, queryCountJokes, catID, escapedSearch).Scan(&count)
	if err != nil {
		logger.Log.Error("database query failed", zap.Error(err), zap.String("query", "CountJokes"))
		return nil, 0, err
	}

	return jokes, count, nil
}

func (r *repository) GetJokeByID(ctx context.Context, id int) (*Joke, error) {
	var j Joke
	err := r.db.QueryRow(ctx, queryGetJokeByID, id).Scan(&j.IDJoke, &j.KontenJoke, &j.CreatedAt, &j.NamaKategori, &j.IDKategori)
	if err != nil {
		logger.Log.Error("database query failed", zap.Error(err), zap.String("query", "GetJokeByID"))
		return nil, err
	}
	return &j, nil
}

func (r *repository) GetRandomJoke(ctx context.Context) (*Joke, error) {
	var j Joke
	err := r.db.QueryRow(ctx, queryGetRandomJoke).Scan(&j.IDJoke, &j.KontenJoke, &j.CreatedAt, &j.NamaKategori, &j.IDKategori)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (r *repository) CreateJoke(ctx context.Context, konten string, catID string) (*Joke, error) {
	var j Joke
	err := r.db.QueryRow(ctx, queryCreateJoke, catID, konten).Scan(&j.IDJoke, &j.IDKategori, &j.KontenJoke, &j.CreatedAt)
	if err != nil {
		logger.Log.Error("database query failed", zap.Error(err), zap.String("query", "CreateJoke"))
		return nil, err
	}
	return &j, nil
}

func (r *repository) UpdateJoke(ctx context.Context, id int, konten string, catID string) error {
	tag, err := r.db.Exec(ctx, queryUpdateJoke, id, konten, catID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *repository) DeleteJoke(ctx context.Context, id int) error {
	tag, err := r.db.Exec(ctx, queryDeleteJoke, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *repository) GetCategories(ctx context.Context) ([]Category, error) {
	rows, err := r.db.Query(ctx, queryGetCategories)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.IDKategori, &c.NamaKategori, &c.Emote, &c.Description, &c.Color, &c.CreatedAt, &c.TotalJokes); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *repository) GetJokesByCategoryID(ctx context.Context, catID string) ([]Joke, error) {
	rows, err := r.db.Query(ctx, queryGetJokesByCategoryID, catID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jokes []Joke
	for rows.Next() {
		var j Joke
		if err := rows.Scan(&j.IDJoke, &j.KontenJoke, &j.CreatedAt, &j.NamaKategori, &j.IDKategori); err != nil {
			return nil, err
		}
		jokes = append(jokes, j)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return jokes, nil
}
