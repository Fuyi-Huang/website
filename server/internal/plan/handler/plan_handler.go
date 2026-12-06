package handler

import (
	"errors"
	"io"

	"github.com/gin-gonic/gin"

	"website/server/internal/plan/dto"
	"website/server/internal/plan/service"
	"website/server/pkg/response"
	"website/server/pkg/ssoauth"
)

type PlanHandler struct {
	svc *service.TravelService
}

func NewPlanHandler(svc *service.TravelService) *PlanHandler {
	return &PlanHandler{svc: svc}
}

func (h *PlanHandler) List(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	status := c.Query("status")
	plans, err := h.svc.ListPlans(id.UserID, status)
	if err != nil {
		response.InternalError(c, "获取旅行计划失败: "+err.Error())
		return
	}
	response.OK(c, plans)
}

func (h *PlanHandler) Get(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	plan, err := h.svc.GetPlan(id.UserID, c.Param("id"))
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "旅行计划不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "获取旅行计划详情失败: "+err.Error())
		return
	}
	response.OK(c, plan)
}

func (h *PlanHandler) Create(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.UpsertPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	plan, err := h.svc.CreatePlan(id.UserID, req)
	if err != nil {
		response.InternalError(c, "创建旅行计划失败: "+err.Error())
		return
	}
	response.Created(c, plan)
}

func (h *PlanHandler) Update(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.UpsertPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	plan, err := h.svc.UpdatePlan(id.UserID, c.Param("id"), req)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "旅行计划不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "更新旅行计划失败: "+err.Error())
		return
	}
	response.OK(c, plan)
}

func (h *PlanHandler) UpdateStatus(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.UpdatePlanStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	plan, err := h.svc.UpdatePlanStatus(id.UserID, c.Param("id"), req.Status)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "旅行计划不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "切换计划阶段失败: "+err.Error())
		return
	}
	response.OK(c, plan)
}

func (h *PlanHandler) Delete(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	err := h.svc.DeletePlan(id.UserID, c.Param("id"))
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "旅行计划不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "删除旅行计划失败: "+err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *PlanHandler) ConvertToVisited(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.ConvertPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	place, err := h.svc.ConvertPlanToVisited(id.UserID, c.Param("id"), &req)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "旅行计划不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "转换打卡足迹失败: "+err.Error())
		return
	}
	response.Created(c, place)
}

func (h *PlanHandler) AddChecklistItem(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.AddChecklistItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	item, err := h.svc.AddChecklistItem(id.UserID, c.Param("id"), req)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "旅行计划不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "添加待办项失败: "+err.Error())
		return
	}
	response.Created(c, item)
}

func (h *PlanHandler) UpdateChecklistItem(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.UpdateChecklistItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	item, err := h.svc.UpdateChecklistItem(id.UserID, c.Param("id"), c.Param("itemId"), req)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "待办项不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "更新待办项失败: "+err.Error())
		return
	}
	response.OK(c, item)
}

func (h *PlanHandler) DeleteChecklistItem(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	err := h.svc.DeleteChecklistItem(id.UserID, c.Param("id"), c.Param("itemId"))
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "待办项不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "删除待办项失败: "+err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *PlanHandler) AddItineraryDay(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.AddItineraryDayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	day, err := h.svc.AddItineraryDay(id.UserID, c.Param("id"), req)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "旅行计划不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "新增行程失败: "+err.Error())
		return
	}
	response.Created(c, day)
}

func (h *PlanHandler) UpdateItineraryDay(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var req dto.UpdateItineraryDayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数校验失败: "+err.Error())
		return
	}
	day, err := h.svc.UpdateItineraryDay(id.UserID, c.Param("id"), c.Param("dayId"), req)
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "该日行程不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "更新行程失败: "+err.Error())
		return
	}
	response.OK(c, day)
}

func (h *PlanHandler) DeleteItineraryDay(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	err := h.svc.DeleteItineraryDay(id.UserID, c.Param("id"), c.Param("dayId"))
	if errors.Is(err, service.ErrNotFound) {
		response.NotFound(c, "该日行程不存在")
		return
	}
	if err != nil {
		response.InternalError(c, "删除行程失败: "+err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
