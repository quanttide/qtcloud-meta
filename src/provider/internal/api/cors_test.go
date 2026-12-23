package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// WithCORS 要盖住浏览器跨域读：预检回 204，实际响应带 Access-Control-Allow-Origin。
func TestWithCORS(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	h := WithCORS(next)

	t.Run("预检回 204", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/categories", nil)
		req.Header.Set("Origin", "https://lite.meta.cloud.quanttide.com")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("预检状态码 = %d，想要 204", rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Allow-Origin = %q，想要 *", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, "GET") || !strings.Contains(got, "POST") || !strings.Contains(got, "PUT") {
			t.Errorf("Allow-Methods = %q，应放行 GET、POST 与 PUT", got)
		}
		if rec.Body.Len() != 0 {
			t.Errorf("预检不该有响应体，实际 %q", rec.Body.String())
		}
	})

	t.Run("GET 带跨域头且透传", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Fatalf("响应对不上：%d %q", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Allow-Origin = %q，想要 *", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Headers"); got == "" {
			t.Errorf("未放行请求头，Allow-Headers 为空")
		}
	})
}
