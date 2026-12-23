package api

import "net/http"

// WithCORS 允许浏览器端跨域读与提交记录。
//
// lite（https://lite.meta.cloud.quanttide.com）与 studio 与服务不同源，前端直接
// fetch 需要 CORS；读接口与 POST /records 公开、身份接口靠请求头的 Bearer 判人
// （不是 cookie），所以任意来源放行，放行 Content-Type 与 Authorization，不放行凭据。
func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS, POST")
		h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
