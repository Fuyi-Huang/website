package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"website/server/internal/plan/service"
	"website/server/pkg/response"
)

type UploadHandler struct {
	svc *service.UploadService
}

func NewUploadHandler(svc *service.UploadService) *UploadHandler {
	return &UploadHandler{svc: svc}
}

func (h *UploadHandler) UploadCover(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择要上传的图片文件（字段名 file）")
		return
	}

	url, err := h.svc.SaveCover(c.Request.Context(), file)
	if errors.Is(err, service.ErrFileTooLarge) {
		response.Fail(c, http.StatusRequestEntityTooLarge, response.CodeUploadInvalid, "图片体积超过限制")
		return
	}
	if errors.Is(err, service.ErrUnsupportedType) {
		response.Fail(c, http.StatusBadRequest, response.CodeUploadInvalid, "仅支持 JPG、PNG、WebP、GIF 格式图片")
		return
	}
	if err != nil {
		response.InternalError(c, "上传封面图到腾讯云 CDN 失败: "+err.Error())
		return
	}

	response.Created(c, gin.H{"url": url})
}
