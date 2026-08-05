package joke

import (
	"context"
)

type Service interface {
	GetJokes(ctx context.Context, catID string, search string, page, limit int) ([]Joke, int, error)
	GetJokeByID(ctx context.Context, id int) (*Joke, error)
	GetRandomJoke(ctx context.Context) (*Joke, error)
	GetCategories(ctx context.Context) ([]Category, error)
	GetJokesByCategoryID(ctx context.Context, catID string) ([]Joke, error)
	CreateJoke(ctx context.Context, konten string, catID string) (*Joke, error)
	UpdateJoke(ctx context.Context, id int, konten string, catID string) error
	DeleteJoke(ctx context.Context, id int) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetJokes(ctx context.Context, catID string, search string, page, limit int) ([]Joke, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit
	return s.repo.GetJokes(ctx, catID, search, limit, offset)
}

func (s *service) GetJokeByID(ctx context.Context, id int) (*Joke, error) {
	return s.repo.GetJokeByID(ctx, id)
}

func (s *service) GetRandomJoke(ctx context.Context) (*Joke, error) {
	return s.repo.GetRandomJoke(ctx)
}

func (s *service) GetCategories(ctx context.Context) ([]Category, error) {
	return s.repo.GetCategories(ctx)
}

func (s *service) GetJokesByCategoryID(ctx context.Context, catID string) ([]Joke, error) {
	return s.repo.GetJokesByCategoryID(ctx, catID)
}

func (s *service) CreateJoke(ctx context.Context, konten string, catID string) (*Joke, error) {
	return s.repo.CreateJoke(ctx, konten, catID)
}

func (s *service) UpdateJoke(ctx context.Context, id int, konten string, catID string) error {
	return s.repo.UpdateJoke(ctx, id, konten, catID)
}

func (s *service) DeleteJoke(ctx context.Context, id int) error {
	return s.repo.DeleteJoke(ctx, id)
}
