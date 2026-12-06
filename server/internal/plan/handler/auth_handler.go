package handler

import (
	"github.com/gin-gonic/gin"

	"website/server/pkg/response"
	"website/server/pkg/ssoauth"
)

type AuthHandler struct {
	ssoBaseURL string
}

func NewAuthHandler(ssoBaseURL string) *AuthHandler {
	return &AuthHandler{ssoBaseURL: ssoBaseURL}
}

func (h *AuthHandler) Me(c *gin.Context) {
	id := ssoauth.MustIdentity(c)
	if id == nil {
		response.Unauthorized(c, "未登录")
		return
	}
	response.OK(c, gin.H{
		"userId":     id.UserID,
		"username":   id.Username,
		"nickname":   id.Nickname,
		"roles":      id.Roles,
		"authMethod": id.AuthMethod,
		"ssoBaseUrl": h.ssoBaseURL,
	})
}
