package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-serve/internal/service"
)

// PingHandler 处理 ping 相关的 HTTP 请求
type PingHandler struct {
	svc *service.PingService
}

// NewPingHandler 创建 PingHandler 实例
func NewPingHandler(svc *service.PingService) *PingHandler {
	return &PingHandler{svc: svc}
}

// Ping 处理 GET /api/v1/ping 请求
func (h *PingHandler) Ping(c *gin.Context) {
	resp := h.svc.Ping()
	c.JSON(http.StatusOK, resp)
}
