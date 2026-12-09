package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"website/server/internal/portal/dto"
	"website/server/internal/portal/service"
	"website/server/pkg/response"
	"website/server/pkg/ssoauth"
)

type AppHandler struct {
	svc *service.AppService
}

func NewAppHandler(svc *service.AppService) *AppHandler {
	return &AppHandler{svc: svc}
}

// ListVisible 首页入口列表：匿名用户只能看到未限制角色的入口。
func (h *AppHandler) ListVisible(c *gin.Context) {
	var roles []string
	if id := ssoauth.MustIdentity(c); id != nil {
		roles = id.Roles
	}
	apps, err := h.svc.ListVisible(c.Request.Context(), roles)
	if err != nil {
		response.InternalError(c, "获取入口列表失败")
		return
	}
	response.OK(c, apps)
}

func (h *AppHandler) ListAll(c *gin.Context) {
	apps, err := h.svc.ListAll(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取入口列表失败")
		return
	}
	response.OK(c, apps)
}

func (h *AppHandler) Create(c *gin.Context) {
	var req dto.UpsertAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数不正确：编码、名称、入口地址为必填项")
		return
	}
	app, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Created(c, app)
}

func (h *AppHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpsertAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数不正确：编码、名称、入口地址为必填项")
		return
	}
	app, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, app)
}

func (h *AppHandler) UpdateStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "缺少 status 字段")
		return
	}
	app, err := h.svc.UpdateStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, app)
}

func (h *AppHandler) UpdateSort(c *gin.Context) {
	var req dto.UpdateSortRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "排序参数不正确")
		return
	}
	apps, err := h.svc.UpdateSort(c.Request.Context(), req.Items)
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, apps)
}

func (h *AppHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func parseID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.BadRequest(c, "无效的入口 ID")
		return 0, false
	}
	return id, true
}

func writeError(c *gin.Context, err error) {
	var ve *service.ValidationError
	switch {
	case errors.As(err, &ve):
		response.BadRequest(c, ve.Message)
	case errors.Is(err, service.ErrNotFound):
		response.NotFound(c, "入口不存在")
	case errors.Is(err, service.ErrConflict):
		response.Conflict(c, "入口编码已存在")
	default:
		response.InternalError(c, "操作失败")
	}
}
