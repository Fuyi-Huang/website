// Package apicontract 校验 Gin 路由与 OpenAPI 契约是否一致，防止接口改动后忘记同步文档和前端类型。
//
// 在每个服务的 router 测试中调用：
//
//	func TestRoutesMatchOpenAPI(t *testing.T) {
//		apicontract.AssertMatches(t, Setup(deps), openapi.Portal, "/api/portal/")
//	}
package apicontract

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

var ginParam = regexp.MustCompile(`[:*]([A-Za-z0-9_]+)`)

// Diff 返回 Gin 中存在但契约未声明的路由（undocumented），以及契约声明但未注册的路由（unimplemented）。
// 只比较以 prefix 开头的路径，格式为 "METHOD /path/{param}"。
func Diff(routes gin.RoutesInfo, spec []byte, prefix string) (undocumented, unimplemented []string, err error) {
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		return nil, nil, fmt.Errorf("parse openapi spec: %w", err)
	}

	specOps := map[string]struct{}{}
	for path, item := range doc.Paths {
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		for method := range item {
			m := strings.ToUpper(method)
			if isHTTPMethod(m) {
				specOps[m+" "+path] = struct{}{}
			}
		}
	}

	routerOps := map[string]struct{}{}
	for _, r := range routes {
		if !strings.HasPrefix(r.Path, prefix) {
			continue
		}
		routerOps[r.Method+" "+ginParam.ReplaceAllString(r.Path, "{$1}")] = struct{}{}
	}

	for op := range routerOps {
		if _, ok := specOps[op]; !ok {
			undocumented = append(undocumented, op)
		}
	}
	for op := range specOps {
		if _, ok := routerOps[op]; !ok {
			unimplemented = append(unimplemented, op)
		}
	}
	sort.Strings(undocumented)
	sort.Strings(unimplemented)
	return undocumented, unimplemented, nil
}

// AssertMatches 在测试中断言路由与契约完全一致。
func AssertMatches(t testing.TB, engine *gin.Engine, spec []byte, prefix string) {
	t.Helper()
	routes := engine.Routes()
	undocumented, unimplemented, err := Diff(routes, spec, prefix)
	if err != nil {
		t.Fatal(err)
	}
	matched := 0
	for _, r := range routes {
		if strings.HasPrefix(r.Path, prefix) {
			matched++
		}
	}
	if matched == 0 {
		t.Fatalf("no Gin routes registered under %q, check the prefix", prefix)
	}
	for _, op := range undocumented {
		t.Errorf("route %s is not declared in OpenAPI spec", op)
	}
	for _, op := range unimplemented {
		t.Errorf("OpenAPI operation %s has no Gin route", op)
	}
}

func isHTTPMethod(m string) bool {
	switch m {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}
