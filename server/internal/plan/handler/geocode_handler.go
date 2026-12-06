package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"website/server/internal/plan/service"
	"website/server/pkg/response"
)

type GeocodeHandler struct {
	svc *service.GeocodeService
}

func NewGeocodeHandler(svc *service.GeocodeService) *GeocodeHandler {
	return &GeocodeHandler{svc: svc}
}

func (h *GeocodeHandler) Search(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		response.BadRequest(c, "请输入要查询的城市或地点名称（参数 q）")
		return
	}

	result, err := h.svc.Search(c.Request.Context(), q)
	if err != nil {
		response.InternalError(c, "地理编码查询失败: "+err.Error())
		return
	}

	response.OK(c, result)
}
