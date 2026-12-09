package service_test

import (
	"context"
	"errors"
	"testing"

	"website/server/internal/portal/dto"
	"website/server/internal/portal/model"
	"website/server/internal/portal/repository"
	"website/server/internal/portal/service"
)

func newSvc(seed ...model.PortalApp) *service.AppService {
	return service.NewAppService(repository.NewMemoryAppRepository(seed...), service.EntryPolicy{
		RootDomain:   "xxx.com",
		AllowedHosts: []string{"partner.example.org"},
	})
}

func validReq() dto.UpsertAppRequest {
	return dto.UpsertAppRequest{Code: "my-plan-step", Name: "步履印记", EntryURL: "/my-plan-step/"}
}

func TestCreateDefaults(t *testing.T) {
	app, err := newSvc().Create(context.Background(), validReq())
	if err != nil {
		t.Fatal(err)
	}
	if app.Status != model.StatusOnline || app.OpenMode != model.OpenModeSelf || app.Icon != "app-window" {
		t.Fatalf("unexpected defaults: %+v", app)
	}
	if app.VisibleRoles == nil || len(app.VisibleRoles) != 0 {
		t.Fatalf("visibleRoles should be empty slice, got %#v", app.VisibleRoles)
	}
}

func TestEntryURLValidation(t *testing.T) {
	cases := map[string]bool{
		"/my-plan-step/":               true,
		"https://www.xxx.com/x/":       true,
		"https://xxx.com/":             true,
		"https://partner.example.org/": true,
		"//evil.com/":                  false,
		"/\\evil.com":                  false,
		"https://evil.com/":            false,
		"https://xxx.com.evil.com/":    false,
		"https://user@www.xxx.com/":    false,
		"http://www.xxx.com/":          false,
		"javascript:alert(1)":          false,
		"my-plan-step":                 false,
	}
	for entry, ok := range cases {
		req := validReq()
		req.EntryURL = entry
		_, err := newSvc().Create(context.Background(), req)
		var ve *service.ValidationError
		if ok && err != nil {
			t.Errorf("entry %q should be accepted, got %v", entry, err)
		}
		if !ok && !errors.As(err, &ve) {
			t.Errorf("entry %q should be rejected, got %v", entry, err)
		}
	}
}

func TestCodeValidation(t *testing.T) {
	for _, code := range []string{"", "A", "1abc", "admin", "api", "has_underscore", "trailing-"} {
		req := validReq()
		req.Code = code
		if _, err := newSvc().Create(context.Background(), req); err == nil {
			t.Errorf("code %q should be rejected", code)
		}
	}
}

func TestConflict(t *testing.T) {
	svc := newSvc()
	if _, err := svc.Create(context.Background(), validReq()); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(context.Background(), validReq()); !errors.Is(err, service.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestListVisibleByRoleAndStatus(t *testing.T) {
	svc := newSvc(
		model.PortalApp{Code: "public", Status: model.StatusOnline, SortOrder: 2},
		model.PortalApp{Code: "admin-only", Status: model.StatusOnline, VisibleRoles: []string{"admin"}, SortOrder: 1},
		model.PortalApp{Code: "maint", Status: model.StatusMaintenance, SortOrder: 3},
		model.PortalApp{Code: "hidden", Status: model.StatusOffline},
	)
	ctx := context.Background()

	anon, _ := svc.ListVisible(ctx, nil)
	if codes(anon) != "public,maint" {
		t.Fatalf("anonymous got %s", codes(anon))
	}
	admin, _ := svc.ListVisible(ctx, []string{"user", "admin"})
	if codes(admin) != "admin-only,public,maint" {
		t.Fatalf("admin got %s", codes(admin))
	}
	all, _ := svc.ListAll(ctx)
	if len(all) != 4 {
		t.Fatalf("ListAll should include offline apps, got %d", len(all))
	}
}

func TestUpdateSortAndStatus(t *testing.T) {
	svc := newSvc(model.PortalApp{Code: "a"}, model.PortalApp{Code: "b"})
	ctx := context.Background()
	apps, err := svc.UpdateSort(ctx, []dto.SortItem{{ID: 1, SortOrder: 20}, {ID: 2, SortOrder: 10}})
	if err != nil || codes(apps) != "b,a" {
		t.Fatalf("unexpected sort result %s err=%v", codes(apps), err)
	}
	if _, err := svc.UpdateStatus(ctx, 1, "bogus"); err == nil {
		t.Fatal("invalid status should be rejected")
	}
	if _, err := svc.UpdateStatus(ctx, 99, model.StatusOffline); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func codes(apps []model.PortalApp) string {
	s := ""
	for i, a := range apps {
		if i > 0 {
			s += ","
		}
		s += a.Code
	}
	return s
}
