// Package httpserver 提供所有后端服务共用的 Gin 引擎初始化与优雅启停。
//
// 典型用法（cmd/<service>/main.go）：
//
//	engine := httpserver.NewEngine(httpserver.EngineOptions{Service: "portal", CORS: cfg.CORSConfig()})
//	router.Register(engine, deps)
//	httpserver.Run(engine, httpserver.Options{Name: "portal", Addr: ":8082"})
package httpserver

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"website/server/pkg/response"
	"website/server/pkg/security"
)

// EngineOptions 控制 NewEngine 默认挂载的中间件与端点。
type EngineOptions struct {
	// Service 写入 /healthz 响应体，便于网关区分实例。
	Service string
	// CORS 为跨子域 CORS + CSRF 防护配置，所有对外服务必须设置。
	CORS security.CORSConfig
	// MaxMultipartMemory 限制 multipart 表单内存占用（字节），0 使用 Gin 默认值。
	MaxMultipartMemory int64
	// HealthCheck 可选的依赖探活（如 DB Ping），返回 error 时 /healthz 返回 500。
	HealthCheck func(ctx context.Context) error
}

// NewEngine 创建带统一中间件的 Gin 引擎：
// Logger、Recovery、SecurityHeaders、CORSAndCSRF、GET /healthz 以及统一 404 响应。
func NewEngine(opts EngineOptions) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(security.SecurityHeaders())
	r.Use(security.CORSAndCSRF(opts.CORS))
	if opts.MaxMultipartMemory > 0 {
		r.MaxMultipartMemory = opts.MaxMultipartMemory
	}

	r.GET("/healthz", func(c *gin.Context) {
		if opts.HealthCheck != nil {
			if err := opts.HealthCheck(c.Request.Context()); err != nil {
				response.InternalError(c, "dependency unavailable: "+err.Error())
				return
			}
		}
		response.OK(c, gin.H{"status": "ok", "service": opts.Service})
	})

	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "接口不存在")
	})
	return r
}

// Options 为 HTTP Server 参数，未设置的超时使用默认值。
type Options struct {
	Name            string
	Addr            string
	ReadTimeout     time.Duration // 默认 30s
	WriteTimeout    time.Duration // 默认 30s
	IdleTimeout     time.Duration // 默认 60s
	ShutdownTimeout time.Duration // 默认 10s
}

// Run 启动 HTTP 服务并阻塞，收到 SIGINT / SIGTERM 后优雅关闭。
// 监听失败时返回 error；正常关闭返回 nil，调用方随后释放 DB 等资源。
func Run(handler http.Handler, opts Options) error {
	srv := &http.Server{
		Addr:              opts.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       orDefault(opts.ReadTimeout, 30*time.Second),
		WriteTimeout:      orDefault(opts.WriteTimeout, 30*time.Second),
		IdleTimeout:       orDefault(opts.IdleTimeout, 60*time.Second),
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("[%s] listening on %s", opts.Name, opts.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case err := <-errCh:
		return err
	case <-stop:
	}

	log.Printf("[%s] shutting down...", opts.Name)
	ctx, cancel := context.WithTimeout(context.Background(), orDefault(opts.ShutdownTimeout, 10*time.Second))
	defer cancel()
	return srv.Shutdown(ctx)
}

func orDefault(v, fallback time.Duration) time.Duration {
	if v <= 0 {
		return fallback
	}
	return v
}
