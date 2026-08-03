package trending

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidTrendType = errors.New("invalid trend type")

type Service interface {
	GetTrending(ctx context.Context, trendType string) ([]TrendingResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetTrending(ctx context.Context, trendType string) ([]TrendingResponse, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	var startDate time.Time
	switch trendType {
	case "daily":
		startDate = today.AddDate(0, 0, -1)
	case "weekly":
		startDate = today.AddDate(0, 0, -7)
	case "monthly":
		startDate = today.AddDate(0, -1, 0)
	case "all":
		startDate = time.Time{}
	default:
		return nil, ErrInvalidTrendType
	}

	rows, err := s.repo.GetTrendingJokes(ctx, startDate)
	if err != nil {
		return nil, err
	}

	result := make([]TrendingResponse, len(rows))
	for i, row := range rows {
		result[i] = TrendingResponse{
			ID:        row.IDJoke,
			Konten:    row.KontenJoke,
			CreatedAt: row.CreatedAt,
			Score:     row.TotalScore,
		}
	}
	return result, nil
}
