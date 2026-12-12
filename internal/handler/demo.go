package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"gin-hello-world/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DemoHandler struct {
	service *service.DemoService
	logger  *slog.Logger
}

func NewDemoHandler(demo *service.DemoService, logger *slog.Logger) *DemoHandler {
	return &DemoHandler{service: demo, logger: logger}
}

func (h *DemoHandler) SubmitTask(c *gin.Context) {
	var request struct {
		Message string `json:"message" binding:"required,max=1000"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || strings.TrimSpace(request.Message) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "message must contain 1 to 1000 characters"})
		return
	}
	task, err := h.service.Submit(c.Request.Context(), request.Message)
	if err != nil {
		if errors.Is(err, service.ErrDemoClosed) || errors.Is(err, service.ErrDemoBusy) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"message": err.Error()})
			return
		}
		h.logger.ErrorContext(c.Request.Context(), "create task failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "create task failed"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "task accepted", "data": task})
}

func (h *DemoHandler) GetTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid task id"})
		return
	}
	task, err := h.service.Get(c.Request.Context(), uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"message": "task not found"})
		return
	}
	if err != nil {
		h.logger.ErrorContext(c.Request.Context(), "get task failed", "task_id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "get task failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "success", "data": task})
}

func (h *DemoHandler) Close() {
	h.service.Close()
}
