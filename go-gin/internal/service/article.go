package service

import (
	"context"
	"errors"
	"time"

	"gin-serve/internal/model"
)

// 业务层哨兵错误。repository 实现接口时也返回这些错误，handler 用 errors.Is 判断。
var (
	ErrArticleNotFound = errors.New("article not found")
	ErrInvalidArticle  = errors.New("invalid article")
)

// ArticleStore 是 ArticleService 依赖的存储接口。
// 接口定义在使用方（service）一侧，而非实现方一侧——
// 这样业务层只依赖抽象，不关心底层是内存、SQLite 还是别的实现。
type ArticleStore interface {
	Create(ctx context.Context, a *model.Article) error
	GetByID(ctx context.Context, id int64) (*model.Article, error)
	List(ctx context.Context, page, pageSize int) ([]model.Article, int64, error)
	Update(ctx context.Context, a *model.Article) error
	Delete(ctx context.Context, id int64) error
}

// ArticleService 负责文章相关的业务逻辑（校验、时间戳等）。
// 它持有 ArticleStore 接口，而非具体实现，通过构造注入。
type ArticleService struct {
	store ArticleStore
}

// NewArticleService 创建 ArticleService，store 由外部注入。
func NewArticleService(store ArticleStore) *ArticleService {
	return &ArticleService{store: store}
}

// Create 校验并创建文章；ID 由存储层分配（模拟数据库自增），CreatedAt 由业务层设定。
func (s *ArticleService) Create(ctx context.Context, title, content, author string) (*model.Article, error) {
	if title == "" {
		return nil, ErrInvalidArticle
	}
	a := &model.Article{
		Title:     title,
		Content:   content,
		Author:    author,
		CreatedAt: time.Now(),
	}
	if err := s.store.Create(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

// GetByID 按 ID 查询文章。
func (s *ArticleService) GetByID(ctx context.Context, id int64) (*model.Article, error) {
	return s.store.GetByID(ctx, id)
}

// List 分页查询文章，返回列表和总数。
func (s *ArticleService) List(ctx context.Context, page, pageSize int) ([]model.Article, int64, error) {
	return s.store.List(ctx, page, pageSize)
}

// Update 全量更新文章；先查再改，保留原 ID 和 CreatedAt。
func (s *ArticleService) Update(ctx context.Context, id int64, title, content, author string) (*model.Article, error) {
	if title == "" {
		return nil, ErrInvalidArticle
	}
	a, err := s.store.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	a.Title = title
	a.Content = content
	a.Author = author
	if err := s.store.Update(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

// Delete 删除文章。
func (s *ArticleService) Delete(ctx context.Context, id int64) error {
	return s.store.Delete(ctx, id)
}
