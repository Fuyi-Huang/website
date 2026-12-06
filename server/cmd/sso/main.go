package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"website/server/internal/sso/config"
	"website/server/internal/sso/handler"
	"website/server/internal/sso/notifier"
	"website/server/internal/sso/repository"
	"website/server/internal/sso/router"
	"website/server/internal/sso/service"
)

func main() {
	configPath := flag.String("config", "configs/sso.yaml", "path to YAML config file")
	flag.Parse()

	ctx := context.Background()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := repository.NewMySQL(ctx, cfg.MySQLDSN, cfg.AutoMigrate)
	if err != nil {
		log.Fatalf("init mysql: %v", err)
	}
	defer db.Close()

	redisStore, err := repository.NewRedisStore(
		ctx,
		cfg.RedisAddr,
		cfg.RedisPassword,
		cfg.RedisDB,
		cfg.OTPSecret,
		cfg.SessionIdleTTL,
		cfg.SessionAbsoluteTTL,
	)
	if err != nil {
		log.Fatalf("init redis: %v", err)
	}
	defer redisStore.Close()

	smsSender, emailSender, err := notifier.NewSenders(cfg)
	if err != nil {
		log.Fatalf("init notifier: %v", err)
	}

	userRepo := repository.NewUserRepo(db)
	credRepo := repository.NewWebAuthnRepo(db)
	auditRepo := repository.NewAuditRepo(db)

	redirectValidator := service.NewRedirectValidator(cfg)
	sessionSvc := service.NewSessionService(cfg, redisStore, userRepo, auditRepo)
	authSvc := service.NewAuthService(cfg, userRepo, redisStore, auditRepo, smsSender, emailSender)
	webAuthnSvc, err := service.NewWebAuthnService(cfg, userRepo, credRepo, redisStore, auditRepo)
	if err != nil {
		log.Fatalf("init webauthn: %v", err)
	}

	if err := authSvc.BootstrapAdmin(ctx); err != nil {
		log.Fatalf("bootstrap admin: %v", err)
	}

	engine, err := router.NewRouter(router.Dependencies{
		Config:   cfg,
		Sessions: sessionSvc,
		Redirect: redirectValidator,
		AuthH:    handler.NewAuthHandler(authSvc, sessionSvc, redirectValidator, userRepo, credRepo),
		PasskeyH: handler.NewPasskeyHandler(webAuthnSvc, sessionSvc, redirectValidator),
		AccountH: handler.NewAccountHandler(authSvc, sessionSvc, auditRepo),
		AdminH:   handler.NewAdminHandler(userRepo, auditRepo, sessionSvc),
		VerifyH:  handler.NewVerifyHandler(sessionSvc),
	})
	if err != nil {
		log.Fatalf("init router: %v", err)
	}

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("[SSO] Guard-Dog SSO listening on %s (base_url=%s, root_domain=%s, rp_id=%s)",
			cfg.ListenAddr, cfg.BaseURL, cfg.RootDomain, cfg.WebAuthnRPID)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("[SSO] shutting down Guard-Dog SSO...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("[SSO] server forced to shutdown: %v", err)
	}
}
