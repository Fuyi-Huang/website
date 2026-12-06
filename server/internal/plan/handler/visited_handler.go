package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"website/server/internal/plan/dto"
	"website/server/internal/plan/service"
	"website/server/pkg/response"
	"website/server/pkg/ssoauth"
)

type VisitedHandler struct {
	svc *service.TravelService
}

func NewVisitedHandler(svc *service.TravelService) *VisitedHandler {
	return &VisitedHandler{svc: svc}
}

func (h *VisitedHandler) List(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	continent := c.Query("continent")
	keyword := c.Query("q")
	places, err := h.svc.ListVisited(id.UserID, continent, keyword)
	if err != nil {
		response.InternalError(c, "获取足迹列表失败: "+err.Error())
		return
	}
	response.OK(c, places)
}

func (h *VisitedHandler) Get(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	place, err := h.svc.GetVisited(id.UserID, c.Param("id"))
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "足迹记录不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "获取足迹详情失败: "+err.Error())
		return
	}
	response.OK(c, place)
}

func (h *VisitedHandler) Create(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.UpsertVisitedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	place, err := h.svc.CreateVisited(id.UserID, req)
	if err != nil {
		response.InternalError(c, "创建足迹失败: "+err.Error())
		return
	}
	response.Created(c, place)
}

func (h *VisitedHandler) Update(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.UpsertVisitedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	place, err := h.svc.UpdateVisited(id.UserID, c.Param("id"), req)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "足迹记录不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "更新足迹失败: "+err.Error())
		return
	}
	response.OK(c, place)
}

func (h *VisitedHandler) Delete(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	err := h.svc.DeleteVisited(id.UserID, c.Param("id"))
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "足迹记录不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "删除足迹失败: "+err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
