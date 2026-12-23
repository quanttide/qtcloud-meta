package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-meta-provider/internal/config"
	"github.com/quanttide/qtcloud-meta-provider/internal/mdm"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

const ontYAML = `entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code: {type: string, required: true, unique: true}
  name:         {type: string, required: true}
  cust_type:    {type: enum, values: [企业, 个人]}
  phone:        {type: string, pattern: "^1[0-9]{10}$"}
relations:
  - 隶属于: 客户
constraints:
  - "cust_type=企业 时 credit_code 必填"
  - "name 不可为空"
`

var dataTestNow = time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)

// memStore 是测试用假存储：内存对象表 + 可注入故障，禁止真实网络。
type memStore struct {
	mu   sync.Mutex
	objs map[string][]byte
	errs map[string]error
}

func newMemStore() *memStore {
	return &memStore{objs: map[string][]byte{}, errs: map[string]error{}}
}

func (m *memStore) Load() ([]byte, bool, error) { return m.Get("meta.json") }

func (m *memStore) Save(data []byte) error { return m.Put("meta.json", data) }

func (m *memStore) Get(key string) ([]byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.errs["Get"]; err != nil {
		return nil, false, err
	}
	raw, ok := m.objs[key]
	if !ok {
		return nil, false, nil
	}
	return append([]byte(nil), raw...), true, nil
}

func (m *memStore) Put(key string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.errs["Put"]; err != nil {
		return err
	}
	m.objs[key] = append([]byte(nil), data...)
	return nil
}

func (m *memStore) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.errs["Delete"]; err != nil {
		return err
	}
	delete(m.objs, key)
	return nil
}

