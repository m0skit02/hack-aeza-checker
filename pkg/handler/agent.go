package handler

import (
	"net/http"

	models "aeza-checker/pkg/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *Handler) createAgent(c *gin.Context) {
	var input models.Agent
	if err := c.BindJSON(&input); err != nil {
		newErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if input.Status == "" {
		input.Status = models.AgentActive
	}

	agent, err := h.services.Agent.Create(&input)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, agent)
}

func (h *Handler) getAllAgents(c *gin.Context) {
	status := c.Query("status") // optional: "active" or "offline"
	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}

	agents, err := h.services.Agent.List(statusPtr)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": agents,
	})
}

func (h *Handler) getAgentByID(c *gin.Context) {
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

	agent, err := h.services.Agent.GetByID(id)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, agent)
}

func (h *Handler) deleteAgent(c *gin.Context) {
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

	if err := h.services.Agent.Delete(id); err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (h *Handler) updateAgentHeartbeat(c *gin.Context) {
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

	if err := h.services.Agent.UpdateHeartbeat(id); err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (h *Handler) setAgentStatus(c *gin.Context) {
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

	var input struct {
		Status string `json:"status"`
	}
	validStatuses := map[string]bool{"active": true, "offline": true}
	if err := c.BindJSON(&input); err != nil || !validStatuses[input.Status] {
		newErrorResponse(c, http.StatusBadRequest, "invalid status")
		return
	}

	if err := h.services.Agent.SetStatus(id, input.Status); err != nil {
		newErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
