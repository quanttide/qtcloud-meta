// qtcloud-meta provider：量潮元云的数据面服务。
//
// 定位：默认启动 HTTP 服务，提供只读端点（/healthz、/version、/me、
// /categories*、/domains、/domains/{domain}/ontology*、/domains/{domain}/golden*、
// /domains/{domain}/mapping/*、/domains/{domain}/quarantine*）与两条写面
// （POST /domains/{domain}/golden/{slug}、PUT /domains/{domain}/ontology/{slug}）；
// 子命令 process <domain> <slug> 串行消费 inbox 落地主数据 + 配套本体，
// rebuild-index <domain> <slug> 离线重建倒排索引，
// migrate-domain --domain <d> --slugs <slug,slug> [--sources <sys,sys>] 把根下旧对象
// 搬进域段并重建索引。
// 数据面是对象存储文件级接口，REST 是它们之上的读写口。
// 持久化只经 internal/store：file 给本地开发，oss 给生产（桶
// qtcloud-meta-provider，私有）。范畴对象启动时加载一次并缓存，
// 读失败拒绝启动，请求时不再回源对象存储。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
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
			if len(os.Args) != 4 {
				fmt.Fprintln(os.Stderr, "process 需要 domain 与 slug（例如 process meta category）")
				os.Exit(2)
			}
			if err := runProcess(os.Args[2], os.Args[3]); err != nil {
				slog.Error("process 失败", "domain", os.Args[2], "slug", os.Args[3], "err", err)
				os.Exit(1)
			}
			return
		case "rebuild-index":
			if len(os.Args) != 4 {
				fmt.Fprintln(os.Stderr, "rebuild-index 需要 domain 与 slug（例如 rebuild-index meta category）")
				os.Exit(2)
			}
			if err := runRebuildIndex(os.Args[2], os.Args[3]); err != nil {
				slog.Error("rebuild-index 失败", "domain", os.Args[2], "slug", os.Args[3], "err", err)
				os.Exit(1)
			}
			return
		case "migrate-domain":
			domain, slugs, sources, err := parseMigrateArgs(os.Args[2:])
			if err != nil {
				fmt.Fprintf(os.Stderr, "migrate-domain 参数错误：%v\n"+
					"用法：migrate-domain --domain <d> --slugs <slug,slug> [--sources <source_sys,source_sys>]\n", err)
				os.Exit(2)
			}
			if err := runMigrateDomain(domain, slugs, sources); err != nil {
				slog.Error("migrate-domain 失败", "domain", domain, "err", err)
				os.Exit(1)
			}
			return
		default:
			fmt.Fprintf(os.Stderr, "未知子命令：%s（可用：process <domain> <slug> / rebuild-index <domain> <slug> / migrate-domain --domain <d> --slugs <slug,slug> [--sources <sys,sys>]；不带子命令启动 HTTP 服务）\n", os.Args[1])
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
func runProcess(domain, slug string) error {
	cfg, err := loadConfigAndLogger()
	if err != nil {
		return err
	}
	st, err := newMainStore(cfg)
	if err != nil {
		return err
	}
	p := mdm.NewProcessor(st, mdm.LayoutFromConfig(cfg))
	res, err := p.Process(domain, slug)
	if err != nil {
		return err
	}
	slog.Info("process 完成",
		"version", version.Version,
		"domain", domain,
		"slug", slug,
		"store", cfg.StoreDriver,
		"processed", res.Processed,
		"created", res.Created,
		"merged", res.Merged,
		"quarantined", res.Quarantined,
	)
	return nil
}

// runRebuildIndex 离线扫描某域某 slug 的 {domain}/golden/{slug}/*.json 重建 index.json。
func runRebuildIndex(domain, slug string) error {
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
	n, err := p.RebuildIndex(domain, slug)
	if err != nil {
		return err
	}
	slog.Info("rebuild-index 完成", "version", version.Version, "domain", domain, "slug", slug,
		"golden_records", n, "index_key", layout.IndexKey(domain, slug))
	return nil
}

// parseMigrateArgs 解析 migrate-domain 参数：--domain 必填、--slugs 逗号分隔必填、
// --sources 逗号分隔可选；不认位置参数。
func parseMigrateArgs(args []string) (domain string, slugs, sources []string, err error) {
	fs := flag.NewFlagSet("migrate-domain", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	d := fs.String("domain", "", "目标域")
	sl := fs.String("slugs", "", "逗号分隔的本体 slug 列表")
	src := fs.String("sources", "", "逗号分隔的 source_sys 列表（可选）")
	if err := fs.Parse(args); err != nil {
		return "", nil, nil, err
	}
	if fs.NArg() > 0 {
		return "", nil, nil, fmt.Errorf("不认位置参数：%v", fs.Args())
	}
	domain = strings.TrimSpace(*d)
	if domain == "" {
		return "", nil, nil, fmt.Errorf("缺少 --domain")
	}
	slugs = splitCSV(*sl)
	if len(slugs) == 0 {
		return "", nil, nil, fmt.Errorf("缺少 --slugs")
	}
	sources = splitCSV(*src)
	return domain, slugs, sources, nil
}

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// runMigrateDomain 把根下旧位置的对象搬进 {domain}/ 并重建该域各 slug 的索引。
func runMigrateDomain(domain string, slugs, sources []string) error {
	cfg, err := loadConfigAndLogger()
	if err != nil {
		return err
	}
	st, err := newMainStore(cfg)
	if err != nil {
		return err
	}
	p := mdm.NewProcessor(st, mdm.LayoutFromConfig(cfg))
	res, err := p.MigrateDomain(domain, slugs, sources)
	if err != nil {
		return err
	}
	slog.Info("migrate-domain 完成",
		"version", version.Version,
		"domain", domain,
		"moved", res.Moved,
		"rebuilt", res.Rebuilt,
	)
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
