package service_test

import (
	"context"
	"errors"
	"testing"

	"gin-serve/internal/repository"
	"gin-serve/internal/service"
)

// TestArticleService_CRUD 用真实的内存实现验证 Service 的完整增删改查流程。
// 这里不 mock，直接注入 MemoryArticleStore，证明「依赖接口 → 可替换、可测试」。
func TestArticleService_CRUD(t *testing.T) {
	svc := service.NewArticleService(repository.NewMemoryArticleStore())
	ctx := context.Background()

	// Create
	a, err := svc.Create(ctx, "first", "body", "alice")
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if a.ID != 1 {
		t.Fatalf("Create: expected ID 1, got %d", a.ID)
	}
	if a.Title != "first" || a.Content != "body" || a.Author != "alice" {
		t.Fatalf("Create: unexpected article: %+v", a)
	}
	if a.CreatedAt.IsZero() {
		t.Fatal("Create: expected CreatedAt to be set")
	}

	// GetByID
	got, err := svc.GetByID(ctx, a.ID)
	if err != nil {
		t.Fatalf("GetByID: unexpected error: %v", err)
	}
	if got.Title != "first" {
		t.Fatalf("GetByID: expected title 'first', got %q", got.Title)
	}

	// GetByID not found
	if _, err := svc.GetByID(ctx, 999); !errors.Is(err, service.ErrArticleNotFound) {
		t.Fatalf("GetByID: expected ErrArticleNotFound, got %v", err)
	}

	// List
	items, total, err := svc.List(ctx, 1, 10)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("List: expected total 1 and len 1, got total %d len %d", total, len(items))
	}

	// Update
	updated, err := svc.Update(ctx, a.ID, "second", "new body", "bob")
	if err != nil {
		t.Fatalf("Update: unexpected error: %v", err)
	}
	if updated.Title != "second" || updated.Author != "bob" {
		t.Fatalf("Update: unexpected article: %+v", updated)
	}

	// Delete
	if err := svc.Delete(ctx, a.ID); err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
	if _, err := svc.GetByID(ctx, a.ID); !errors.Is(err, service.ErrArticleNotFound) {
		t.Fatalf("after Delete: expected ErrArticleNotFound, got %v", err)
	}
}

// TestArticleService_RejectsEmptyTitle 校验业务规则：title 为空时拒绝创建和更新。
func TestArticleService_RejectsEmptyTitle(t *testing.T) {
	svc := service.NewArticleService(repository.NewMemoryArticleStore())
	ctx := context.Background()

	if _, err := svc.Create(ctx, "", "body", "alice"); !errors.Is(err, service.ErrInvalidArticle) {
		t.Fatalf("Create: expected ErrInvalidArticle, got %v", err)
	}

	a, err := svc.Create(ctx, "t", "b", "a")
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if _, err := svc.Update(ctx, a.ID, "", "b", "a"); !errors.Is(err, service.ErrInvalidArticle) {
		t.Fatalf("Update: expected ErrInvalidArticle, got %v", err)
	}
}
