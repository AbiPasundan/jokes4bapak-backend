package admin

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

func (h *Handler) Login(c *gin.Context) {
	var req AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request")
		return
	}

	token, err := h.service.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid credentials")
		return
	}

	response.Success(c, http.StatusOK, AdminLoginResponse{Token: token})
}

func (h *Handler) CreateJoke(c *gin.Context) {
	var req CreateJokeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request")
		return
	}

	if err := h.service.CreateJoke(c.Request.Context(), req.KontenJoke, req.IDKategori); err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to create joke")
		return
	}

	response.Success(c, http.StatusOK, SuccessResponse{Message: "joke created"})
}

func (h *Handler) UpdateJoke(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	var req UpdateJokeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request")
		return
	}

	if err := h.service.UpdateJoke(c.Request.Context(), id, req.KontenJoke, req.IDKategori); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.Error(c, http.StatusNotFound, "joke not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "failed to update joke")
		return
	}

	response.Success(c, http.StatusOK, SuccessResponse{Message: "joke updated"})
}

func (h *Handler) DeleteJoke(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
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

	response.Success(c, http.StatusOK, SuccessResponse{Message: "joke deleted"})
}