func (m *memStore) List(prefix string) ([]store.Object, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.errs["List"]; err != nil {
		return nil, err
	}
	keys := make([]string, 0)
	for k := range m.objs {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	objs := make([]store.Object, 0, len(keys))
	for _, k := range keys {
		objs = append(objs, store.Object{Key: k, Size: int64(len(m.objs[k]))})
	}
	return objs, nil
}

func (m *memStore) keys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := make([]string, 0, len(m.objs))
	for k := range m.objs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (m *memStore) seed(t *testing.T, key string, raw []byte) {
	t.Helper()
	if err := m.Put(key, raw); err != nil {
		t.Fatalf("seed %s: %v", key, err)
	}
}

func newDataServer(t *testing.T) (*httptest.Server, *memStore, *DataHandler) {
	t.Helper()
	st := newMemStore()
	st.seed(t, "ontology/customer.yaml", []byte(ontYAML))
	up := startMockAuth(t)
	auth := identity.New(up.URL + "/qtcloud-auth")
	auth.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	layout := mdm.LayoutFromConfig(config.Defaults())
	dh := NewDataHandler(st, layout)
	dh.Proc.Now = func() time.Time { return dataTestNow }
	cats, _ := loadTestCategories(t)
	srv := httptest.NewServer(Router(auth, cats, dh))
	t.Cleanup(srv.Close)
	return srv, st, dh
}

func postGolden(t *testing.T, srvURL, authorization string, payload string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/golden", strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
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

func validPayload(sys, id, code, name string) string {
	m := map[string]any{
		"source_sys": sys,
		"source_id":  id,
		"synced_at":  "2026-12-24T09:00:00Z",
		"data": map[string]any{
			"credit_code": code,
			"name":        name,
			"cust_type":   "企业",
			"phone":       "13800000000",
		},
	}
	raw, _ := json.Marshal(m)
	return string(raw)
}

// 读端点：正常 200、不存在 404、筛选与 limit。
func TestDataReadEndpoints(t *testing.T) {
	srv, st, _ := newDataServer(t)
	st.seed(t, "golden/customer/MDM-C-000001.json", []byte(`{"mdm_id":"MDM-C-000001","credit_code":"C1","name":"甲","sources":[],"updated_at":"2026-12-24T09:00:00Z"}`))
	st.seed(t, "golden/customer/MDM-C-000002.json", []byte(`{"mdm_id":"MDM-C-000002","credit_code":"C2","name":"乙","sources":[],"updated_at":"2026-12-24T09:00:00Z"}`))
	st.seed(t, "golden/customer/index.json", []byte(`{"C1":"MDM-C-000001","C2":"MDM-C-000002"}`))
	st.seed(t, "mapping/crm/C100.json", []byte(`{"mdm_id":"MDM-C-000001","source_sys":"crm","source_id":"C100"}`))
	st.seed(t, "quarantine/bad_20261224T100000Z.json", []byte(`{"source_sys":"crm","source_id":"C9"}`))
	st.seed(t, "quarantine/bad_20261224T100000Z.error.json", []byte(`{"source_object":"POST /golden","failed_at":"2026-12-24T10:00:00Z","source_sys":"crm","source_id":"C9","rule":"required","reason":"name 不可为空"}`))

	t.Run("GET /golden 排除 index.json", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200（%s）", resp.StatusCode, raw)
		}
		var items []map[string]any
		if err := json.Unmarshal(raw, &items); err != nil {
			t.Fatalf("解析：%v（%s）", err, raw)
		}
		if len(items) != 2 {
			t.Fatalf("条数 = %d, want 2：%s", len(items), raw)
		}
		for _, it := range items {
			if _, ok := it["mdm_id"]; !ok {
				t.Fatalf("条目不是黄金记录：%v", it)
			}
		}
	})
	t.Run("GET /golden?limit=1", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden?limit=1")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var items []map[string]any
		if err := json.Unmarshal(raw, &items); err != nil {
			t.Fatalf("解析：%v", err)
		}
		if len(items) != 1 {
			t.Fatalf("条数 = %d, want 1", len(items))
		}
	})
	t.Run("GET /golden?limit=abc 400", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden?limit=abc")
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		parseErrorBody(t, raw)
	})
	t.Run("GET /golden/{mdm_id}", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/MDM-C-000001")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if !strings.Contains(string(raw), `"MDM-C-000001"`) {
			t.Fatalf("body = %s", raw)
		}
	})
	t.Run("GET /golden/{mdm_id} 404", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/MDM-C-999999")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "not_found" {
			t.Fatalf("code = %q, want not_found", body.Error.Code)
		}
	})
	t.Run("GET /golden/index", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/index")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if !strings.Contains(string(raw), `"C1":"MDM-C-000001"`) {
			t.Fatalf("body = %s", raw)
		}
	})
	t.Run("GET /mapping 200/404", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/mapping/crm/C100")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if !strings.Contains(string(raw), `"MDM-C-000001"`) {
			t.Fatalf("body = %s", raw)
		}
		resp, raw = getJSON(t, srv.URL+"/mapping/crm/C999")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "not_found" {
			t.Fatalf("code = %q, want not_found", body.Error.Code)
		}
	})
	t.Run("GET /ontology", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/ontology")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if string(raw) != ontYAML {
			t.Fatalf("本体原文不一致：%s", raw)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/yaml") {
			t.Fatalf("Content-Type = %q", ct)
		}
	})
	t.Run("GET /quarantine 列表含 rule/reason", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/quarantine")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var items []QuarantineItem
		if err := json.Unmarshal(raw, &items); err != nil {
			t.Fatalf("解析：%v（%s）", err, raw)
		}
		if len(items) != 1 || items[0].Name != "bad_20261224T100000Z.json" || items[0].Rule != "required" || items[0].Reason != "name 不可为空" {
			t.Fatalf("items = %+v", items)
		}
	})
	t.Run("GET /quarantine/{name}", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/quarantine/bad_20261224T100000Z.json")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if !strings.Contains(string(raw), `"source_sys":"crm"`) {
			t.Fatalf("body = %s", raw)
		}
		resp, raw = getJSON(t, srv.URL+"/quarantine/missing.json")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
		parseErrorBody(t, raw)
	})
}

