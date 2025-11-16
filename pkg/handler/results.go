package handler

import (
	"fmt"
	"net/http"

	models "aeza-checker/pkg/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Создание (сохранение) результата
func (h *Handler) createResult(c *gin.Context) {
	var input models.Result
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Генерируем ID, если его нет
	if input.ID == uuid.Nil {
		input.ID = uuid.New()
	}

	if err := h.services.Result.SaveResult(&input); err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, input)
}

// Получение всех результатов
func (h *Handler) getAllResults(c *gin.Context) {
	results, err := h.services.Result.GetAll()
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": results,
	})
}

// Получение результатов по TaskID
func (h *Handler) getResultsByTaskID(c *gin.Context) {
	idStr := c.Param("task_id")
	if idStr == "" {
		newErrorResponse(c, http.StatusBadRequest, "invalid task_id param")
		return
	}

	taskID, err := uuid.Parse(idStr)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid UUID format")
		return
	}

	results, err := h.services.Result.GetResultsByTaskID(taskID)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": results,
	})
}

// Получение последних результатов по агенту (например, limit=10)
func (h *Handler) getLatestResultsByAgent(c *gin.Context) {
	idStr := c.Param("agent_id")
	if idStr == "" {
		newErrorResponse(c, http.StatusBadRequest, "invalid agent_id param")
		return
	}

	agentID, err := uuid.Parse(idStr)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid UUID format")
		return
	}

	limitParam := c.DefaultQuery("limit", "10")
	var limit int
	if _, err := fmt.Sscanf(limitParam, "%d", &limit); err != nil {
		limit = 10
	}

	results, err := h.services.Result.GetLatestByAgent(agentID, limit)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": results,
	})
}

// Удаление результата
func (h *Handler) deleteResult(c *gin.Context) {
	idStr := c.Param("id")
	if idStr == "" {
		newErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		newErrorResponse(c, http.StatusBadRequest, "invalid UUID format")
		return
	}

	if err := h.services.Result.Delete(id); err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
