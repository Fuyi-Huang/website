package repository

import (
	"context"
	"sort"
	"sync"
	"time"

	"website/server/internal/portal/dto"
	"website/server/internal/portal/model"
	"website/server/internal/portal/service"
)

// MemoryAppRepository 是 service.AppRepository 的内存实现，仅用于单元测试。
type MemoryAppRepository struct {
	mu     sync.Mutex
	nextID uint64
	apps   map[uint64]model.PortalApp
}

var _ service.AppRepository = (*MemoryAppRepository)(nil)

func NewMemoryAppRepository(seed ...model.PortalApp) *MemoryAppRepository {
	r := &MemoryAppRepository{apps: make(map[uint64]model.PortalApp)}
	for _, a := range seed {
		a := a
		_ = r.Create(context.Background(), &a)
	}
	return r
}

func (r *MemoryAppRepository) List(context.Context) ([]model.PortalApp, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.PortalApp, 0, len(r.apps))
	for _, a := range r.apps {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (r *MemoryAppRepository) Get(_ context.Context, id uint64) (*model.PortalApp, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.apps[id]
	if !ok {
		return nil, service.ErrNotFound
	}
	return &a, nil
}

func (r *MemoryAppRepository) Create(_ context.Context, app *model.PortalApp) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.codeTaken(app.Code, 0) {
		return service.ErrConflict
	}
	r.nextID++
	app.ID = r.nextID
	app.CreatedAt = time.Now()
	app.UpdatedAt = app.CreatedAt
	r.apps[app.ID] = *app
	return nil
}

func (r *MemoryAppRepository) Update(_ context.Context, app *model.PortalApp) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.apps[app.ID]; !ok {
		return service.ErrNotFound
	}
	if r.codeTaken(app.Code, app.ID) {
		return service.ErrConflict
	}
	app.UpdatedAt = time.Now()
	r.apps[app.ID] = *app
	return nil
}

func (r *MemoryAppRepository) UpdateStatus(_ context.Context, id uint64, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.apps[id]
	if !ok {
		return service.ErrNotFound
	}
	a.Status = status
	r.apps[id] = a
	return nil
}

func (r *MemoryAppRepository) UpdateSort(_ context.Context, items []dto.SortItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range items {
		if a, ok := r.apps[it.ID]; ok {
			a.SortOrder = it.SortOrder
			r.apps[it.ID] = a
		}
	}
	return nil
}

func (r *MemoryAppRepository) Delete(_ context.Context, id uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.apps[id]; !ok {
		return service.ErrNotFound
	}
	delete(r.apps, id)
	return nil
}

func (r *MemoryAppRepository) codeTaken(code string, exceptID uint64) bool {
	for id, a := range r.apps {
		if a.Code == code && id != exceptID {
			return true
		}
	}
	return false
}
