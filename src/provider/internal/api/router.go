package api

import (
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-meta-provider/internal/version"
)

// Router 路由表（Go 1.22+ 方法 + 路径模式）。路径不带 /api/v1 一类前缀，
// 资源直挂根路径并按实体 slug 分片。资源名只用 ontology / golden / mapping /
// quarantine / index；数据面仍是对象存储里的那些对象，REST 是它们之上的读写口：
//   - 读面公开：/healthz、/version、/categories*、/ontology（列举）、
//     /ontology/{slug}、/golden/{slug}（列举）、/golden/{slug}/index、
//     /golden/{slug}/{mdm_id}、/mapping/{source_sys}/{source_id}、/quarantine*；
//   - 写面 POST /golden/{slug} 与 PUT /ontology/{slug}，按身份云回查判人（Bearer）。
func Router(auth *identity.Client, cats *Categories, data *DataHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("GET /version", handleVersion)
	mux.Handle("GET /me", NewMeHandler(auth))

	catsHandler := NewCategoriesHandler(cats)
	mux.HandleFunc("GET /categories", catsHandler.ServeList)
	mux.HandleFunc("GET /categories/{name}", catsHandler.ServeGET)

	if data != nil {
		mux.HandleFunc("GET /ontology", data.ServeOntologyList)
		mux.HandleFunc("GET /ontology/{slug}", data.ServeOntology)
		mux.HandleFunc("PUT /ontology/{slug}", data.PutOntologyHandler(auth))
		mux.HandleFunc("GET /golden/{slug}", data.ServeGoldenList)
		mux.HandleFunc("GET /golden/{slug}/index", data.ServeIndex)
		mux.HandleFunc("GET /golden/{slug}/{mdm_id}", data.ServeGolden)
		mux.HandleFunc("GET /mapping/{source_sys}/{source_id}", data.ServeMapping)
		mux.HandleFunc("GET /quarantine", data.ServeQuarantineList)
		mux.HandleFunc("GET /quarantine/{name}", data.ServeQuarantineObject)
		mux.HandleFunc("POST /golden/{slug}", data.SubmitHandler(auth))
	}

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
