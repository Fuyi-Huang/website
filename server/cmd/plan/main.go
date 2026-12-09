package main

import (
	"context"
	"flag"
	"log"

	"github.com/gin-gonic/gin"

	"website/server/internal/plan/config"
	"website/server/internal/plan/repository"
	"website/server/internal/plan/router"
	"website/server/internal/plan/service"
	"website/server/pkg/httpserver"
	"website/server/pkg/ssoauth"
)

func main() {
	configPath := flag.String("config", "configs/plan.yaml", "YAML 配置文件路径")
	flag.Parse()

	ctx := context.Background()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("[MyPlanStep] 加载配置文件失败: %v", err)
	}
	log.Printf("[MyPlanStep] 已加载配置文件: %s (sso.mode=%s)", *configPath, cfg.SSO.Mode)

	gin.SetMode(cfg.Server.Mode)

	db, err := repository.InitMySQL(ctx, cfg)
	if err != nil {
		log.Fatalf("[MyPlanStep] 初始化 MySQL 失败: %v", err)
	}
	log.Printf("[MyPlanStep] MySQL (%s:%d/%s) 连接成功并已完成版本化迁移",
		cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	uploadSvc, err := service.NewUploadService(service.UploadConfig{
		BucketURL:  cfg.Upload.COS.BucketURL,
		CDNBaseURL: cfg.Upload.COS.CDNBaseURL,
		SecretID:   cfg.Upload.COS.SecretID,
		SecretKey:  cfg.Upload.COS.SecretKey,
		KeyPrefix:  cfg.Upload.COS.KeyPrefix,
		MaxBytes:   cfg.MaxUploadBytes(),
		Timeout:    cfg.UploadTimeout(),
	})
	if err != nil {
		log.Fatalf("[MyPlanStep] 初始化腾讯云 COS/CDN 上传服务失败: %v", err)
	}

	profileRepo := repository.NewProfileRepository(db, cfg.App.SeedDemoData)
	visitedRepo := repository.NewVisitedRepository(db)
	planRepo := repository.NewPlanRepository(db)
	travelSvc := service.NewTravelService(db, profileRepo, visitedRepo, planRepo)
	geocodeSvc := service.NewGeocodeService(cfg.TencentMap.Key, cfg.TencentMap.SK)
	authenticator := ssoauth.NewAuthenticator(cfg.SSOAuthConfig())

	engine := router.Setup(router.Dependencies{
		TravelSvc:      travelSvc,
		UploadSvc:      uploadSvc,
		GeocodeSvc:     geocodeSvc,
		Auth:           authenticator,
		CORSConfig:     cfg.CORSConfig(),
		MaxUploadBytes: cfg.MaxUploadBytes(),
	})

	log.Printf("[MyPlanStep] API 前缀 /api/my-plan-step (SSO: %s)", cfg.SSO.BaseURL)
	if err := httpserver.Run(engine, httpserver.Options{Name: "MyPlanStep", Addr: cfg.ListenAddr()}); err != nil {
		log.Printf("[MyPlanStep] 服务运行异常: %v", err)
	}
}
