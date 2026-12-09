package router

import (
	"context"

	"github.com/gin-gonic/gin"

	"website/server/internal/portal/handler"
	"website/server/internal/portal/service"
	"website/server/pkg/httpserver"
	"website/server/pkg/security"
	"website/server/pkg/ssoauth"
)

type Dependencies struct {
	AppSvc      *service.AppService
	Auth        *ssoauth.Authenticator
	CORSConfig  security.CORSConfig
	AdminRole   string
	HealthCheck func(context.Context) error
}

func Setup(deps Dependencies) *gin.Engine {
	r := httpserver.NewEngine(httpserver.EngineOptions{
		Service:     "portal",
		CORS:        deps.CORSConfig,
		HealthCheck: deps.HealthCheck,
	})

	appH := handler.NewAppHandler(deps.AppSvc)

	api := r.Group("/api/portal")
	{
		api.GET("/apps", deps.Auth.OptionalAuth(), appH.ListVisible)

		authed := api.Group("", deps.Auth.RequireAuth())
		{
			authed.GET("/me", deps.Auth.MeHandler())

			admin := authed.Group("/admin", ssoauth.RequireRole(deps.AdminRole))
			{
				admin.GET("/apps", appH.ListAll)
				admin.POST("/apps", appH.Create)
				admin.PUT("/apps/sort", appH.UpdateSort)
				admin.PUT("/apps/:id", appH.Update)
				admin.PATCH("/apps/:id/status", appH.UpdateStatus)
				admin.DELETE("/apps/:id", appH.Delete)
			}
		}
	}

	return r
}
