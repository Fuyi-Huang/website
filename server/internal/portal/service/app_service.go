package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"website/server/internal/portal/dto"
	"website/server/internal/portal/model"
)

var (
	ErrNotFound = errors.New("portal app not found")
	ErrConflict = errors.New("portal app code already exists")
)

// ValidationError 表示请求参数不合法，Message 可直接展示给管理员。
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func invalid(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

// AppRepository 是入口数据的持久化接口，生产实现见 repository.GormAppRepository。
type AppRepository interface {
	List(ctx context.Context) ([]model.PortalApp, error)
	Get(ctx context.Context, id uint64) (*model.PortalApp, error)
	Create(ctx context.Context, app *model.PortalApp) error
	Update(ctx context.Context, app *model.PortalApp) error
	UpdateStatus(ctx context.Context, id uint64, status string) error
	UpdateSort(ctx context.Context, items []dto.SortItem) error
	Delete(ctx context.Context, id uint64) error
}

// EntryPolicy 约束入口地址可指向的域名。
type EntryPolicy struct {
	RootDomain   string
	AllowedHosts []string
	AllowHTTP    bool
}

type AppService struct {
	repo   AppRepository
	policy EntryPolicy
}

func NewAppService(repo AppRepository, policy EntryPolicy) *AppService {
	policy.RootDomain = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(policy.RootDomain), "."))
	for i, h := range policy.AllowedHosts {
		policy.AllowedHosts[i] = strings.ToLower(strings.TrimSpace(h))
	}
	return &AppService{repo: repo, policy: policy}
}

// ListVisible 返回 roles 对应用户在首页可见的入口（已按 sort_order 排序）。
func (s *AppService) ListVisible(ctx context.Context, roles []string) ([]model.PortalApp, error) {
	all, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.PortalApp, 0, len(all))
	for i := range all {
		if all[i].VisibleTo(roles) {
			out = append(out, all[i])
		}
	}
	return out, nil
}

func (s *AppService) ListAll(ctx context.Context) ([]model.PortalApp, error) {
	return s.repo.List(ctx)
}

func (s *AppService) Create(ctx context.Context, req dto.UpsertAppRequest) (*model.PortalApp, error) {
	app, err := s.build(req)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, app); err != nil {
		return nil, err
	}
	return app, nil
}

func (s *AppService) Update(ctx context.Context, id uint64, req dto.UpsertAppRequest) (*model.PortalApp, error) {
	existing, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	app, err := s.build(req)
	if err != nil {
		return nil, err
	}
	app.ID = existing.ID
	app.CreatedAt = existing.CreatedAt
	if err := s.repo.Update(ctx, app); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, id)
}

func (s *AppService) UpdateStatus(ctx context.Context, id uint64, status string) (*model.PortalApp, error) {
	status = strings.TrimSpace(status)
	if !validStatus(status) {
		return nil, invalid("不支持的状态：%s", status)
	}
	if err := s.repo.UpdateStatus(ctx, id, status); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, id)
}

func (s *AppService) UpdateSort(ctx context.Context, items []dto.SortItem) ([]model.PortalApp, error) {
	if len(items) == 0 {
		return nil, invalid("排序列表不能为空")
	}
	if err := s.repo.UpdateSort(ctx, items); err != nil {
		return nil, err
	}
	return s.repo.List(ctx)
}

func (s *AppService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}

