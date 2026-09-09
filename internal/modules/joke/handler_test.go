package joke

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/mock"
)

type mockRepo struct{ mock.Mock }

func (m *mockRepo) GetJokes(ctx context.Context, catID, search string, limit, offset int) ([]Joke, int, error) {
	args := m.Called(ctx, catID, search, limit, offset)
	return args.Get(0).([]Joke), args.Int(1), args.Error(2)
}
func (m *mockRepo) GetJokeByID(ctx context.Context, id int) (*Joke, error) { return nil, nil }
func (m *mockRepo) GetRandomJoke(ctx context.Context) (*Joke, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Joke), args.Error(1)
}
func (m *mockRepo) CreateJoke(ctx context.Context, konten, catID string) (*Joke, error) {
	return nil, nil
}
func (m *mockRepo) UpdateJoke(ctx context.Context, id int, konten, catID string) error { return nil }
func (m *mockRepo) DeleteJoke(ctx context.Context, id int) error                       { return nil }
func (m *mockRepo) GetCategories(ctx context.Context) ([]Category, error)              { return nil, nil }
func (m *mockRepo) GetJokesByCategoryID(ctx context.Context, catID string) ([]Joke, error) {
	return nil, nil
}

func TestJokeHandler_GetJokes_PaginationEdgeCases(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		name          string
		query         string
		expectedLimit int
		expectedPage  int
		expectedTotal int
	}{
		{"limit zero", "/jokes?limit=0&page=0", 10, 1, 3},
		{"limit non-numeric", "/jokes?limit=abc&page=xyz", 10, 1, 3},
		{"limit negative", "/jokes?limit=-5&page=-2", 10, 1, 3},
		{"limit clamped max", "/jokes?limit=999&page=1", 100, 1, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(mockRepo)
			repo.On("GetJokes", mock.Anything, "", "", tc.expectedLimit, 0).
				Return([]Joke{{IDJoke: 1, KontenJoke: "haha", NamaKategori: "Receh", IDKategori: "receh"}}, 25, nil)

			h := NewHandler(NewService(repo))
			r := gin.New()
			r.GET("/jokes", h.GetJokes)

			req := httptest.NewRequest(http.MethodGet, tc.query, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
			}

			var resp JokeListResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			if len(resp.Data) != 1 || resp.Data[0].IDKategori != "receh" {
				t.Errorf("expected id_kategori 'receh' in joke response, got %+v", resp.Data)
			}
			if resp.Meta.Page != tc.expectedPage {
				t.Errorf("expected page %d, got %d", tc.expectedPage, resp.Meta.Page)
			}
			if resp.Meta.TotalPage != tc.expectedTotal {
				t.Errorf("expected total_page %d, got %d", tc.expectedTotal, resp.Meta.TotalPage)
			}
		})
	}
}

func TestJokeHandler_GetRandomJoke_EmptyReturns404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockRepo)
	repo.On("GetRandomJoke", mock.Anything).Return(nil, pgx.ErrNoRows)

	h := NewHandler(NewService(repo))
	r := gin.New()
	r.GET("/jokes/random", h.GetRandomJoke)

	req := httptest.NewRequest(http.MethodGet, "/jokes/random", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestLikeEscaper(t *testing.T) {
	got := likeEscaper.Replace(`100% _test_\`)
	want := `100\% \_test\_\\`
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
