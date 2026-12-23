// qtcloud-meta provider：量潮元云的服务骨架与身份回查。
//
// 定位：本版只交付 config / store / 日志 / 优雅关闭与三个端点
// （/healthz、/version、/me）。元云的数据面（范畴与范式）留到下一版。
// 持久化只经 internal/store：file 给本地开发，oss 给生产（桶
// qtcloud-meta-provider，私有）。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-meta-provider/internal/api"
	"github.com/quanttide/qtcloud-meta-provider/internal/config"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
	"github.com/quanttide/qtcloud-meta-provider/internal/version"
)

// shutdownTimeout 优雅关闭上限，测试注入时长用，不真实等待。
var shutdownTimeout = 10 * time.Second

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("配置不合法，拒绝启动", "err", err)
		os.Exit(1)
	}

	setupLogger(cfg.LogLevel, cfg.LogFormat)

	st, err := store.New(store.Config{Driver: cfg.StoreDriver, Path: cfg.StorePath, Key: cfg.StoreKey})
	if err != nil {
		slog.Error("初始化存储失败，拒绝启动", "err", err)
		os.Exit(1)
	}
	_ = st // 本版还没有数据面读写；存储装配在此，下一版接上范畴与范式

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.Router(newIdentityClient(cfg)),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		slog.Info("收到退出信号，开始优雅关闭")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			slog.Error("优雅关闭失败", "err", err)
		}
	}()

	slog.Info("qtcloud-meta-provider 启动",
		"version", version.Version,
		"addr", cfg.Addr,
		"store", cfg.StoreDriver,
		"auth", cfg.AuthBase(),
	)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("服务退出", "err", err)
		os.Exit(1)
	}
}

// newIdentityClient 身份云客户端：toolkit 默认客户端超时 5 秒，容器冷启动时
// 首次 TLS 握手到身份云就可能吃掉它（冷启动后第一个 /me 给 502）。
// 放到 15 秒留余量；暖机后的请求仍在毫秒级。
func newIdentityClient(cfg *config.Config) *identity.Client {
	auth := identity.New(cfg.AuthBase())
	auth.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	return auth
}

func setupLogger(levelName, format string) {
	var level slog.Level
	switch levelName {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}

	var h slog.Handler
	if format == "json" {
		h = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		h = slog.NewTextHandler(os.Stdout, opts)
	}
	slog.SetDefault(slog.New(h))
}
