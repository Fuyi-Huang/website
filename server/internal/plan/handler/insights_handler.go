package handler

import (
	"github.com/gin-gonic/gin"

	"website/server/internal/plan/service"
	"website/server/pkg/response"
	"website/server/pkg/ssoauth"
)

type InsightsHandler struct {
	svc *service.TravelService
}

func NewInsightsHandler(svc *service.TravelService) *InsightsHandler {
	return &InsightsHandler{svc: svc}
}

func (h *InsightsHandler) Get(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	data, err := h.svc.GetInsights(id.UserID, id.DisplayName())
	if err != nil {
		response.InternalError(c, "获取旅行报告失败: "+err.Error())
		return
	}
	response.OK(c, data)
}

func (h *InsightsHandler) Health(c *gin.Context) {
	if h.svc != nil {
		if err := h.svc.PingDB(); err != nil {
			response.InternalError(c, "database unavailable: "+err.Error())
			return
		}
	}
	response.OK(c, gin.H{"status": "ok", "service": "plan"})
}
