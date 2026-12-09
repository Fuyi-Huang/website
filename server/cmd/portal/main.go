package main

import (
	"context"
	"flag"
	"log"

	"github.com/gin-gonic/gin"

	"website/server/internal/portal/config"
	"website/server/internal/portal/repository"
	"website/server/internal/portal/router"
	"website/server/internal/portal/service"
	"website/server/pkg/httpserver"
	"website/server/pkg/ssoauth"
)

func main() {
	configPath := flag.String("config", "configs/portal.yaml", "YAML 配置文件路径")
	flag.Parse()

	ctx := context.Background()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("[Portal] 加载配置文件失败: %v", err)
	}
	gin.SetMode(cfg.Server.Mode)

	db, err := repository.InitMySQL(ctx, cfg)
	if err != nil {
		log.Fatalf("[Portal] 初始化 MySQL 失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("[Portal] 获取数据库连接失败: %v", err)
	}
	defer sqlDB.Close()

	appSvc := service.NewAppService(repository.NewAppRepository(db), service.EntryPolicy{
		RootDomain:   cfg.Security.RootDomain,
		AllowedHosts: cfg.Portal.AllowedEntryHosts,
		AllowHTTP:    !cfg.IsRelease(),
	})

	engine := router.Setup(router.Dependencies{
		AppSvc:      appSvc,
		Auth:        ssoauth.NewAuthenticator(cfg.SSO.ToConfig()),
		CORSConfig:  cfg.Security.CORS(cfg.IsRelease()),
		AdminRole:   cfg.Portal.AdminRole,
		HealthCheck: sqlDB.PingContext,
	})

	log.Printf("[Portal] API 前缀 /api/portal (sso.mode=%s, admin_role=%s)", cfg.SSO.Mode, cfg.Portal.AdminRole)
	if err := httpserver.Run(engine, httpserver.Options{Name: "Portal", Addr: cfg.ListenAddr()}); err != nil {
		log.Printf("[Portal] 服务运行异常: %v", err)
	}
}
