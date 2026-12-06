package handler

import (
	"github.com/gin-gonic/gin"

	"website/server/internal/plan/dto"
	"website/server/internal/plan/service"
	"website/server/pkg/response"
	"website/server/pkg/ssoauth"
)

type ProfileHandler struct {
	svc *service.TravelService
}

func NewProfileHandler(svc *service.TravelService) *ProfileHandler {
	return &ProfileHandler{svc: svc}
}

func (h *ProfileHandler) Get(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	profile, err := h.svc.GetProfile(id.UserID, id.DisplayName())
	if err != nil {
		response.InternalError(c, "获取个人名片失败: "+err.Error())
		return
	}
	response.OK(c, profile)
}

func (h *ProfileHandler) Update(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	profile, err := h.svc.UpdateProfile(id.UserID, id.DisplayName(), req)
	if err != nil {
		response.InternalError(c, "更新个人名片失败: "+err.Error())
		return
	}
	response.OK(c, profile)
}
