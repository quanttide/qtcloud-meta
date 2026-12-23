package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

func putOntology(t *testing.T, srvURL, authorization, contentType, body string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, srvURL+"/ontology", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, raw
}

// 合规本体 PUT 200：对象被覆盖写，回 {"object":"ontology/customer.yaml"}，
// 后续 GET /ontology 与 POST /golden 立即读到新本体（本体不缓存在进程内）。
func TestPutOntologyReplacesObjectAndTakesEffectImmediately(t *testing.T) {
	srv, st, _ := newDataServer(t)
	newYAML := "# updated\n" + ontYAML
	resp, raw := putOntology(t, srv.URL, "Bearer ok", "text/yaml", newYAML)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	var body struct {
		Object string `json:"object"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("解析：%v（%s）", err, raw)
	}
	if body.Object != "ontology/customer.yaml" {
		t.Fatalf("object = %q, want ontology/customer.yaml", body.Object)
	}
	stored, found, err := st.Get("ontology/customer.yaml")
	if err != nil || !found {
		t.Fatalf("本体对象应存在：found=%v err=%v", found, err)
	}
	if string(stored) != newYAML {
		t.Fatalf("存储本体 = %q，want %q", stored, newYAML)
	}
	getResp, getRaw := getJSON(t, srv.URL+"/ontology")
	if getResp.StatusCode != http.StatusOK || string(getRaw) != newYAML {
		t.Fatalf("GET /ontology status=%d body=%q", getResp.StatusCode, getRaw)
	}

	// 去掉 phone 属性后，原本违 pattern 的 phone=123 立刻能通过 POST /golden。
	noPhoneYAML := strings.Replace(ontYAML, "  phone:        {type: string, pattern: \"^1[0-9]{10}$\"}\n", "", 1)
	if resp, raw := putOntology(t, srv.URL, "Bearer ok", "text/yaml", noPhoneYAML); resp.StatusCode != http.StatusOK {
		t.Fatalf("第二次 PUT status = %d（%s）", resp.StatusCode, raw)
	}
	payload := `{"source_sys":"crm","source_id":"C100","synced_at":"2026-12-24T09:00:00Z","data":{"credit_code":"91310000MA1KXXXX","name":"某某","phone":"123"}}`
	postResp, postRaw := postGolden(t, srv.URL, "Bearer ok", payload)
	if postResp.StatusCode != http.StatusCreated {
		t.Fatalf("新本生效后 POST status = %d, want 201（%s）", postResp.StatusCode, postRaw)
	}
}

// Content-Type 宽容接受：text/yaml、application/yaml、text/plain 与缺省均可。
func TestPutOntologyAcceptsYAMLContentTypes(t *testing.T) {
	for _, ct := range []string{"text/yaml", "application/yaml", "text/plain", "application/x-yaml", ""} {
		t.Run("Content-Type="+ct, func(t *testing.T) {
			srv, _, _ := newDataServer(t)
			resp, raw := putOntology(t, srv.URL, "Bearer ok", ct, ontYAML)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200（%s）", resp.StatusCode, raw)
			}
		})
	}
}

// 不合规本体 400 validation_failed：message 写明哪条规则不过，且不覆盖已有本体。
func TestPutOntologyValidationFailedKeepsOldObject(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		contains string
	}{
		{
			"entity 非客户",
			strings.Replace(ontYAML, "entity: 客户", "entity: 订单", 1),
			"entity 必须为「客户」",
		},
		{
			"identity.by 非 required+unique",
			`entity: 客户
identity:
  by: name
  on_conflict: quarantine
attributes:
  name: {type: string, required: true}
`,
			"必须为 required:true 且 unique:true 字段",
		},
		{
			"on_conflict 非 quarantine",
			strings.Replace(ontYAML, "on_conflict: quarantine", "on_conflict: merge", 1),
			"on_conflict 仅支持 quarantine",
		},
		{
			"非白名单 constraint",
			strings.Replace(ontYAML, `  - "name 不可为空"`, `  - "foo 必填"`, 1),
			"非白名单",
		},
		{
			"属性类型不支持",
			strings.Replace(ontYAML, `phone:        {type: string`, `phone:        {type: integer`, 1),
			"不支持",
		},
		{"空请求体", "", "请求体为空"},
		{"空白请求体", "   \n\t\n", "请求体为空"},
		{"非 YAML", "<html>not yaml</html>", "不是 key: value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, st, _ := newDataServer(t)
			resp, raw := putOntology(t, srv.URL, "Bearer ok", "text/yaml", tc.body)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400（%s）", resp.StatusCode, raw)
			}
			body := parseErrorBody(t, raw)
			if body.Error.Code != "validation_failed" {
				t.Fatalf("code = %q, want validation_failed", body.Error.Code)
			}
			if !strings.Contains(body.Error.Message, tc.contains) {
				t.Fatalf("message = %q，应包含 %q", body.Error.Message, tc.contains)
			}
			stored, found, err := st.Get("ontology/customer.yaml")
			if err != nil || !found {
				t.Fatalf("旧本体应保留：found=%v err=%v", found, err)
			}
			if string(stored) != ontYAML {
				t.Fatalf("不合规写入覆盖了旧本体：%q", stored)
			}
		})
	}
}

// 写面鉴权：无令牌/失效 401，上游故障 502，一律 identity.WriteHTTPError，且不覆盖本体。
func TestPutOntologyAuthentication(t *testing.T) {
	cases := []struct {
		name          string
		authorization string
		wantStatus    int
		wantCode      string
	}{
		{"无令牌", "", http.StatusUnauthorized, identity.CodeAuthorizationRequired},
		{"令牌撤销", "Bearer revoked", http.StatusUnauthorized, identity.CodeTokenRevoked},
		{"令牌过期", "Bearer expired", http.StatusUnauthorized, identity.CodeTokenExpired},
		{"令牌无效", "Bearer invalid", http.StatusUnauthorized, identity.CodeAuthorizationRequired},
		{"上游故障", "Bearer boom", http.StatusBadGateway, identity.CodeAuthUpstreamDown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, st, _ := newDataServer(t)
			resp, raw := putOntology(t, srv.URL, tc.authorization, "text/yaml", ontYAML+"# changed\n")
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d（%s）", resp.StatusCode, tc.wantStatus, raw)
			}
			body := parseErrorBody(t, raw)
			if body.Error.Code != tc.wantCode {
				t.Fatalf("code = %q, want %q", body.Error.Code, tc.wantCode)
			}
			if tc.wantStatus == http.StatusUnauthorized {
				if got := resp.Header.Get("WWW-Authenticate"); got == "" {
					t.Fatal("401 缺少 WWW-Authenticate 挑战头")
				}
			}
			stored, found, _ := st.Get("ontology/customer.yaml")
			if !found || string(stored) != ontYAML {
				t.Fatalf("鉴权失败不得覆盖本体：found=%v body=%q", found, stored)
			}
		})
	}
}

// 超过 1 MiB 回 413 payload_too_large 且不覆盖；存储写失败 500 internal_error。
func TestPutOntologySizeLimitAndStoreFailure(t *testing.T) {
	t.Run("超过 1 MiB 413", func(t *testing.T) {
		srv, st, _ := newDataServer(t)
		big := strings.Repeat("a", maxOntologyBody+1)
		resp, raw := putOntology(t, srv.URL, "Bearer ok", "text/yaml", big)
		if resp.StatusCode != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413", resp.StatusCode)
		}
		body := parseErrorBody(t, raw)
		if body.Error.Code != "payload_too_large" {
			t.Fatalf("code = %q, want payload_too_large", body.Error.Code)
		}
		stored, _, _ := st.Get("ontology/customer.yaml")
		if string(stored) != ontYAML {
			t.Fatalf("超限请求不得覆盖本体：%q", stored)
		}
	})
	t.Run("存储写失败 500", func(t *testing.T) {
		srv, st, _ := newDataServer(t)
		st.mu.Lock()
		st.errs["Put"] = errors.New("oss down")
		st.mu.Unlock()
		resp, raw := putOntology(t, srv.URL, "Bearer ok", "text/yaml", ontYAML+"# changed\n")
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500（%s）", resp.StatusCode, raw)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "internal_error" {
			t.Fatalf("code = %q, want internal_error", body.Error.Code)
		}
		stored, found, _ := st.Get("ontology/customer.yaml")
		if !found || string(stored) != ontYAML {
			t.Fatalf("写失败后本体应保持旧值：found=%v body=%q", found, stored)
		}
	})
}