// POST /golden 201 新建：golden/mapping/index/counter 都落，无任何 inbox 对象。
func TestSubmitCreatesGoldenMappingIndexCounter(t *testing.T) {
	srv, st, _ := newDataServer(t)
	resp, raw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C100", "91310000MA1KXXXX", "某某科技有限公司"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201（%s）", resp.StatusCode, raw)
	}
	var body struct {
		MDMID  string `json:"mdm_id"`
		Action string `json:"action"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("解析：%v（%s）", err, raw)
	}
	if body.MDMID != "MDM-C-000001" || body.Action != "created" {
		t.Fatalf("body = %+v", body)
	}
	for key, want := range map[string]string{
		"golden/customer/MDM-C-000001.json": `"credit_code": "91310000MA1KXXXX"`,
		"mapping/crm/C100.json":             `"MDM-C-000001"`,
		"golden/customer/index.json":        `"91310000MA1KXXXX": "MDM-C-000001"`,
		"counter/customer_seq.txt":          "1",
	} {
		got, found, err := st.Get(key)
		if err != nil || !found {
			t.Fatalf("%s 应存在：found=%v err=%v", key, found, err)
		}
		if !strings.Contains(string(got), want) {
			t.Fatalf("%s 内容 = %s，缺少 %s", key, got, want)
		}
	}
	for _, k := range st.keys() {
		if strings.HasPrefix(k, "inbox/") {
			t.Fatalf("不应出现 inbox 对象：%s", k)
		}
	}
}

// 同识别码不同来源 → 201 merged，不新增 mdm_id。
func TestSubmitMergesByIdentity(t *testing.T) {
	srv, st, _ := newDataServer(t)
	resp, raw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C100", "91310000MA1KXXXX", "旧名称"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("首投 status = %d（%s）", resp.StatusCode, raw)
	}
	resp, raw = postGolden(t, srv.URL, "Bearer ok", validPayload("erp", "E200", "91310000MA1KXXXX", "新名称"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("合并 status = %d（%s）", resp.StatusCode, raw)
	}
	var body struct {
		MDMID  string `json:"mdm_id"`
		Action string `json:"action"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("解析：%v", err)
	}
	if body.MDMID != "MDM-C-000001" || body.Action != "merged" {
		t.Fatalf("body = %+v", body)
	}
	golden, _, _ := st.Get("golden/customer/MDM-C-000001.json")
	if !strings.Contains(string(golden), `"name": "新名称"`) {
		t.Fatalf("合并后黄金记录 = %s", golden)
	}
	if _, found, _ := st.Get("golden/customer/MDM-C-000002.json"); found {
		t.Fatal("合并不得新增 mdm_id")
	}
	mapping, found, _ := st.Get("mapping/erp/E200.json")
	if !found || !strings.Contains(string(mapping), "MDM-C-000001") {
		t.Fatalf("第二来源 mapping = %s found=%v", mapping, found)
	}
	counter, _, _ := st.Get("counter/customer_seq.txt")
	if string(counter) != "1" {
		t.Fatalf("counter = %q, want 1", counter)
	}
}

