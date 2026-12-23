// qtcloud-meta provider：量潮元云的数据面服务。
//
// 定位：默认启动 HTTP 服务，提供只读端点（/healthz、/version、/me、
// /categories*、/ontology、/ontology/{slug}、/golden/{slug}*、/mapping/*、
// /quarantine*）与两条写面（POST /golden/{slug}、PUT /ontology/{slug}）；
// 子命令 process <slug> 串行消费 inbox 落地
// 主数据 + 配套本体 MVP，子命令 rebuild-index <slug> 离线重建倒排索引。
// 数据面是对象存储文件级接口，REST 是它们之上的读写口。
// 持久化只经 internal/store：file 给本地开发，oss 给生产（桶
// qtcloud-meta-provider，私有）。范畴对象启动时加载一次并缓存，
// 读失败拒绝启动，请求时不再回源对象存储。
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-meta-provider/internal/api"
	"github.com/quanttide/qtcloud-meta-provider/internal/config"
	"github.com/quanttide/qtcloud-meta-provider/internal/mdm"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
	"github.com/quanttide/qtcloud-meta-provider/internal/version"
)

// shutdownTimeout 优雅关闭上限，测试注入时长用，不真实等待。
var shutdownTimeout = 10 * time.Second

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "process":
			if len(os.Args) < 3 {
				fmt.Fprintln(os.Stderr, "process 需要实体 slug（例如 process category）")
				os.Exit(2)
			}
			if err := runProcess(os.Args[2]); err != nil {
				slog.Error("process 失败", "slug", os.Args[2], "err", err)
				os.Exit(1)
			}
			return
		case "rebuild-index":
			if len(os.Args) < 3 {
				fmt.Fprintln(os.Stderr, "rebuild-index 需要实体 slug（例如 rebuild-index category）")
				os.Exit(2)
			}
			if err := runRebuildIndex(os.Args[2]); err != nil {
				slog.Error("rebuild-index 失败", "slug", os.Args[2], "err", err)
				os.Exit(1)
			}
			return
		default:
			fmt.Fprintf(os.Stderr, "未知子命令：%s（可用：process <slug> / rebuild-index <slug>；不带子命令启动 HTTP 服务）\n", os.Args[1])
			os.Exit(2)
		}
	}
	runServer()
}

func loadConfigAndLogger() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("配置不合法，拒绝启动：%w", err)
	}
	setupLogger(cfg.LogLevel, cfg.LogFormat)
	return cfg, nil
}

func newMainStore(cfg *config.Config) (store.Store, error) {
	st, err := store.New(store.Config{Driver: cfg.StoreDriver, Path: cfg.StorePath, Key: cfg.StoreKey})
	if err != nil {
		return nil, fmt.Errorf("初始化存储失败：%w", err)
	}
	return st, nil
}

// runProcess 一次串行消费 inbox/*.json；本体或索引无效时停止消费、不动 inbox。
func runProcess(slug string) error {
	cfg, err := loadConfigAndLogger()
	if err != nil {
		return err
	}
	st, err := newMainStore(cfg)
	if err != nil {
		return err
	}
	p := mdm.NewProcessor(st, mdm.LayoutFromConfig(cfg))
	res, err := p.Process(slug)
	if err != nil {
		return err
	}
	slog.Info("process 完成",
		"version", version.Version,
		"slug", slug,
		"store", cfg.StoreDriver,
		"processed", res.Processed,
		"created", res.Created,
		"merged", res.Merged,
		"quarantined", res.Quarantined,
	)
	return nil
}

// runRebuildIndex 离线扫描某 slug 的 golden/{slug}/*.json 重建 index.json。
func runRebuildIndex(slug string) error {
	cfg, err := loadConfigAndLogger()
	if err != nil {
		return err
	}
	st, err := newMainStore(cfg)
	if err != nil {
		return err
	}
	layout := mdm.LayoutFromConfig(cfg)
	p := mdm.NewProcessor(st, layout)
	n, err := p.RebuildIndex(slug)
	if err != nil {
		return err
	}
	slog.Info("rebuild-index 完成", "version", version.Version, "slug", slug,
		"golden_records", n, "index_key", layout.IndexKey(slug))
	return nil
}

func runServer() {
	cfg, err := loadConfigAndLogger()
	if err != nil {
		slog.Error("启动失败", "err", err)
		os.Exit(1)
	}

	catsStore, err := store.New(store.Config{Driver: cfg.StoreDriver, Path: cfg.StorePath, Key: cfg.CategoriesKey})
	if err != nil {
		slog.Error("初始化范畴存储失败，拒绝启动", "err", err)
		os.Exit(1)
	}
	cats, err := api.LoadCategories(catsStore)
	if err != nil {
		slog.Error("加载范畴数据失败，拒绝启动", "err", err)
		os.Exit(1)
	}
	if cats == nil || !cats.Found() {
		slog.Warn("范畴对象尚未上传，/categories 将返回 404", "key", cfg.CategoriesKey)
	} else {
		slog.Info("范畴数据已加载", "key", cfg.CategoriesKey)
	}

	dataStore, err := newMainStore(cfg)
	if err != nil {
		slog.Error("初始化主数据存储失败，拒绝启动", "err", err)
		os.Exit(1)
	}
	dataHandler := api.NewDataHandler(dataStore, mdm.LayoutFromConfig(cfg))

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.WithCORS(api.Router(newIdentityClient(cfg), cats, dataHandler)),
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
		"categories_key", cfg.CategoriesKey,
		"inbox_prefix", cfg.InboxPrefix,
		"auth", cfg.AuthBase(),
	)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("服务退出", "err", err)
		os.Exit(1)
	}
}

// newIdentityClient 身份云调用端：toolkit 默认端超时 5 秒，容器冷启动时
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
