package interaction

import (
	"errors"
	"net/http"

	"backend-jokes4bapak/internal/shared/logger"
	"backend-jokes4bapak/internal/shared/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) AddInteraction(c *gin.Context) {
	var req InteractionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request")
		return
	}

	if err := h.service.AddInteraction(c.Request.Context(), &req); err != nil {
		switch {
		case errors.Is(err, ErrInvalidInteractionType):
			response.Error(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrJokeNotFound):
			response.Error(c, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrDuplicateInteraction):
			response.Error(c, http.StatusConflict, err.Error())
		default:
			logger.Log.Error("failed to add interaction", zap.Error(err))
			response.Error(c, http.StatusInternalServerError, "failed to add interaction")
		}
		return
	}

	response.Success(c, http.StatusOK, SuccessResponse{Message: "ok"})
}
