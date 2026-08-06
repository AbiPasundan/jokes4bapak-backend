package interaction

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend-jokes4bapak/internal/modules/joke"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
)

func TestInteractionHandler_ErrorStatusMapping(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		name       string
		body       string
		setupMocks func(mi *MockInteractionRepo, mj *MockJokeRepo)
		wantStatus int
	}{
		{
			name:       "invalid interaction type returns 400",
			body:       `{"id_joke":1,"guest_id":"g1","jenis":"invalid"}`,
			setupMocks: func(mi *MockInteractionRepo, mj *MockJokeRepo) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "joke not found returns 404",
			body: `{"id_joke":99,"guest_id":"g1","jenis":"view"}`,
			setupMocks: func(mi *MockInteractionRepo, mj *MockJokeRepo) {
				mj.On("GetJokeByID", mock.Anything, 99).Return((*joke.Joke)(nil), errors.New("not found"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "duplicate interaction returns 409",
			body: `{"id_joke":1,"guest_id":"g1","jenis":"view"}`,
			setupMocks: func(mi *MockInteractionRepo, mj *MockJokeRepo) {
				mj.On("GetJokeByID", mock.Anything, 1).Return(&joke.Joke{IDJoke: 1}, nil)
				mi.On("CheckDuplicateInteraction", mock.Anything, "g1", 1, "view").Return(false, nil)
				mi.On("CreateInteraction", mock.Anything, 1, "g1", "view").Return(ErrDuplicateInteraction)
			},
			wantStatus: http.StatusConflict,
		},
		{
			name: "unexpected db error returns 500",
			body: `{"id_joke":1,"guest_id":"g1","jenis":"view"}`,
			setupMocks: func(mi *MockInteractionRepo, mj *MockJokeRepo) {
				mj.On("GetJokeByID", mock.Anything, 1).Return(&joke.Joke{IDJoke: 1}, nil)
				mi.On("CheckDuplicateInteraction", mock.Anything, "g1", 1, "view").Return(false, nil)
				mi.On("CreateInteraction", mock.Anything, 1, "g1", "view").Return(errors.New("connection refused"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mi := new(MockInteractionRepo)
			mj := new(MockJokeRepo)
			tc.setupMocks(mi, mj)

			h := NewHandler(NewService(mi, mj))
			r := gin.New()
			r.POST("/interactions", h.AddInteraction)

			req := httptest.NewRequest(http.MethodPost, "/interactions", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("expected status %d, got %d: %s", tc.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}
