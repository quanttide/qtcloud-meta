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

func putOntology(t *testing.T, srvURL, slug, authorization, contentType, body string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, srvURL+"/domains/meta/ontology/"+slug, strings.NewReader(body))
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

// 合规本体 PUT 200：对象被覆盖写，回 {"object":"meta/ontology/category.yaml"}，
// 后续 GET /ontology/{slug} 与 POST /golden/{slug} 立即读到新本体（不缓存进程内）。
func TestPutOntologyReplacesObjectAndTakesEffectImmediately(t *testing.T) {
	srv, st, _ := newDataServer(t)
	newYAML := "# updated\n" + ontYAML
	resp, raw := putOntology(t, srv.URL, "category", "Bearer ok", "text/yaml", newYAML)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	var body struct {
		Object string `json:"object"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("解析：%v（%s）", err, raw)
	}
	if body.Object != "meta/ontology/category.yaml" {
		t.Fatalf("object = %q, want ontology/category.yaml", body.Object)
	}
	stored, found, err := st.Get("meta/ontology/category.yaml")
	if err != nil || !found {
		t.Fatalf("本体对象应存在：found=%v err=%v", found, err)
	}
	if string(stored) != newYAML {
		t.Fatalf("存储本体 = %q，want %q", stored, newYAML)
	}
	getResp, getRaw := getJSON(t, srv.URL+"/domains/meta/ontology/category")
	if getResp.StatusCode != http.StatusOK || string(getRaw) != newYAML {
		t.Fatalf("GET /ontology/category status=%d body=%q", getResp.StatusCode, getRaw)
	}

	// 去掉条件约束后，原本违约束的 grid=ungridded 缺 role 立刻能通过 POST /golden/category。
	noConstraintYAML := strings.Replace(ontYAML, "  - \"grid=ungridded 时 role 必填\"\n", "", 1)
	if resp, raw := putOntology(t, srv.URL, "category", "Bearer ok", "text/yaml", noConstraintYAML); resp.StatusCode != http.StatusOK {
		t.Fatalf("第二次 PUT status = %d（%s）", resp.StatusCode, raw)
	}
	payload := `{"source_sys":"crm","source_id":"C100","synced_at":"2026-12-24T09:00:00Z","data":{"name":"accounting","label":"财务会计","grid":"ungridded"}}`
	postResp, postRaw := postGolden(t, srv.URL, "Bearer ok", payload)
	if postResp.StatusCode != http.StatusCreated {
		t.Fatalf("新本生效后 POST status = %d, want 201（%s）", postResp.StatusCode, postRaw)
	}
}

// 合规本体 PUT 接受 entity 非空的任意取值；新 slug 写到 ontology/{slug}.yaml。
func TestPutOntologyAcceptsArbitraryEntityAndNewSlug(t *testing.T) {
	srv, st, _ := newDataServer(t)
	renamed := strings.Replace(strings.Replace(ontYAML, "entity: 范畴", "entity: 供应商", 1), "slug: category", "slug: custom", 1)
	resp, raw := putOntology(t, srv.URL, "custom", "Bearer ok", "text/yaml", renamed)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	stored, found, _ := st.Get("meta/ontology/custom.yaml")
	if !found || string(stored) != renamed {
		t.Fatalf("新 slug 本体未落 ontology/custom.yaml：found=%v body=%q", found, stored)
	}
	getResp, getRaw := getJSON(t, srv.URL+"/domains/meta/ontology/custom")
	if getResp.StatusCode != http.StatusOK || string(getRaw) != renamed {
		t.Fatalf("GET /ontology/custom status=%d body=%q", getResp.StatusCode, getRaw)
	}
}

// Content-Type 宽容接受：text/yaml、application/yaml、text/plain 与缺省均可。
func TestPutOntologyAcceptsYAMLContentTypes(t *testing.T) {
	for _, ct := range []string{"text/yaml", "application/yaml", "text/plain", "application/x-yaml", ""} {
		t.Run("Content-Type="+ct, func(t *testing.T) {
			srv, _, _ := newDataServer(t)
			resp, raw := putOntology(t, srv.URL, "category", "Bearer ok", ct, ontYAML)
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
			"entity 为空",
			strings.Replace(ontYAML, "entity: 范畴", "entity:   ", 1),
			"entity",
		},
		{
			"slug 缺失",
			strings.Replace(ontYAML, "slug: category\n", "", 1),
			"slug",
		},
		{
			"slug 与路径不一致",
			strings.Replace(ontYAML, "slug: category", "slug: other", 1),
			"不一致",
		},
		{
			"domain 与路径不一致",
			strings.Replace(ontYAML, "domain: meta", "domain: pay", 1),
			"不一致",
		},
		{
			"domain 缺失",
			strings.Replace(ontYAML, "domain: meta\n", "", 1),
			"domain",
		},
		{
			"id_prefix 不合法",
			strings.Replace(ontYAML, "id_prefix: MDM-F-", "id_prefix: BAD-", 1),
			"id_prefix",
		},
		{
			"identity.by 非 required+unique",
			`domain: meta
slug: category
entity: 范畴
identity:
  by: name
  on_conflict: quarantine
id_prefix: MDM-F-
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
			"约束语法不合法",
			strings.Replace(ontYAML, `  - "label 不可为空"`, `  - "label 不能为空"`, 1),
			"语法不合法",
		},
		{
			"枚举取值不在 values",
			strings.Replace(ontYAML, `"grid=ungridded 时 role 必填"`, `"grid=floating 时 role 必填"`, 1),
			"枚举范围",
		},
		{
			"约束指向不存在属性",
			strings.Replace(ontYAML, `  - "label 不可为空"`, `  - "ghost 不可为空"`, 1),
			"不存在的属性",
		},
		{
			"属性类型不支持",
			strings.Replace(ontYAML, `role:  {type: string}`, `role:  {type: integer}`, 1),
			"不支持",
		},
		{
			"list 属性带 values",
			strings.Replace(ontYAML, `role:  {type: string}`, `role:  {type: list, values: [a]}`, 1),
			"list",
		},
		{"空请求体", "", "请求体为空"},
		{"空白请求体", "   \n\t\n", "请求体为空"},
		{"非 YAML", "<html>not yaml</html>", "不是 key: value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, st, _ := newDataServer(t)
			resp, raw := putOntology(t, srv.URL, "category", "Bearer ok", "text/yaml", tc.body)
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
			stored, found, err := st.Get("meta/ontology/category.yaml")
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
			resp, raw := putOntology(t, srv.URL, "category", tc.authorization, "text/yaml", ontYAML+"# changed\n")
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
			stored, found, _ := st.Get("meta/ontology/category.yaml")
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
		resp, raw := putOntology(t, srv.URL, "category", "Bearer ok", "text/yaml", big)
		if resp.StatusCode != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413", resp.StatusCode)
		}
		body := parseErrorBody(t, raw)
		if body.Error.Code != "payload_too_large" {
			t.Fatalf("code = %q, want payload_too_large", body.Error.Code)
		}
		stored, _, _ := st.Get("meta/ontology/category.yaml")
		if string(stored) != ontYAML {
			t.Fatalf("超限请求不得覆盖本体：%q", stored)
		}
	})
	t.Run("存储写失败 500", func(t *testing.T) {
		srv, st, _ := newDataServer(t)
		st.mu.Lock()
		st.errs["Put"] = errors.New("oss down")
		st.mu.Unlock()
		resp, raw := putOntology(t, srv.URL, "category", "Bearer ok", "text/yaml", ontYAML+"# changed\n")
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500（%s）", resp.StatusCode, raw)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "internal_error" {
			t.Fatalf("code = %q, want internal_error", body.Error.Code)
		}
		stored, found, _ := st.Get("meta/ontology/category.yaml")
		if !found || string(stored) != ontYAML {
			t.Fatalf("写失败后本体应保持旧值：found=%v body=%q", found, stored)
		}
	})
}
