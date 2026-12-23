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

const ontYAML = `slug: category
entity: 范畴
identity:
  by: name
  on_conflict: quarantine
id_prefix: MDM-F-
attributes:
  name:  {type: string, required: true, unique: true}
  label: {type: string, required: true}
  grid:  {type: enum, values: [statement, procedural, ungridded]}
  row:   {type: string}
  col:   {type: string}
  role:  {type: string}
constraints:
  - "grid=ungridded 时 role 必填"
  - "label 不可为空"
`

const ontologyOntYAML = `slug: ontology
entity: 本体
identity:
  by: name
  on_conflict: quarantine
id_prefix: MDM-O-
attributes:
  name:        {type: string, required: true, unique: true}
  entity:      {type: string}
  identity_by: {type: string}
  on_conflict: {type: enum, values: [quarantine], required: true}
  id_prefix:   {type: string, required: true}
  attributes:  {type: list}
  constraints: {type: list}
constraints:
  - "entity 不可为空"
  - "identity_by 不可为空"
`

const goldenOntYAML = `slug: golden
entity: 黄金记录
identity:
  by: mdm_id
  on_conflict: quarantine
id_prefix: MDM-G-
attributes:
  mdm_id:     {type: string, required: true, unique: true, pattern: "^MDM-[A-Z]{1,2}-\\d{6}$"}
  entity:     {type: string}
  sources:    {type: list}
  updated_at: {type: string, required: true, pattern: "^\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}Z$"}
constraints:
  - "entity 不可为空"
  - "sources 不可为空"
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
	st.seed(t, "ontology/category.yaml", []byte(ontYAML))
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

func postGoldenTo(t *testing.T, srvURL, slug, authorization, payload string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/golden/"+slug, strings.NewReader(payload))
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

func postGolden(t *testing.T, srvURL, authorization string, payload string) (*http.Response, []byte) {
	t.Helper()
	return postGoldenTo(t, srvURL, "category", authorization, payload)
}

func validPayload(sys, id, name, label string) string {
	m := map[string]any{
		"source_sys": sys,
		"source_id":  id,
		"synced_at":  "2026-12-24T09:00:00Z",
		"data": map[string]any{
			"name":  name,
			"label": label,
			"grid":  "statement",
			"row":   "A",
			"col":   "1",
		},
	}
	raw, _ := json.Marshal(m)
	return string(raw)
}

// GET /ontology 列举三份本体（slug、entity、对象键）；按 slug 排序。
func TestOntologyList(t *testing.T) {
	srv, st, _ := newDataServer(t)
	st.seed(t, "ontology/ontology.yaml", []byte(ontologyOntYAML))
	st.seed(t, "ontology/golden.yaml", []byte(goldenOntYAML))
	resp, raw := getJSON(t, srv.URL+"/ontology")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", resp.StatusCode, raw)
	}
	var items []OntologyItem
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("解析：%v（%s）", err, raw)
	}
	want := []OntologyItem{
		{Slug: "category", Entity: "范畴", Object: "ontology/category.yaml"},
		{Slug: "golden", Entity: "黄金记录", Object: "ontology/golden.yaml"},
		{Slug: "ontology", Entity: "本体", Object: "ontology/ontology.yaml"},
	}
	if len(items) != len(want) {
		t.Fatalf("列表 = %+v, want %+v", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("第 %d 项 = %+v, want %+v", i, items[i], want[i])
		}
	}
}

// 读端点：正常 200、不存在 404、筛选与 limit。
func TestDataReadEndpoints(t *testing.T) {
	srv, st, _ := newDataServer(t)
	st.seed(t, "golden/category/MDM-F-000001.json", []byte(`{"mdm_id":"MDM-F-000001","name":"accounting","label":"财务会计","grid":"statement","row":"A","col":"1","sources":[],"updated_at":"2026-12-24T09:00:00Z"}`))
	st.seed(t, "golden/category/MDM-F-000002.json", []byte(`{"mdm_id":"MDM-F-000002","name":"tax","label":"税务","grid":"statement","row":"A","col":"2","sources":[],"updated_at":"2026-12-24T09:00:00Z"}`))
	st.seed(t, "golden/category/index.json", []byte(`{"accounting":"MDM-F-000001","tax":"MDM-F-000002"}`))
	st.seed(t, "mapping/crm/C100.json", []byte(`{"mdm_id":"MDM-F-000001","source_sys":"crm","source_id":"C100"}`))
	st.seed(t, "quarantine/bad_20261224T100000Z.json", []byte(`{"source_sys":"crm","source_id":"C9"}`))
	st.seed(t, "quarantine/bad_20261224T100000Z.error.json", []byte(`{"source_object":"POST /golden/category","failed_at":"2026-12-24T10:00:00Z","source_sys":"crm","source_id":"C9","rule":"constraint","reason":"label 不可为空"}`))

	t.Run("GET /golden/{slug} 排除 index.json", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/category")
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
	t.Run("GET /golden/{slug}?limit=1", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/category?limit=1")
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
	t.Run("GET /golden/{slug}?limit=abc 400", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/category?limit=abc")
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		parseErrorBody(t, raw)
	})
	t.Run("GET /golden/{slug}/{mdm_id}", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/category/MDM-F-000001")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if !strings.Contains(string(raw), `"MDM-F-000001"`) {
			t.Fatalf("body = %s", raw)
		}
	})
	t.Run("GET /golden/{slug}/{mdm_id} 404", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/category/MDM-F-999999")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "not_found" {
			t.Fatalf("code = %q, want not_found", body.Error.Code)
		}
	})
	t.Run("GET /golden/{slug}/index", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/golden/category/index")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if !strings.Contains(string(raw), `"accounting":"MDM-F-000001"`) {
			t.Fatalf("body = %s", raw)
		}
	})
	t.Run("GET /mapping 200/404", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/mapping/crm/C100")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if !strings.Contains(string(raw), `"MDM-F-000001"`) {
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
	t.Run("GET /ontology/{slug}", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/ontology/category")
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
		if len(items) != 1 || items[0].Name != "bad_20261224T100000Z.json" || items[0].Rule != "constraint" || items[0].Reason != "label 不可为空" {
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

// 对象缺失 404 not_found；slug 非法 400。
func TestMissingObjectsAndBadSlug(t *testing.T) {
	srv, _, _ := newDataServer(t)
	for _, path := range []string{
		"/ontology/nope",
		"/golden/nope",
		"/golden/nope/index",
		"/golden/nope/MDM-F-000001",
	} {
		resp, raw := getJSON(t, srv.URL+path)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404（%s）", path, resp.StatusCode, raw)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "not_found" {
			t.Fatalf("%s code = %q", path, body.Error.Code)
		}
	}
	postResp, postRaw := postGoldenTo(t, srv.URL, "nope", "Bearer ok", validPayload("crm", "C100", "accounting", "财务会计"))
	if postResp.StatusCode != http.StatusNotFound {
		t.Fatalf("POST 缺本体 status = %d, want 404（%s）", postResp.StatusCode, postRaw)
	}
	if body := parseErrorBody(t, postRaw); body.Error.Code != "not_found" {
		t.Fatalf("code = %q", body.Error.Code)
	}
	resp, raw := getJSON(t, srv.URL+"/ontology/Bad_Slug")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("非法 slug status = %d, want 400（%s）", resp.StatusCode, raw)
	}
	if body := parseErrorBody(t, raw); body.Error.Code != "invalid_argument" {
		t.Fatalf("code = %q", body.Error.Code)
	}
}

// mdm_id 正则：前缀 1-2 位大写字母 + 6 位数字；格式非法回 400。
func TestGoldenIDPattern(t *testing.T) {
	srv, _, _ := newDataServer(t)
	for _, id := range []string{"MDM-F-000001", "MDM-FA-000001"} {
		resp, raw := getJSON(t, srv.URL+"/golden/category/"+id)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s 格式应合法（404 not_found），实际 status=%d（%s）", id, resp.StatusCode, raw)
		}
	}
	for _, id := range []string{"MDM-TOOLONG-000001", "mdm-f-000001", "MDM-F-00001", "MDM-F-0000001"} {
		resp, raw := getJSON(t, srv.URL+"/golden/category/"+id)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("%s 应回 400，实际 status=%d（%s）", id, resp.StatusCode, raw)
		}
		if body := parseErrorBody(t, raw); body.Error.Code != "invalid_argument" {
			t.Fatalf("%s code = %q", id, body.Error.Code)
		}
	}
}

// POST /golden/{slug} 201 新建：golden/mapping/index/counter 都落，无任何 inbox 对象。
func TestSubmitCreatesGoldenMappingIndexCounter(t *testing.T) {
	srv, st, _ := newDataServer(t)
	resp, raw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C100", "accounting", "财务会计"))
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
	if body.MDMID != "MDM-F-000001" || body.Action != "created" {
		t.Fatalf("body = %+v", body)
	}
	for key, want := range map[string]string{
		"golden/category/MDM-F-000001.json": `"name": "accounting"`,
		"mapping/crm/C100.json":             `"MDM-F-000001"`,
		"golden/category/index.json":        `"accounting": "MDM-F-000001"`,
		"counter/category_seq.txt":          "1",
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

// 同识别字段不同来源 → 201 merged，不新增 mdm_id。
func TestSubmitMergesByIdentity(t *testing.T) {
	srv, st, _ := newDataServer(t)
	resp, raw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C100", "accounting", "旧标签"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("首投 status = %d（%s）", resp.StatusCode, raw)
	}
	resp, raw = postGolden(t, srv.URL, "Bearer ok", validPayload("erp", "E200", "accounting", "新标签"))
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
	if body.MDMID != "MDM-F-000001" || body.Action != "merged" {
		t.Fatalf("body = %+v", body)
	}
	golden, _, _ := st.Get("golden/category/MDM-F-000001.json")
	if !strings.Contains(string(golden), `"label": "新标签"`) {
		t.Fatalf("合并后黄金记录 = %s", golden)
	}
	if _, found, _ := st.Get("golden/category/MDM-F-000002.json"); found {
		t.Fatal("合并不得新增 mdm_id")
	}
	mapping, found, _ := st.Get("mapping/erp/E200.json")
	if !found || !strings.Contains(string(mapping), "MDM-F-000001") {
		t.Fatalf("第二来源 mapping = %s found=%v", mapping, found)
	}
	counter, _, _ := st.Get("counter/category_seq.txt")
	if string(counter) != "1" {
		t.Fatalf("counter = %q, want 1", counter)
	}
}

// 同一 source_sys + source_id 重投幂等：201 merged，黄金记录数不增，sources 去重。
func TestSubmitSameSourceIdempotent(t *testing.T) {
	srv, st, _ := newDataServer(t)
	if resp, raw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C101", "journal", "首投")); resp.StatusCode != http.StatusCreated {
		t.Fatalf("首投 status = %d（%s）", resp.StatusCode, raw)
	}
	payload := strings.Replace(validPayload("crm", "C101", "journal", "重投"), "2026-12-24T09:00:00Z", "2026-12-24T11:00:00Z", 1)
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
	if body.MDMID != "MDM-F-000001" || body.Action != "merged" {
		t.Fatalf("body = %+v", body)
	}
	goldenRaw, _, _ := st.Get("golden/category/MDM-F-000001.json")
	var golden struct {
		Label   string `json:"label"`
		Sources []any  `json:"sources"`
	}
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}
	if golden.Label != "重投" || len(golden.Sources) != 1 {
		t.Fatalf("golden = %+v", golden)
	}
	if _, found, _ := st.Get("golden/category/MDM-F-000002.json"); found {
		t.Fatal("重投不得产生新 mdm_id")
	}
	counter, _, _ := st.Get("counter/category_seq.txt")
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
		{"缺 name", `{"source_sys":"crm","source_id":"C1","data":{"label":"某范畴","grid":"statement"}}`, "name"},
		{"label 为空", `{"source_sys":"crm","source_id":"C1","data":{"name":"accounting","label":"  ","grid":"statement"}}`, "label 不可为空"},
		{"ungridded 缺 role", `{"source_sys":"crm","source_id":"C1","data":{"name":"accounting","label":"某范畴","grid":"ungridded"}}`, "grid=ungridded 时 role 必填"},
		{"grid 枚举非法", `{"source_sys":"crm","source_id":"C1","data":{"name":"accounting","label":"某范畴","grid":"floating"}}`, "枚举"},
		{"缺 source_id", `{"source_sys":"crm","data":{"name":"accounting","label":"某范畴"}}`, "source_id"},
		{"source_sys 格式非法", `{"source_sys":"crm/x","source_id":"C1","data":{"name":"accounting","label":"某范畴"}}`, "source_sys"},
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
			if keys := st.keys(); len(keys) != 1 || keys[0] != "ontology/category.yaml" {
				t.Fatalf("校验失败不得写入对象：%v", keys)
			}
		})
	}
}

// 冲突走 quarantine：422 quarantined，写隔离对象与 .error.json，不改黄金记录。
func TestSubmitConflictQuarantined(t *testing.T) {
	srv, st, _ := newDataServer(t)
	st.seed(t, "mapping/crm/C200.json", []byte(`{"mdm_id":"MDM-F-000009","source_sys":"crm","source_id":"C200"}`))
	st.seed(t, "golden/category/MDM-F-000009.json", []byte(`{
  "mdm_id": "MDM-F-000009",
  "name": "management",
  "label": "已存在范畴",
  "grid": "statement",
  "sources": [{"sys":"crm","id":"C200","synced_at":"2026-12-23T09:00:00Z"}],
  "updated_at": "2026-12-23T09:00:00Z"
}`))

	resp, raw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C200", "accounting", "新范畴"))
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422（%s）", resp.StatusCode, raw)
	}
	body := parseErrorBody(t, raw)
	if body.Error.Code != "quarantined" || !strings.Contains(body.Error.Message, "conflict") {
		t.Fatalf("error = %+v", body.Error)
	}

	golden, _, _ := st.Get("golden/category/MDM-F-000009.json")
	if !strings.Contains(string(golden), "management") || strings.Contains(string(golden), "新范畴") {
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
	if len(items) != 1 || items[0].Rule != "conflict" || !strings.Contains(items[0].Reason, "name") {
		t.Fatalf("items = %+v", items)
	}
	resp, raw = getJSON(t, srv.URL+"/quarantine/"+items[0].Name)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("quarantine object status = %d", resp.StatusCode)
	}
	if !strings.Contains(string(raw), "accounting") {
		t.Fatalf("隔离对象原文 = %s", raw)
	}
}

// list 类型本体（golden）提交：sources 数组可存可读，空数组违约束。
func TestSubmitListValue(t *testing.T) {
	srv, st, _ := newDataServer(t)
	st.seed(t, "ontology/golden.yaml", []byte(goldenOntYAML))
	payload := `{"source_sys":"crm","source_id":"G1","synced_at":"2026-12-24T09:00:00Z","data":{"mdm_id":"MDM-G-000001","entity":"范畴","sources":["crm:C100"],"updated_at":"2026-12-24T09:00:00Z"}}`
	resp, raw := postGoldenTo(t, srv.URL, "golden", "Bearer ok", payload)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201（%s）", resp.StatusCode, raw)
	}
	golden, _, _ := st.Get("golden/golden/MDM-G-000001.json")
	if !strings.Contains(string(golden), `"sources"`) {
		t.Fatalf("list 字段应写入黄金记录：%s", golden)
	}
	bad := `{"source_sys":"crm","source_id":"G2","synced_at":"2026-12-24T09:00:00Z","data":{"mdm_id":"MDM-G-000002","entity":"范畴","sources":[],"updated_at":"2026-12-24T09:00:00Z"}}`
	resp, raw = postGoldenTo(t, srv.URL, "golden", "Bearer ok", bad)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("空 list status = %d, want 400（%s）", resp.StatusCode, raw)
	}
	if body := parseErrorBody(t, raw); !strings.Contains(body.Error.Message, "sources 不可为空") {
		t.Fatalf("message = %q", body.Error.Message)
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
			resp, raw := postGolden(t, srv.URL, tc.authorization, validPayload("crm", "C100", "accounting", "财务会计"))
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
			if keys := st.keys(); len(keys) != 1 || keys[0] != "ontology/category.yaml" {
				t.Fatalf("鉴权失败不得写入对象：%v", keys)
			}
		})
	}
}

// 红线：读失败报 500 不伪装空；本体缺失 404（读/写都按对象缺失）。
func TestReadFailureReportsErrorNotFakeEmpty(t *testing.T) {
	t.Run("列举失败 500", func(t *testing.T) {
		srv, st, _ := newDataServer(t)
		st.mu.Lock()
		st.errs["List"] = errors.New("oss down")
		st.mu.Unlock()
		for _, path := range []string{"/golden/category", "/quarantine", "/ontology"} {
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
		for _, path := range []string{"/ontology/category", "/golden/category", "/golden/category/index"} {
			resp, raw := getJSON(t, srv.URL+path)
			if resp.StatusCode != http.StatusInternalServerError {
				t.Fatalf("%s status = %d, want 500", path, resp.StatusCode)
			}
			if body := parseErrorBody(t, raw); body.Error.Code != "internal_error" {
				t.Fatalf("%s code = %q", path, body.Error.Code)
			}
		}
	})
	t.Run("本体缺失：读 404、写 404", func(t *testing.T) {
		srv, st, _ := newDataServer(t)
		if err := st.Delete("ontology/category.yaml"); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"/ontology/category", "/golden/category", "/golden/category/index"} {
			resp, raw := getJSON(t, srv.URL+path)
			if resp.StatusCode != http.StatusNotFound {
				t.Fatalf("%s status = %d, want 404", path, resp.StatusCode)
			}
			if body := parseErrorBody(t, raw); body.Error.Code != "not_found" {
				t.Fatalf("%s code = %q", path, body.Error.Code)
			}
		}
		postResp, postRaw := postGolden(t, srv.URL, "Bearer ok", validPayload("crm", "C100", "accounting", "财务会计"))
		if postResp.StatusCode != http.StatusNotFound {
			t.Fatalf("POST status = %d, want 404（%s）", postResp.StatusCode, postRaw)
		}
		if body := parseErrorBody(t, postRaw); body.Error.Code != "not_found" {
			t.Fatalf("code = %q", body.Error.Code)
		}
	})
}
