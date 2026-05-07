package trending

import (
	"net/http"

	"backend-jokes4bapak/internal/shared/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetTrending(c *gin.Context) {
	trendType := c.Query("type")
	if trendType == "" {
		response.Error(c, http.StatusBadRequest, "type is required")
		return
	}

	result, err := h.service.GetTrending(c.Request.Context(), trendType)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, map[string]interface{}{"data": result})
}
