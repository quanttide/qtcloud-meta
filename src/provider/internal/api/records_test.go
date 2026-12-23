package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-meta-provider/internal/config"
	"github.com/quanttide/qtcloud-meta-provider/internal/mdm"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

const recordTestOntology = `entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code: {type: string, required: true, unique: true}
  name:         {type: string, required: true}
  cust_type:    {type: enum, values: [企业, 个人]}
  phone:        {type: string, pattern: "^1[0-9]{10}$"}
constraints:
  - "cust_type=企业 时 credit_code 必填"
  - "name 不可为空"
`

// memStore 是 POST /records 测试用假存储：内存对象表 + 可注入读/写错误。
type memStore struct {
	objs   map[string][]byte
	getErr error
	putErr error
}

func newMemStore(withOntology bool) *memStore {
	s := &memStore{objs: map[string][]byte{}}
	if withOntology {
		s.objs["ontology/customer.yaml"] = []byte(recordTestOntology)
	}
	return s
}

func (s *memStore) Load() ([]byte, bool, error) {
	return nil, false, nil
}

func (s *memStore) Save([]byte) error { return nil }

func (s *memStore) Get(key string) ([]byte, bool, error) {
	if s.getErr != nil {
		return nil, false, s.getErr
	}
	raw, ok := s.objs[key]
	if !ok {
		return nil, false, nil
	}
	return raw, true, nil
}

func (s *memStore) Put(key string, data []byte) error {
	if s.putErr != nil {
		return s.putErr
	}
	s.objs[key] = append([]byte(nil), data...)
	return nil
}

func (s *memStore) Delete(key string) error {
	delete(s.objs, key)
	return nil
}

