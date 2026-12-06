package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"website/server/internal/sso/model"
	"website/server/internal/sso/service"
	"website/server/pkg/response"
)

const (
	ContextKeySession = "sso_session"
	ContextKeyUser    = "sso_user"
)

func RequireAuth(sessions *service.SessionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		sess, user, err := sessions.ValidateRequest(c.Request.Context(), c.Request)
		if err != nil {
			response.Abort(c, http.StatusUnauthorized, response.CodeUnauthorized, "请先登录")
			return
		}
		c.Set(ContextKeySession, sess)
		c.Set(ContextKeyUser, user)
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := MustUser(c)
		if user == nil || !user.HasRole("admin") {
			response.Abort(c, http.StatusForbidden, response.CodeForbidden, "需要管理员权限")
			return
		}
		c.Next()
	}
}

func MustUser(c *gin.Context) *model.User {
	v, ok := c.Get(ContextKeyUser)
	if !ok {
		return nil
	}
	u, _ := v.(*model.User)
	return u
}

func MustSession(c *gin.Context) *model.SessionData {
	v, ok := c.Get(ContextKeySession)
	if !ok {
		return nil
	}
	s, _ := v.(*model.SessionData)
	return s
}