// 同一 source_sys + source_id 重投幂等：201 merged，黄金记录数不增，sources 去重。
func TestSubmitSameSourceIdempotent(t *testing.T) {
	srv, st, _ := newDataServer(t)
	if resp, raw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C101", "91310000MA1KZZZZ", "首投")); resp.StatusCode != http.StatusCreated {
		t.Fatalf("首投 status = %d（%s）", resp.StatusCode, raw)
	}
	payload := strings.Replace(validPayload("crm", "C101", "91310000MA1KZZZZ", "重投"), "2026-12-24T09:00:00Z", "2026-12-24T11:00:00Z", 1)
	resp, raw := postGolden(t, srv.URL, "Bearer ok", payload)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("重投 status = %d（%s）", resp.StatusCode, raw)
	}
	var body struct {
		MDMID  string `json:"mdm_id"`
		Action string `json:"action"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("解析：%v", err)
	}
	if body.MDMID != "MDM-C-000001" || body.Action != "merged" {
		t.Fatalf("body = %+v", body)
	}
	goldenRaw, _, _ := st.Get("golden/customer/MDM-C-000001.json")
	var golden struct {
		Name    string `json:"name"`
		Sources []any  `json:"sources"`
	}
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}
	if golden.Name != "重投" || len(golden.Sources) != 1 {
		t.Fatalf("golden = %+v", golden)
	}
	if _, found, _ := st.Get("golden/customer/MDM-C-000002.json"); found {
		t.Fatal("重投不得产生新 mdm_id")
	}
	counter, _, _ := st.Get("counter/customer_seq.txt")
	if string(counter) != "1" {
		t.Fatalf("counter = %q, want 1", counter)
	}
}

// 校验不过 400 validation_failed，错误体写清规则与原因，且不落任何主数据对象。
func TestSubmitValidationFailed(t *testing.T) {
	cases := []struct {
		name     string
		payload  string
		contains string
	}{
		{"缺 name", `{"source_sys":"crm","source_id":"C1","data":{"credit_code":"C1","cust_type":"企业"}}`, "name 不可为空"},
		{"缺 source_id", `{"source_sys":"crm","data":{"credit_code":"C1","name":"甲"}}`, "source_id"},
		{"source_sys 格式非法", `{"source_sys":"crm/x","source_id":"C1","data":{"credit_code":"C1","name":"甲"}}`, "source_sys"},
		{"phone 违 pattern", `{"source_sys":"crm","source_id":"C1","data":{"credit_code":"C1","name":"甲","phone":"123"}}`, "正则"},
		{"非法 JSON", `{not-json`, "invalid_json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, st, _ := newDataServer(t)
			resp, raw := postGolden(t, srv.URL, "Bearer ok", tc.payload)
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
			if keys := st.keys(); len(keys) != 1 || keys[0] != "ontology/customer.yaml" {
				t.Fatalf("校验失败不得写入对象：%v", keys)
			}
		})
	}
}

// 冲突走 quarantine：422 quarantined，写隔离对象与 .error.json，不改黄金记录。
func TestSubmitConflictQuarantined(t *testing.T) {
	srv, st, _ := newDataServer(t)
	st.seed(t, "mapping/crm/C200.json", []byte(`{"mdm_id":"MDM-C-000009","source_sys":"crm","source_id":"C200"}`))
	st.seed(t, "golden/customer/MDM-C-000009.json", []byte(`{
  "mdm_id": "MDM-C-000009",
  "credit_code": "91310000MA1KOTHER",
  "name": "已存在公司",
  "sources": [{"sys":"crm","id":"C200","synced_at":"2026-12-23T09:00:00Z"}],
  "updated_at": "2026-12-23T09:00:00Z"
}`))

	resp, raw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C200", "91310000MA1KXXXX", "新公司"))
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422（%s）", resp.StatusCode, raw)
	}
	body := parseErrorBody(t, raw)
	if body.Error.Code != "quarantined" || !strings.Contains(body.Error.Message, "conflict") {
		t.Fatalf("error = %+v", body.Error)
	}

	golden, _, _ := st.Get("golden/customer/MDM-C-000009.json")
	if !strings.Contains(string(golden), "91310000MA1KOTHER") || strings.Contains(string(golden), "新公司") {
		t.Fatalf("冲突时黄金记录不应被改：%s", golden)
	}

	// 隔离列表能读到 rule/reason；隔离对象原文可读。
	listResp, listRaw := getJSON(t, srv.URL+"/quarantine")
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("quarantine list status = %d", listResp.StatusCode)
	}
	var items []QuarantineItem
	if err := json.Unmarshal(listRaw, &items); err != nil {
		t.Fatalf("解析：%v（%s）", err, listRaw)
	}
	if len(items) != 1 || items[0].Rule != "conflict" || !strings.Contains(items[0].Reason, "credit_code") {
		t.Fatalf("items = %+v", items)
	}
	resp, raw = getJSON(t, srv.URL+"/quarantine/"+items[0].Name)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("quarantine object status = %d", resp.StatusCode)
	}
	if !strings.Contains(string(raw), "91310000MA1KXXXX") {
		t.Fatalf("隔离对象原文 = %s", raw)
	}
}

// 写面鉴权：无令牌/失效 401，上游故障 502，一律 identity.WriteHTTPError，且不写入任何对象。
func TestSubmitAuthentication(t *testing.T) {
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
			resp, raw := postGolden(t, srv.URL, tc.authorization, validPayload("crm", "C100", "91310000MA1KXXXX", "某某"))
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
			if keys := st.keys(); len(keys) != 1 || keys[0] != "ontology/customer.yaml" {
				t.Fatalf("鉴权失败不得写入对象：%v", keys)
			}
		})
	}
}

// 红线：读失败报 500 不伪装空；本体缺失 404（读）/ 500（写）。
func TestReadFailureReportsErrorNotFakeEmpty(t *testing.T) {
	t.Run("列举失败 500", func(t *testing.T) {
		srv, st, _ := newDataServer(t)
		st.mu.Lock()
		st.errs["List"] = errors.New("oss down")
		st.mu.Unlock()
		for _, path := range []string{"/golden", "/quarantine"} {
			resp, raw := getJSON(t, srv.URL+path)
			if resp.StatusCode != http.StatusInternalServerError {
				t.Fatalf("%s status = %d, want 500", path, resp.StatusCode)
			}
			if body := parseErrorBody(t, raw); body.Error.Code != "internal_error" {
				t.Fatalf("%s code = %q", path, body.Error.Code)
			}
		}
	})
	t.Run("读对象失败 500", func(t *testing.T) {
		srv, st, _ := newDataServer(t)
		st.mu.Lock()
		st.errs["Get"] = errors.New("oss down")
		st.mu.Unlock()
		resp, raw := getJSON(t, srv.URL+"/ontology")
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", resp.StatusCode)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "internal_error" {
			t.Fatalf("code = %q", body.Error.Code)
		}
	})
	t.Run("本体缺失：读 404、写 500", func(t *testing.T) {
		srv, st, _ := newDataServer(t)
		if err := st.Delete("ontology/customer.yaml"); err != nil {
			t.Fatal(err)
		}
		resp, raw := getJSON(t, srv.URL+"/ontology")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("GET status = %d, want 404", resp.StatusCode)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "not_found" {
			t.Fatalf("code = %q", body.Error.Code)
		}
		postResp, postRaw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C100", "91310000MA1KXXXX", "某某"))
		if postResp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("POST status = %d, want 500（%s）", postResp.StatusCode, postRaw)
		}
		if body := parseErrorBody(t, postRaw); body.Error.Code != "internal_error" {
			t.Fatalf("code = %q", body.Error.Code)
		}
	})
}