func (s *memStore) List(prefix string) ([]store.Object, error) {
	var out []store.Object
	for k, v := range s.objs {
		if strings.HasPrefix(k, prefix) {
			out = append(out, store.Object{Key: k, Size: int64(len(v))})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func newRecordsTestServer(t *testing.T, st *memStore) *httptest.Server {
	t.Helper()
	up := startMockAuth(t)
	auth := identity.New(up.URL + "/qtcloud-auth")
	rec := NewRecords(st, mdm.LayoutFromConfig(config.Defaults()))
	srv := httptest.NewServer(WithCORS(Router(auth, nil, rec)))
	t.Cleanup(srv.Close)
	return srv
}

func postRecord(t *testing.T, url, body string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url+"/records", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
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

func validRecordBody(id, name string) string {
	return `{"source_sys":"crm","source_id":"` + id + `","synced_at":"2026-12-24T10:00:00Z","data":{"credit_code":"91310000MA1KXXXX","name":"` + name + `","cust_type":"企业","phone":"13800000000"}}`
}

func inboxObjectKeys(t *testing.T, st *memStore) []string {
	t.Helper()
	objs, err := st.List("inbox/")
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, o := range objs {
		if strings.HasSuffix(o.Key, "/") {
			continue
		}
		keys = append(keys, o.Key)
	}
	return keys
}

// 合规记录：201、响应 {"object":"inbox/crm_C100.json"}、对象确实落地且字段一致；
// 端点公开（无 Authorization）、带 CORS 头。
func TestPostRecordsCreatesInboxObject(t *testing.T) {
	st := newMemStore(true)
	srv := newRecordsTestServer(t, st)

	resp, raw := postRecord(t, srv.URL, validRecordBody("C100", "某某科技有限公司"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201（%s）", resp.StatusCode, raw)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Allow-Origin = %q, want *", got)
	}
	var body struct {
		Object string `json:"object"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("解析响应失败：%v（%s）", err, raw)
	}
	if body.Object != "inbox/crm_C100.json" {
		t.Fatalf("object = %q, want inbox/crm_C100.json", body.Object)
	}

	stored, found, err := st.Get("inbox/crm_C100.json")
	if err != nil || !found {
		t.Fatalf("inbox 对象应存在：found=%v err=%v", found, err)
	}
	var got map[string]any
	if err := json.Unmarshal(stored, &got); err != nil {
		t.Fatalf("解析落盘对象失败：%v", err)
	}
	var want map[string]any
	if err := json.Unmarshal([]byte(validRecordBody("C100", "某某科技有限公司")), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("落盘对象与提交不一致：got=%v want=%v", got, want)
	}
	if keys := inboxObjectKeys(t, st); len(keys) != 1 {
		t.Fatalf("inbox 对象数 = %d, want 1：%v", len(keys), keys)
	}
}

// 违必填 / 违格式 / 违属性校验：各回 400 validation_failed，message 写清规则，且不写入 inbox。
func TestPostRecordsValidationErrors(t *testing.T) {
	cases := []struct {
		name        string
		body        string
		wantMessage string
	}{
		{
			name:        "missing_shell_field",
			body:        `{"source_sys":"crm","data":{"credit_code":"91310000MA1KXXXX","name":"某某科技有限公司"}}`,
			wantMessage: "source_id 必填",
		},
		{
			name:        "bad_source_id_format",
			body:        `{"source_sys":"crm","source_id":"C/100","data":{"credit_code":"91310000MA1KXXXX","name":"某某科技有限公司"}}`,
			wantMessage: "source_id 仅允许",
		},
		{
			name:        "missing_required_attribute",
			body:        `{"source_sys":"crm","source_id":"C100","data":{"credit_code":"91310000MA1KXXXX","cust_type":"企业"}}`,
			wantMessage: "name 不可为空",
		},
		{
			name:        "bad_attribute_pattern",
			body:        `{"source_sys":"crm","source_id":"C100","data":{"credit_code":"91310000MA1KXXXX","name":"某某科技有限公司","cust_type":"企业","phone":"12345"}}`,
			wantMessage: "phone 不匹配正则",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := newMemStore(true)
			srv := newRecordsTestServer(t, st)

			resp, raw := postRecord(t, srv.URL, tc.body)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400（%s）", resp.StatusCode, raw)
			}
			body := parseErrorBody(t, raw)
			if body.Error.Code != "validation_failed" {
				t.Fatalf("code = %q, want validation_failed", body.Error.Code)
			}
			if !strings.Contains(body.Error.Message, tc.wantMessage) {
				t.Fatalf("message = %q, want 包含 %q", body.Error.Message, tc.wantMessage)
			}
			if keys := inboxObjectKeys(t, st); len(keys) != 0 {
				t.Fatalf("校验失败不该写入 inbox：%v", keys)
			}
		})
	}
}

// 同名重投幂等：同 source_sys + source_id 覆盖写同一个 inbox 对象，对象数不增，内容为最新。
func TestPostRecordsDuplicateOverwritesSameInboxObject(t *testing.T) {
	st := newMemStore(true)
	srv := newRecordsTestServer(t, st)

	resp1, raw1 := postRecord(t, srv.URL, validRecordBody("C100", "旧名"))
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("第一次 status = %d, want 201（%s）", resp1.StatusCode, raw1)
	}
	resp2, raw2 := postRecord(t, srv.URL, validRecordBody("C100", "新名"))
	if resp2.StatusCode != http.StatusCreated {
		t.Fatalf("第二次 status = %d, want 201（%s）", resp2.StatusCode, raw2)
	}
	if keys := inboxObjectKeys(t, st); len(keys) != 1 {
		t.Fatalf("重投后 inbox 对象数 = %d, want 1：%v", len(keys), keys)
	}
	stored, found, err := st.Get("inbox/crm_C100.json")
	if err != nil || !found {
		t.Fatalf("inbox 对象应存在：found=%v err=%v", found, err)
	}
	var got map[string]any
	if err := json.Unmarshal(stored, &got); err != nil {
		t.Fatal(err)
	}
	data, _ := got["data"].(map[string]any)
	if data["name"] != "新名" {
		t.Fatalf("重投未覆盖：name = %v, want 新名", data["name"])
	}
}

// 写失败 / 读本体失败 / 本体缺失：一律 5xx 且带错误形状，不伪装成功。
func TestPostRecordsStorageErrorsReturn500(t *testing.T) {
	t.Run("write_inbox_failure", func(t *testing.T) {
		st := newMemStore(true)
		st.putErr = errors.New("disk full")
		srv := newRecordsTestServer(t, st)

		resp, raw := postRecord(t, srv.URL, validRecordBody("C100", "某某科技有限公司"))
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500（%s）", resp.StatusCode, raw)
		}
		body := parseErrorBody(t, raw)
		if body.Error.Code != "internal_error" {
			t.Fatalf("code = %q, want internal_error", body.Error.Code)
		}
		if !strings.Contains(body.Error.Message, "写入 inbox 失败") {
			t.Fatalf("message = %q", body.Error.Message)
		}
	})

	t.Run("read_ontology_failure", func(t *testing.T) {
		st := newMemStore(true)
		st.getErr = errors.New("oss unavailable")
		srv := newRecordsTestServer(t, st)

		resp, raw := postRecord(t, srv.URL, validRecordBody("C100", "某某科技有限公司"))
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500（%s）", resp.StatusCode, raw)
		}
		body := parseErrorBody(t, raw)
		if body.Error.Code != "internal_error" {
			t.Fatalf("code = %q, want internal_error", body.Error.Code)
		}
		if keys := inboxObjectKeys(t, st); len(keys) != 0 {
			t.Fatalf("读失败不该写入 inbox：%v", keys)
		}
	})

	t.Run("missing_ontology", func(t *testing.T) {
		st := newMemStore(false)
		srv := newRecordsTestServer(t, st)

		resp, raw := postRecord(t, srv.URL, validRecordBody("C100", "某某科技有限公司"))
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500（%s）", resp.StatusCode, raw)
		}
		body := parseErrorBody(t, raw)
		if body.Error.Code != "internal_error" {
			t.Fatalf("code = %q, want internal_error", body.Error.Code)
		}
		if !strings.Contains(body.Error.Message, "本体文件不存在") {
			t.Fatalf("message = %q", body.Error.Message)
		}
	})
}
