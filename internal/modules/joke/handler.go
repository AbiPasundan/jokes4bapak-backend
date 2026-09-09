package joke

import (
	"errors"
	"net/http"
	"strconv"

	"backend-jokes4bapak/internal/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetJokes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}
	catID := c.Query("category")
	search := c.Query("search")

	jokes, total, err := h.service.GetJokes(c.Request.Context(), catID, search, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to get jokes")
		return
	}

	totalPage := 0
	if total > 0 {
		totalPage = (total + limit - 1) / limit
	}

	resp := JokeListResponse{
		Data: make([]JokeResponse, len(jokes)),
		Meta: MetaResponse{
			Page:      page,
			TotalPage: totalPage,
		},
	}

	for i, j := range jokes {
		resp.Data[i] = JokeResponse{
			ID:         j.IDJoke,
			Konten:     j.KontenJoke,
			Kategori:   j.NamaKategori,
			IDKategori: j.IDKategori,
			CreatedAt:  j.CreatedAt,
		}
	}

	response.Success(c, http.StatusOK, resp)
}

func (h *Handler) GetJokeByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid ID")
		return
	}

	joke, err := h.service.GetJokeByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "joke not found")
		return
	}

	response.Success(c, http.StatusOK, JokeResponse{
		ID:         joke.IDJoke,
		Konten:     joke.KontenJoke,
		Kategori:   joke.NamaKategori,
		IDKategori: joke.IDKategori,
		CreatedAt:  joke.CreatedAt,
	})
}

func (h *Handler) GetRandomJoke(c *gin.Context) {
	joke, err := h.service.GetRandomJoke(c.Request.Context())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(c, http.StatusNotFound, "no jokes available")
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to get random joke")
		return
	}

	response.Success(c, http.StatusOK, JokeResponse{
		ID:         joke.IDJoke,
		Konten:     joke.KontenJoke,
		Kategori:   joke.NamaKategori,
		IDKategori: joke.IDKategori,
		CreatedAt:  joke.CreatedAt,
	})
}

func (h *Handler) GetCategories(c *gin.Context) {
	cats, err := h.service.GetCategories(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to get categories")
		return
	}

	resp := make(CategoryListResponse, len(cats))
	for i, cat := range cats {
		resp[i] = CategoryResponse{
			ID:          cat.IDKategori,
			Name:        cat.NamaKategori,
			Description: cat.Description,
			Icon:        cat.Emote,
			Color:       cat.Color,
			TotalJokes:  cat.TotalJokes,
		}
	}

	response.Success(c, http.StatusOK, resp)
}

func (h *Handler) GetJokesByCategoryID(c *gin.Context) {
	id := c.Param("id")
	jokes, err := h.service.GetJokesByCategoryID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to get jokes")
		return
	}

	resp := make([]JokeResponse, len(jokes))
	for i, j := range jokes {
		resp[i] = JokeResponse{
			ID:         j.IDJoke,
			Konten:     j.KontenJoke,
			Kategori:   j.NamaKategori,
			IDKategori: j.IDKategori,
			CreatedAt:  j.CreatedAt,
		}
	}

	response.Success(c, http.StatusOK, resp)
}
