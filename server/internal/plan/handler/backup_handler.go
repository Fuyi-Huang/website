package handler

import (
	"github.com/gin-gonic/gin"

	"website/server/internal/plan/dto"
	"website/server/internal/plan/service"
	"website/server/pkg/response"
	"website/server/pkg/ssoauth"
)

type BackupHandler struct {
	svc *service.TravelService
}

func NewBackupHandler(svc *service.TravelService) *BackupHandler {
	return &BackupHandler{svc: svc}
}

func (h *BackupHandler) Export(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	payload, err := h.svc.ExportBackup(id.UserID, id.DisplayName())
	if err != nil {
		response.InternalError(c, "导出备份失败: "+err.Error())
		return
	}
	response.OK(c, payload)
}

func (h *BackupHandler) Import(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	var payload dto.BackupPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.BadRequest(c, "备份 JSON 格式不正确: "+err.Error())
		return
	}
	if err := h.svc.ImportBackup(id.UserID, payload); err != nil {
		response.InternalError(c, "导入备份失败: "+err.Error())
		return
	}
	restored, err := h.svc.ExportBackup(id.UserID, id.DisplayName())
	if err != nil {
		response.InternalError(c, "读取恢复后的数据失败: "+err.Error())
		return
	}
	response.OK(c, restored)
}

func (h *BackupHandler) ResetDemo(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	data, err := h.svc.ResetDemoData(id.UserID, id.DisplayName())
	if err != nil {
		response.InternalError(c, "重置示例数据失败: "+err.Error())
		return
	}
	response.OK(c, data)
}
