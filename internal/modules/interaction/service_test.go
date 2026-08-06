package interaction

import (
	"context"
	"testing"
	"time"

	"backend-jokes4bapak/internal/modules/joke"
	"github.com/stretchr/testify/mock"
)

type MockInteractionRepo struct{ mock.Mock }

func (m *MockInteractionRepo) CreateInteraction(ctx context.Context, idJoke int, guestID, jenis string) error {
	return m.Called(ctx, idJoke, guestID, jenis).Error(0)
}
func (m *MockInteractionRepo) CheckDuplicateInteraction(ctx context.Context, guestID string, idJoke int, jenis string) (bool, error) {
	args := m.Called(ctx, guestID, idJoke, jenis)
	return args.Bool(0), args.Error(1)
}
func (m *MockInteractionRepo) GetRecentInteractions(ctx context.Context, duration time.Duration) ([]Interaction, error) {
	args := m.Called(ctx, duration)
	return args.Get(0).([]Interaction), args.Error(1)
}
func (m *MockInteractionRepo) GetInteractionsSince(ctx context.Context, since time.Time) ([]Interaction, error) {
	args := m.Called(ctx, since)
	return args.Get(0).([]Interaction), args.Error(1)
}

type MockJokeRepo struct{ mock.Mock }

func (m *MockJokeRepo) GetJokeByID(ctx context.Context, id int) (*joke.Joke, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*joke.Joke), args.Error(1)
}
func (m *MockJokeRepo) GetJokes(ctx context.Context, catID string, search string, limit, offset int) ([]joke.Joke, int, error) {
	return nil, 0, nil
}
func (m *MockJokeRepo) GetRandomJoke(ctx context.Context) (*joke.Joke, error) { return nil, nil }
func (m *MockJokeRepo) CreateJoke(ctx context.Context, konten string, catID string) (*joke.Joke, error) {
	return nil, nil
}
func (m *MockJokeRepo) UpdateJoke(ctx context.Context, id int, konten string, catID string) error {
	return nil
}
func (m *MockJokeRepo) DeleteJoke(ctx context.Context, id int) error { return nil }
func (m *MockJokeRepo) GetCategories(ctx context.Context) ([]joke.Category, error) {
	return nil, nil
}
func (m *MockJokeRepo) GetJokesByCategoryID(ctx context.Context, catID string) ([]joke.Joke, error) {
	return nil, nil
}

func TestInteractionService_AddInteraction_Duplicate(t *testing.T) {
	mockInteraction := new(MockInteractionRepo)
	mockJoke := new(MockJokeRepo)
	service := NewService(mockInteraction, mockJoke)

	mockJoke.On("GetJokeByID", context.Background(), 1).Return(&joke.Joke{}, nil)
	mockInteraction.On("CheckDuplicateInteraction", context.Background(), "guest1", 1, "view").Return(true, nil)

	err := service.AddInteraction(context.Background(), &InteractionRequest{
		IDJoke: 1, GuestID: "guest1", Jenis: "view",
	})
	if err == nil || err.Error() != "duplicate interaction" {
		t.Errorf("expected duplicate interaction error, got %v", err)
	}
}