var (
	codePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}[a-z0-9]$`)
	iconPattern = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
	rolePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

	// 与 Nginx 目录约定、门户自身路由冲突的编码。
	reservedCodes = map[string]struct{}{
		"api": {}, "assets": {}, "admin": {}, "internal": {}, "healthz": {}, "login": {}, "static": {},
	}
)

func (s *AppService) build(req dto.UpsertAppRequest) (*model.PortalApp, error) {
	code := strings.ToLower(strings.TrimSpace(req.Code))
	if !codePattern.MatchString(code) {
		return nil, invalid("编码需为 2~64 位小写字母、数字或中划线，且以字母开头")
	}
	if _, ok := reservedCodes[code]; ok {
		return nil, invalid("编码 %s 为系统保留字", code)
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return nil, invalid("名称不能为空且不超过 64 个字符")
	}
	desc := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(desc) > 255 {
		return nil, invalid("描述不超过 255 个字符")
	}
	badge := strings.TrimSpace(req.Badge)
	if utf8.RuneCountInString(badge) > 16 {
		return nil, invalid("角标不超过 16 个字符")
	}

	icon := strings.TrimSpace(req.Icon)
	if icon == "" {
		icon = "app-window"
	}
	if !iconPattern.MatchString(icon) {
		return nil, invalid("图标需为 lucide 图标名（小写字母、数字、中划线）")
	}

	entry, err := s.checkEntryURL(req.EntryURL)
	if err != nil {
		return nil, err
	}
	cover := strings.TrimSpace(req.CoverURL)
	if cover != "" && !isRelativePath(cover) && !isHTTPSURL(cover) {
		return nil, invalid("封面地址需为 / 开头的相对路径或 https 地址")
	}

	openMode := strings.TrimSpace(req.OpenMode)
	if openMode == "" {
		openMode = model.OpenModeSelf
	}
	if openMode != model.OpenModeSelf && openMode != model.OpenModeBlank {
		return nil, invalid("打开方式仅支持 self 或 blank")
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = model.StatusOnline
	}
	if !validStatus(status) {
		return nil, invalid("不支持的状态：%s", status)
	}

	roles, err := normalizeRoles(req.VisibleRoles)
	if err != nil {
		return nil, err
	}

	return &model.PortalApp{
		Code:         code,
		Name:         name,
		Description:  desc,
		Icon:         icon,
		CoverURL:     cover,
		EntryURL:     entry,
		OpenMode:     openMode,
		Status:       status,
		VisibleRoles: roles,
		Badge:        badge,
		SortOrder:    req.SortOrder,
	}, nil
}

// checkEntryURL 防止门户成为开放跳转跳板：只允许站内相对路径或受信域名。
func (s *AppService) checkEntryURL(raw string) (string, error) {
	entry := strings.TrimSpace(raw)
	if entry == "" || len(entry) > 512 {
		return "", invalid("入口地址不能为空且不超过 512 个字符")
	}
	if isRelativePath(entry) {
		return entry, nil
	}
	u, err := url.Parse(entry)
	if err != nil || u.User != nil || u.Host == "" {
		return "", invalid("入口地址格式不正确")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && !(s.policy.AllowHTTP && scheme == "http") {
		return "", invalid("外部入口地址必须使用 https")
	}
	if !s.allowedHost(strings.ToLower(u.Hostname())) {
		return "", invalid("入口域名 %s 不在白名单内", u.Hostname())
	}
	return entry, nil
}

func (s *AppService) allowedHost(host string) bool {
	if s.policy.RootDomain != "" && (host == s.policy.RootDomain || strings.HasSuffix(host, "."+s.policy.RootDomain)) {
		return true
	}
	for _, h := range s.policy.AllowedHosts {
		if h == host {
			return true
		}
	}
	return false
}

func isRelativePath(p string) bool {
	return strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "//") && !strings.Contains(p, "\\")
}

func isHTTPSURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && strings.EqualFold(u.Scheme, "https") && u.Host != "" && u.User == nil
}

func validStatus(s string) bool {
	switch s {
	case model.StatusOnline, model.StatusMaintenance, model.StatusComingSoon, model.StatusOffline:
		return true
	}
	return false
}

func normalizeRoles(in []string) ([]string, error) {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, r := range in {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if !rolePattern.MatchString(r) {
			return nil, invalid("角色名 %q 不合法", r)
		}
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	sort.Strings(out)
	return out, nil
}
