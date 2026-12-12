package handler

import (
	"gin-hello-world/internal/service"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HelloHandler struct {
	helloService service.HelloService // 依赖接口
}

func NewHelloHandler(helloService service.HelloService) *HelloHandler {
	return &HelloHandler{
		helloService: helloService,
	}
}

func (h *HelloHandler) Hello(c *gin.Context) {
	message := h.helloService.GetHelloMessage()
	demo, err := h.helloService.TestDemo()
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "hello demo failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "hello demo failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    message + demo,
	})
}
