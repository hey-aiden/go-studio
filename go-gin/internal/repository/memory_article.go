package repository

import (
	"context"
	"sort"
	"sync"

	"gin-serve/internal/model"
	"gin-serve/internal/service"
)

// MemoryArticleStore 是 service.ArticleStore 接口的内存实现。
// 用 map + 读写锁保存数据，nextID 模拟数据库自增主键。
// 注：这里 ctx 参数暂未使用，但保留在签名中，使接口与未来数据库实现对齐。
type MemoryArticleStore struct {
	mu       sync.RWMutex
	articles map[int64]model.Article
	nextID   int64
}

// NewMemoryArticleStore 创建一个空的内存存储。
func NewMemoryArticleStore() *MemoryArticleStore {
	return &MemoryArticleStore{articles: make(map[int64]model.Article)}
}

// Create 分配自增 ID 并保存文章。
func (s *MemoryArticleStore) Create(_ context.Context, a *model.Article) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	a.ID = s.nextID
	s.articles[a.ID] = *a
	return nil
}

// GetByID 按 ID 查询，不存在时返回 service.ErrArticleNotFound。
func (s *MemoryArticleStore) GetByID(_ context.Context, id int64) (*model.Article, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.articles[id]
	if !ok {
		return nil, service.ErrArticleNotFound
	}
	cp := a
	return &cp, nil
}

// List 返回按 ID 升序、分页后的文章列表及总数。
func (s *MemoryArticleStore) List(_ context.Context, page, pageSize int) ([]model.Article, int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	total := int64(len(s.articles))

	ids := make([]int64, 0, len(s.articles))
	for id := range s.articles {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	start := (page - 1) * pageSize
	if start < 0 {
		start = 0
	}
	if start >= len(ids) {
		return []model.Article{}, total, nil
	}
	end := start + pageSize
	if end > len(ids) {
		end = len(ids)
	}

	items := make([]model.Article, 0, end-start)
	for _, id := range ids[start:end] {
		items = append(items, s.articles[id])
	}
	return items, total, nil
}

// Update 更新已存在的文章，不存在时返回 service.ErrArticleNotFound。
func (s *MemoryArticleStore) Update(_ context.Context, a *model.Article) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.articles[a.ID]; !ok {
		return service.ErrArticleNotFound
	}
	s.articles[a.ID] = *a
	return nil
}

// Delete 删除文章，不存在时返回 service.ErrArticleNotFound。
func (s *MemoryArticleStore) Delete(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.articles[id]; !ok {
		return service.ErrArticleNotFound
	}
	delete(s.articles, id)
	return nil
}
