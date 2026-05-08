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

// GetTrending
// @Summary Get trending jokes
// @Description Get a list of trending jokes based on type (daily, weekly, monthly, all)
// @Tags Trending
// @Accept json
// @Produce json
// @Param type query string true "Trend type (daily, weekly, monthly, all)" Enums(daily,weekly,monthly,all)
// @Success 200 {object} map[string]interface{} "Success response"
// @Failure 400 {object} response.ErrorResponse "Bad request"
// @Router /trending [get]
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
