package apicontract

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDiff(t *testing.T) {
	routes := gin.RoutesInfo{
		{Method: "GET", Path: "/api/demo/items"},
		{Method: "PUT", Path: "/api/demo/items/:id"},
		{Method: "DELETE", Path: "/api/demo/items/:id"},
		{Method: "GET", Path: "/healthz"},
	}
	spec := []byte(`
paths:
  /api/demo/items:
    get: {}
  /api/demo/items/{id}:
    parameters: []
    put: {}
    patch: {}
`)
	undocumented, unimplemented, err := Diff(routes, spec, "/api/demo/")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(undocumented, ",") != "DELETE /api/demo/items/{id}" {
		t.Fatalf("undocumented = %v", undocumented)
	}
	if strings.Join(unimplemented, ",") != "PATCH /api/demo/items/{id}" {
		t.Fatalf("unimplemented = %v", unimplemented)
	}
}
