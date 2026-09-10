package admin

import (
	"errors"
	"net/http"
	"strconv"

	"backend-jokes4bapak/internal/middleware"
	"backend-jokes4bapak/internal/shared/logger"
	"backend-jokes4bapak/internal/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func bindJSON(c *gin.Context, dst interface{}) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			response.Error(c, http.StatusRequestEntityTooLarge, "request body too large")
			return false
		}
		response.Error(c, http.StatusBadRequest, "invalid request")
		return false
	}
	return true
}

func (h *Handler) Login(c *gin.Context) {
	var req AdminLoginRequest
	if !bindJSON(c, &req) {
		return
	}

	token, err := h.service.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid credentials")
		return
	}

	response.Success(c, http.StatusOK, AdminLoginResponse{Token: token})
}

func (h *Handler) Me(c *gin.Context) {
	username := c.GetString(middleware.ContextKeyAdminUsername)
	role := c.GetString(middleware.ContextKeyAdminRole)
	if username == "" {
		response.Error(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	response.Success(c, http.StatusOK, AdminMeResponse{
		Username: username,
		Role:     role,
	})
}

func (h *Handler) CreateJoke(c *gin.Context) {
	var req CreateJokeRequest
	if !bindJSON(c, &req) {
		return
	}

	created, err := h.service.CreateJoke(c.Request.Context(), req.KontenJoke, req.IDKategori)
	if err != nil {
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrInvalidCategory) {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to create joke")
		return
	}

	logger.Log.Info("admin created joke",
		zap.String("admin", c.GetString(middleware.ContextKeyAdminUsername)),
		zap.Int("joke_id", created.IDJoke),
		zap.String("category_id", created.IDKategori),
	)

	response.Success(c, http.StatusCreated, AdminJokeResponse{
		ID:         created.IDJoke,
		Konten:     created.KontenJoke,
		IDKategori: created.IDKategori,
		CreatedAt:  created.CreatedAt,
	})
}

func (h *Handler) UpdateJoke(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	var req UpdateJokeRequest
	if !bindJSON(c, &req) {
		return
	}

	if err := h.service.UpdateJoke(c.Request.Context(), id, req.KontenJoke, req.IDKategori); err != nil {
		if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrInvalidCategory) {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(c, http.StatusNotFound, "joke not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to update joke")
		return
	}

	logger.Log.Info("admin updated joke",
		zap.String("admin", c.GetString(middleware.ContextKeyAdminUsername)),
		zap.Int("joke_id", id),
	)

	response.Success(c, http.StatusOK, SuccessResponse{Message: "joke updated"})
}

func (h *Handler) DeleteJoke(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.service.DeleteJoke(c.Request.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(c, http.StatusNotFound, "joke not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to delete joke")
		return
	}

	logger.Log.Info("admin deleted joke",
		zap.String("admin", c.GetString(middleware.ContextKeyAdminUsername)),
		zap.Int("joke_id", id),
	)

	response.Success(c, http.StatusOK, SuccessResponse{Message: "joke deleted"})
}
