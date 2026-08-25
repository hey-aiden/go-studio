package router

import (
	"github.com/gin-gonic/gin"

	"gin-serve/internal/handler"
	"gin-serve/internal/repository"
	"gin-serve/internal/service"
)

// SetupRouter 配置并返回一个配置好的 Gin router 实例。
// 路由以 /api/v1 为前缀分组，便于后续扩展 API 版本。
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// 基础中间件
	r.Use(gin.Logger(), gin.Recovery())

	// 初始化依赖
	pingSvc := service.NewPingService()
	pingH := handler.NewPingHandler(pingSvc)

	articleStore := repository.NewMemoryArticleStore()
	articleSvc := service.NewArticleService(articleStore)
	articleH := handler.NewArticleHandler(articleSvc)

	// 注册路由
	v1 := r.Group("/api/v1")
	{
		v1.GET("/ping", pingH.Ping)

		articles := v1.Group("/articles")
		{
			articles.POST("", articleH.Create)
			articles.GET("", articleH.List)
			articles.GET("/:id", articleH.GetByID)
			articles.PUT("/:id", articleH.Update)
			articles.DELETE("/:id", articleH.Delete)
		}
	}

	return r
}
