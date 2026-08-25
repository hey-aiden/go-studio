package service

import "gin-serve/internal/model"

// PingService 处理 ping 相关的业务逻辑
type PingService struct{}

// NewPingService 创建 PingService 实例
func NewPingService() *PingService {
	return &PingService{}
}

// Ping 返回 ping 的响应结果
func (s *PingService) Ping() *model.Response {
	return &model.Response{
		Code:    0,
		Message: "pong",
	}
}
