package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"website/server/internal/sso/config"
	"website/server/internal/sso/handler"
	"website/server/internal/sso/middleware"
	"website/server/internal/sso/service"
	"website/server/pkg/response"
	"website/server/pkg/security"
)

type Dependencies struct {
	Config   *config.Config
	Sessions *service.SessionService
	Redirect *service.RedirectValidator
	AuthH    *handler.AuthHandler
	PasskeyH *handler.PasskeyHandler
	AccountH *handler.AccountHandler
	AdminH   *handler.AdminHandler
	VerifyH  *handler.VerifyHandler
}

func NewRouter(deps Dependencies) (*gin.Engine, error) {
	if deps.Config.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(security.SecurityHeaders())
	r.Use(security.CORSAndCSRF(security.CORSConfig{
		RootDomain:        deps.Config.RootDomain,
		BaseURL:           deps.Config.BaseURL,
		AllowedOrigins:    deps.Config.AllowedOrigins,
		AllowHTTPOrigin:   deps.Config.AllowHTTPRedirect,
		APIPathPrefix:     "/api/",
		RequireCSRFHeader: true,
	}))

	r.GET("/healthz", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok", "service": "sso"})
	})

	// Internal auth verification endpoint (Nginx auth_request / API gateway / internal microservices)
	internal := r.Group("/internal", security.InternalOnly(deps.Config.InternalAuthToken))
	{
		internal.GET("/auth/verify", deps.VerifyH.Verify)
	}

	// Public auth endpoints
	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.GET("/check", deps.AuthH.CheckSession)
			auth.POST("/register", deps.AuthH.Register)
			auth.POST("/login/password", deps.AuthH.LoginPassword)
			auth.POST("/sms/send", deps.AuthH.SendSMS)
			auth.POST("/login/sms", deps.AuthH.LoginSMS)
			auth.POST("/email/send", deps.AuthH.SendEmail)
			auth.POST("/login/email", deps.AuthH.LoginEmail)
			auth.POST("/logout", deps.AuthH.Logout)

			auth.POST("/passkey/login/options", deps.PasskeyH.LoginOptions)
			auth.POST("/passkey/login/verify", deps.PasskeyH.LoginVerify)
		}

		api.POST("/account/password/reset", deps.AccountH.ResetPassword)

		// Authenticated user endpoints
		authed := api.Group("", middleware.RequireAuth(deps.Sessions))
		{
			authed.GET("/auth/me", deps.AuthH.Me)
			authed.GET("/auth/sessions", deps.AuthH.ListSessions)
			authed.DELETE("/auth/sessions/:sid", deps.AuthH.DeleteSession)
			authed.POST("/auth/logout-all", deps.AuthH.LogoutAll)

			authed.POST("/auth/passkey/register/options", deps.PasskeyH.RegisterOptions)
			authed.POST("/auth/passkey/register/verify", deps.PasskeyH.RegisterVerify)
			authed.GET("/auth/passkeys", deps.PasskeyH.List)
			authed.PATCH("/auth/passkeys/:id", deps.PasskeyH.Rename)
			authed.DELETE("/auth/passkeys/:id", deps.PasskeyH.Delete)

			authed.POST("/account/password/change", deps.AccountH.ChangePassword)
			authed.POST("/account/bind/phone", deps.AccountH.BindPhone)
			authed.POST("/account/bind/email", deps.AccountH.BindEmail)
			authed.GET("/account/audit-logs", deps.AccountH.ListAuditLogs)

			// Admin endpoints
			admin := authed.Group("/admin", middleware.RequireAdmin())
			{
				admin.GET("/users", deps.AdminH.ListUsers)
				admin.POST("/users", deps.AdminH.CreateUser)
				admin.PATCH("/users/:id/status", deps.AdminH.UpdateUserStatus)
				admin.GET("/audit-logs", deps.AdminH.ListAuditLogs)
			}
		}
	}

	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "接口不存在")
	})

	return r, nil
}
