package category

import (
	"context"
	"errors"
	"testing"

	"github.com/Rizz404/inventory-api/domain"
)

type fakeRepo struct {
	Repository
	parents map[string]*string // id -> parent id
	updated bool
}

func (f *fakeRepo) GetCategoryById(ctx context.Context, id string) (domain.Category, error) {
	p, ok := f.parents[id]
	if !ok {
		return domain.Category{}, domain.ErrNotFound("category")
	}
	return domain.Category{ID: id, ParentID: p}, nil
}

func (f *fakeRepo) CheckCategoryExist(ctx context.Context, id string) (bool, error) {
	_, ok := f.parents[id]
	return ok, nil
}

func (f *fakeRepo) UpdateCategory(ctx context.Context, id string, p *domain.UpdateCategoryPayload) (domain.Category, error) {
	f.updated = true
	return domain.Category{ID: id, ParentID: p.ParentID}, nil
}

func ptr(s string) *string { return &s }

func TestUpdateCategoryRejectsCycles(t *testing.T) {
	// * root <- child <- grandchild
	repo := &fakeRepo{parents: map[string]*string{"root": nil, "child": ptr("root"), "grandchild": ptr("child"), "other": nil}}
	svc := &Service{Repo: repo}
	ctx := context.Background()

	for _, parent := range []string{"root", "child", "grandchild"} {
		_, err := svc.UpdateCategory(ctx, "root", &domain.UpdateCategoryPayload{ParentID: ptr(parent)}, nil, "en-US")
		var appErr *domain.AppError
		if !errors.As(err, &appErr) || appErr.Code != 400 {
			t.Fatalf("parent %s: want 400, got %v", parent, err)
		}
	}
	if repo.updated {
		t.Fatal("cyclic update must not reach the repository")
	}

	if _, err := svc.UpdateCategory(ctx, "grandchild", &domain.UpdateCategoryPayload{ParentID: ptr("other")}, nil, "en-US"); err != nil {
		t.Fatalf("valid reparent: %v", err)
	}
	// * empty string clears the parent
	if _, err := svc.UpdateCategory(ctx, "child", &domain.UpdateCategoryPayload{ParentID: ptr("")}, nil, "en-US"); err != nil {
		t.Fatalf("clear parent: %v", err)
	}
}
