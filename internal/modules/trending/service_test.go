package trending

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

type MockStatsRepository struct{ mock.Mock }

func (m *MockStatsRepository) UpsertDailyStats(ctx context.Context, idJoke int, date time.Time, view, reaction, share int, score float64) error {
	return m.Called(ctx, idJoke, date, view, reaction, share, score).Error(0)
}
func (m *MockStatsRepository) GetTrendingJokes(ctx context.Context, startDate time.Time) ([]TrendingJoke, error) {
	args := m.Called(ctx, startDate)
	return args.Get(0).([]TrendingJoke), args.Error(1)
}

func TestTrendingService_GetTrending(t *testing.T) {
	mockStatsRepo := new(MockStatsRepository)
	service := NewService(mockStatsRepo)

	mockStatsRepo.On("GetTrendingJokes", context.Background(), mock.AnythingOfType("time.Time")).
		Return([]TrendingJoke{}, nil)

	_, err := service.GetTrending(context.Background(), "daily")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestTrendingService_DateBoundaryMidnight(t *testing.T) {
	mockStatsRepo := new(MockStatsRepository)
	service := NewService(mockStatsRepo)

	var capturedStart time.Time
	mockStatsRepo.On("GetTrendingJokes", context.Background(), mock.AnythingOfType("time.Time")).
		Run(func(args mock.Arguments) {
			capturedStart = args.Get(1).(time.Time)
		}).
		Return([]TrendingJoke{}, nil)

	if _, err := service.GetTrending(context.Background(), "daily"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if capturedStart.Hour() != 0 || capturedStart.Minute() != 0 || capturedStart.Second() != 0 {
		t.Errorf("expected startDate at midnight 00:00:00, got %v", capturedStart)
	}

	if _, err := service.GetTrending(context.Background(), "invalid"); err != ErrInvalidTrendType {
		t.Errorf("expected ErrInvalidTrendType, got %v", err)
	}
}
