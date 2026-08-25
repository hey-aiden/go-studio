package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gin-serve/internal/model"
	"gin-serve/internal/service"
)

// ArticleHandler 处理文章相关的 HTTP 请求。
// 只负责解析参数、调用 service、返回统一响应，不含业务逻辑。
type ArticleHandler struct {
	svc *service.ArticleService
}

// NewArticleHandler 创建 ArticleHandler，svc 由外部注入。
func NewArticleHandler(svc *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

// articleRequest 是创建/更新文章的请求体。
type articleRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Author  string `json:"author"`
}

// Create 处理 POST /api/v1/articles。
func (h *ArticleHandler) Create(c *gin.Context) {
	var req articleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Code: 1, Message: "invalid request body"})
		return
	}
	a, err := h.svc.Create(c.Request.Context(), req.Title, req.Content, req.Author)
	if err != nil {
		writeArticleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, model.Response{Code: 0, Message: "ok", Data: a})
}

// GetByID 处理 GET /api/v1/articles/:id。
func (h *ArticleHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	a, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		writeArticleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Message: "ok", Data: a})
}

// List 处理 GET /api/v1/articles?page=1&page_size=10。
func (h *ArticleHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	items, total, err := h.svc.List(c.Request.Context(), page, pageSize)
	if err != nil {
		writeArticleErr(c, err)
		return
	}
	data := model.PageResult{Items: items, Total: total, Page: page, PageSize: pageSize}
	c.JSON(http.StatusOK, model.Response{Code: 0, Message: "ok", Data: data})
}

// Update 处理 PUT /api/v1/articles/:id。
func (h *ArticleHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req articleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Code: 1, Message: "invalid request body"})
		return
	}
	a, err := h.svc.Update(c.Request.Context(), id, req.Title, req.Content, req.Author)
	if err != nil {
		writeArticleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Message: "ok", Data: a})
}

// Delete 处理 DELETE /api/v1/articles/:id。
func (h *ArticleHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeArticleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Response{Code: 0, Message: "ok"})
}

// parseID 解析路径参数 :id，非法时直接写出 400 响应并返回 false。
func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{Code: 1, Message: "invalid id"})
		return 0, false
	}
	return id, true
}

// writeArticleErr 将业务错误映射为 HTTP 状态码与统一响应体。
func writeArticleErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrArticleNotFound):
		c.JSON(http.StatusNotFound, model.Response{Code: 1, Message: err.Error()})
	case errors.Is(err, service.ErrInvalidArticle):
		c.JSON(http.StatusBadRequest, model.Response{Code: 1, Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, model.Response{Code: 1, Message: "internal error"})
	}
}
