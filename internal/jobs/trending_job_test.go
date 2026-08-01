package jobs

import (
	"context"
	"testing"
	"time"

	"backend-jokes4bapak/internal/modules/interaction"
	"backend-jokes4bapak/internal/modules/trending"
	"github.com/stretchr/testify/mock"
)

type mockTrendingRepo struct{ mock.Mock }

func (m *mockTrendingRepo) UpsertDailyStats(ctx context.Context, idJoke int, date time.Time, view, reaction, share int, score float64) error {
	return m.Called(ctx, idJoke, date, view, reaction, share, score).Error(0)
}
func (m *mockTrendingRepo) GetTrendingJokes(ctx context.Context, startDate time.Time) ([]trending.TrendingJoke, error) {
	return nil, nil
}

type mockInteractionRepo struct{ mock.Mock }

func (m *mockInteractionRepo) CreateInteraction(ctx context.Context, idJoke int, guestID, jenis string) error {
	return nil
}
func (m *mockInteractionRepo) CheckDuplicateInteraction(ctx context.Context, guestID string, idJoke int, jenis string) (bool, error) {
	return false, nil
}
func (m *mockInteractionRepo) GetRecentInteractions(ctx context.Context, duration time.Duration) ([]interaction.Interaction, error) {
	return nil, nil
}
func (m *mockInteractionRepo) GetInteractionsSince(ctx context.Context, since time.Time) ([]interaction.Interaction, error) {
	args := m.Called(ctx, since)
	return args.Get(0).([]interaction.Interaction), args.Error(1)
}

func TestAggregateTrending_IdempotentFullDay(t *testing.T) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	tRepo := new(mockTrendingRepo)
	iRepo := new(mockInteractionRepo)

	iRepo.On("GetInteractionsSince", mock.Anything, mock.AnythingOfType("time.Time")).Return([]interaction.Interaction{
		{IDJoke: 1, JenisInteraksi: "view", CreatedAt: today.Add(1 * time.Hour)},
		{IDJoke: 1, JenisInteraksi: "ngakak", CreatedAt: today.Add(2 * time.Hour)},
		{IDJoke: 1, JenisInteraksi: "share", CreatedAt: today.Add(3 * time.Hour)},
	}, nil)

	// Expected score: 1*1 + 1*5 + 1*10 = 16
	tRepo.On("UpsertDailyStats", mock.Anything, 1, today, 1, 1, 1, float64(16)).Return(nil).Once()

	AggregateTrending(context.Background(), tRepo, iRepo)

	tRepo.AssertExpectations(t)
	iRepo.AssertExpectations(t)
}
