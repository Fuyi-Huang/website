package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"website/server/internal/plan/handler"
	"website/server/internal/plan/service"
	"website/server/pkg/response"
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
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(security.SecurityHeaders())
	r.Use(security.CORSAndCSRF(deps.CORSConfig))
	r.MaxMultipartMemory = deps.MaxUploadBytes

	authH := handler.NewAuthHandler(deps.Auth.SSOBaseURL())
	profileH := handler.NewProfileHandler(deps.TravelSvc)
	visitedH := handler.NewVisitedHandler(deps.TravelSvc)
	planH := handler.NewPlanHandler(deps.TravelSvc)
	insightsH := handler.NewInsightsHandler(deps.TravelSvc)
	backupH := handler.NewBackupHandler(deps.TravelSvc)
	uploadH := handler.NewUploadHandler(deps.UploadSvc)
	geocodeH := handler.NewGeocodeHandler(deps.GeocodeSvc)

	// Unified health check endpoint
	r.GET("/healthz", insightsH.Health)

	api := r.Group("/api/my-plan-step")
	{
		// Public endpoints (health probe & uploaded cover images)
		api.GET("/health", insightsH.Health)
		api.GET("/uploads/:filename", uploadH.ServeFile)

		// Protected business endpoints requiring Guard-Dog SSO authentication
		authed := api.Group("", deps.Auth.RequireAuth())
		{
			// Current SSO identity
			authed.GET("/me", authH.Me)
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

	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "接口不存在")
	})

	return r
}
