package trending

import (
	"context"
	"fmt"
	"time"
)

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
	var startDate time.Time
	switch trendType {
	case "daily":
		startDate = time.Now().AddDate(0, 0, -1)
	case "weekly":
		startDate = time.Now().AddDate(0, 0, -7)
	case "monthly":
		startDate = time.Now().AddDate(0, -1, 0)
	case "all":
		startDate = time.Time{}
	default:
		return nil, fmt.Errorf("invalid trend type")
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
