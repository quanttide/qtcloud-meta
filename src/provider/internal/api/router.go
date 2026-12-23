package api

import (
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-meta-provider/internal/version"
)

// Router 路由表（Go 1.22+ 方法 + 路径模式）。路径不带 /api/v1 一类前缀，
// 资源直挂根路径。本版只有只读端点：存活/版本/身份回查与范畴只读端点；
// 不提供写入或同步查询 API，数据面是对象存储文件级接口，消费仍由
// process 子命令完成。
func Router(auth *identity.Client, cats *Categories) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /version", handleVersion)
	mux.Handle("GET /me", NewMeHandler(auth))

	catsHandler := NewCategoriesHandler(cats)
	mux.HandleFunc("GET /categories", catsHandler.ServeList)
	mux.HandleFunc("GET /categories/{name}", catsHandler.ServeGET)

	return mux
}

// GET /healthz — 存活检查（公开、不校验身份），200 + 纯文本 ok\n。
func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

// GET /version — 版本号，与 internal/version 一致。
func handleVersion(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, map[string]string{"version": version.Version}, http.StatusOK)
}
