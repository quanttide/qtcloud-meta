package api

import (
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-meta-provider/internal/version"
)

// Router 路由表（Go 1.22+ 方法 + 路径模式）。路径不带 /api/v1 一类前缀，
// 资源直挂根路径。本版含存活/版本/身份回查、范畴只读端点与记录创建端点
// POST /records；不提供同步查询 API，消费仍由 process 子命令完成。
func Router(auth *identity.Client, cats *Categories, records *Records) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /version", handleVersion)
	mux.Handle("GET /me", NewMeHandler(auth))

	catsHandler := NewCategoriesHandler(cats)
	mux.HandleFunc("GET /categories", catsHandler.ServeList)
	mux.HandleFunc("GET /categories/{name}", catsHandler.ServeGET)

	recordsHandler := NewRecordsHandler(records)
	mux.HandleFunc("POST /records", recordsHandler.ServePOST)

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
