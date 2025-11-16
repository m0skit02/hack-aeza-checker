package handler

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func (h *Handler) getMetrics(c *gin.Context) {
	metrics, err := h.services.Metrics.GetAll()
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": metrics})
}
