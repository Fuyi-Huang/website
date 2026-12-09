package router

import (
	"context"

	"github.com/gin-gonic/gin"

	"website/server/internal/plan/handler"
	"website/server/internal/plan/service"
	"website/server/pkg/httpserver"
	"website/server/pkg/security"
	"website/server/pkg/ssoauth"
)

type Dependencies struct {
	TravelSvc      *service.TravelService
	UploadSvc      *service.UploadService
	GeocodeSvc     *service.GeocodeService
	Auth           *ssoauth.Authenticator
	CORSConfig     security.CORSConfig
	MaxUploadBytes int64
}

func Setup(deps Dependencies) *gin.Engine {
	r := httpserver.NewEngine(httpserver.EngineOptions{
		Service:            "plan",
		CORS:               deps.CORSConfig,
		MaxMultipartMemory: deps.MaxUploadBytes,
		HealthCheck: func(context.Context) error {
			if deps.TravelSvc == nil {
				return nil
			}
			return deps.TravelSvc.PingDB()
		},
	})

	profileH := handler.NewProfileHandler(deps.TravelSvc)
	visitedH := handler.NewVisitedHandler(deps.TravelSvc)
	planH := handler.NewPlanHandler(deps.TravelSvc)
	insightsH := handler.NewInsightsHandler(deps.TravelSvc)
	backupH := handler.NewBackupHandler(deps.TravelSvc)
	uploadH := handler.NewUploadHandler(deps.UploadSvc)
	geocodeH := handler.NewGeocodeHandler(deps.GeocodeSvc)

	api := r.Group("/api/my-plan-step")
	{
		// Public endpoints (health probe)
		api.GET("/health", insightsH.Health)

		// Protected business endpoints requiring Guard-Dog SSO authentication
		authed := api.Group("", deps.Auth.RequireAuth())
		{
			// Current SSO identity
			authed.GET("/me", deps.Auth.MeHandler())
			authed.GET("/geocode", geocodeH.Search)

			// 个人名片
			authed.GET("/profile", profileH.Get)
			authed.PUT("/profile", profileH.Update)

			// 已打卡足迹
			authed.GET("/visited", visitedH.List)
			authed.GET("/visited/:id", visitedH.Get)
			authed.POST("/visited", visitedH.Create)
			authed.PUT("/visited/:id", visitedH.Update)
			authed.DELETE("/visited/:id", visitedH.Delete)

			// 旅行计划及子资源
			authed.GET("/plans", planH.List)
			authed.GET("/plans/:id", planH.Get)
			authed.POST("/plans", planH.Create)
			authed.PUT("/plans/:id", planH.Update)
			authed.PATCH("/plans/:id/status", planH.UpdateStatus)
			authed.DELETE("/plans/:id", planH.Delete)
			authed.POST("/plans/:id/convert-to-visited", planH.ConvertToVisited)

			authed.POST("/plans/:id/checklist", planH.AddChecklistItem)
			authed.PATCH("/plans/:id/checklist/:itemId", planH.UpdateChecklistItem)
			authed.DELETE("/plans/:id/checklist/:itemId", planH.DeleteChecklistItem)

			authed.POST("/plans/:id/itinerary", planH.AddItineraryDay)
			authed.PUT("/plans/:id/itinerary/:dayId", planH.UpdateItineraryDay)
			authed.DELETE("/plans/:id/itinerary/:dayId", planH.DeleteItineraryDay)

			// 旅行报告
			authed.GET("/insights", insightsH.Get)

			// 封面图上传
			authed.POST("/uploads/cover", uploadH.UploadCover)

			// 数据备份与重置（按当前登录用户隔离）
			authed.GET("/backup/export", backupH.Export)
			authed.POST("/backup/import", backupH.Import)
			authed.POST("/backup/reset-demo", backupH.ResetDemo)
		}
	}

	return r
}
