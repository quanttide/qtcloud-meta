package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

// fakeStore 是测试用假存储：只回放预置字节与错误，并记录 Load 调用次数。
type fakeStore struct {
	data  []byte
	found bool
	err   error
	loads int
}

func (f *fakeStore) Load() ([]byte, bool, error) {
	f.loads++
	return f.data, f.found, f.err
}

func (f *fakeStore) Save([]byte) error { return nil }

func (f *fakeStore) Get(string) ([]byte, bool, error) { return nil, false, nil }

func (f *fakeStore) Put(string, []byte) error { return nil }

func (f *fakeStore) Delete(string) error { return nil }

func (f *fakeStore) List(string) ([]store.Object, error) { return nil, nil }

func loadTestCategories(t *testing.T) (*Categories, []byte) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "categories.json"))
	if err != nil {
		t.Fatalf("读 testdata/categories.json: %v", err)
	}
	cats, err := NewCategories(raw)
	if err != nil {
		t.Fatalf("NewCategories: %v", err)
	}
	return cats, raw
}

func newCategoriesServer(t *testing.T, cats *Categories) *httptest.Server {
	t.Helper()
	srv, _ := newTestServerWithCategories(t, cats)
	return srv
}

func parseErrorBody(t *testing.T, raw []byte) errorBody {
	t.Helper()
	var body errorBody
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("错误响应不是 JSON：%v（%s）", err, raw)
	}
	if body.Error.Code == "" || body.Error.Message == "" {
		t.Fatalf("错误响应缺 code 或 message：%s", raw)
	}
	return body
}

func getJSON(t *testing.T, url string) (*http.Response, []byte) {
	t.Helper()
	resp, err := http.Get(url)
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

// /categories 200：原样返回 categories.json，grids 2、cells 18、ungridded 2，
// 归一化后与 testdata 逐字段相等。
func TestCategoriesListMatchesTestdata(t *testing.T) {
	cats, wantRaw := loadTestCategories(t)
	srv := newCategoriesServer(t, cats)

	resp, raw := getJSON(t, srv.URL+"/categories")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var got, want any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("解析响应: %v（%.200s）", err, raw)
	}
	if err := json.Unmarshal(wantRaw, &want); err != nil {
		t.Fatalf("解析 testdata: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("响应与 testdata 不一致")
	}

	body, ok := got.(map[string]any)
	if !ok {
		t.Fatalf("响应不是对象：%T", got)
	}
	grids, ok := body["grids"].([]any)
	if !ok || len(grids) != 2 {
		t.Fatalf("grids 数量 = %d, want 2", len(grids))
	}
	cells := 0
	for _, g := range grids {
		gridMap, ok := g.(map[string]any)
		if !ok {
			t.Fatalf("grid 不是对象：%T", g)
		}
		rows, _ := gridMap["cells"].([]any)
		for _, row := range rows {
			cellRow, _ := row.([]any)
			cells += len(cellRow)
		}
	}
	if cells != 18 {
		t.Fatalf("cells 总数 = %d, want 18", cells)
	}
	ungridded, ok := body["ungridded"].([]any)
	if !ok || len(ungridded) != 2 {
		t.Fatalf("ungridded 数量 = %d, want 2", len(ungridded))
	}
}

// /categories/{name}：格内范畴与不占格范畴的单条形状，name 大小写不敏感。
func TestCategoriesGetByName(t *testing.T) {
	cats, _ := loadTestCategories(t)
	srv := newCategoriesServer(t, cats)

	t.Run("Journal", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/categories/Journal")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("解析响应: %v", err)
		}
		want := map[string]any{
			"name":      "Journal",
			"label":     "日志",
			"grid":      "statement",
			"gridTitle": "陈述型记忆",
			"row":       "现在",
			"col":       "事件类",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got = %v, want = %v", got, want)
		}
	})

	t.Run("journal_lowercase", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/categories/journal")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var got struct {
			Name      string `json:"name"`
			Grid      string `json:"grid"`
			GridTitle string `json:"gridTitle"`
			Row       string `json:"row"`
			Col       string `json:"col"`
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("解析响应: %v", err)
		}
		if got.Name != "Journal" || got.Grid != "statement" || got.GridTitle != "陈述型记忆" || got.Row != "现在" || got.Col != "事件类" {
			t.Fatalf("小写名未命中同一范畴：%+v", got)
		}
	})

	t.Run("Context", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/categories/Context")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("解析响应: %v", err)
		}
		if got["name"] != "Context" || got["label"] != "上下文" {
			t.Fatalf("name/label 不对：%v", got)
		}
		if ungridded, ok := got["ungridded"].(bool); !ok || !ungridded {
			t.Fatalf("ungridded 应为 true：%v", got)
		}
		if role, ok := got["role"].(string); !ok || role == "" {
			t.Fatalf("缺 role：%v", got)
		}
		if _, hasGrid := got["grid"]; hasGrid {
			t.Fatalf("不占格范畴不该带 grid：%v", got)
		}
	})

	t.Run("Nope", func(t *testing.T) {
		resp, raw := getJSON(t, srv.URL+"/categories/Nope")
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", resp.StatusCode)
		}
		body := parseErrorBody(t, raw)
		if body.Error.Code != "not_found" {
			t.Fatalf("code = %q, want not_found", body.Error.Code)
		}
	})
}

// 对象不存在（found=false）：启动不拦，/healthz 照常 200，两个范畴端点 404 not_found。
func TestCategoriesEmptyData(t *testing.T) {
	cats, err := LoadCategories(&fakeStore{found: false})
	if err != nil {
		t.Fatalf("found=false 不该报错：%v", err)
	}
	if cats.Found() {
		t.Fatal("found=false 时 Found 应为 false")
	}
	srv := newCategoriesServer(t, cats)

	resp, _ := getJSON(t, srv.URL+"/healthz")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz status = %d, want 200", resp.StatusCode)
	}

	for _, path := range []string{"/categories", "/categories/Journal"} {
		resp, raw := getJSON(t, srv.URL+path)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", path, resp.StatusCode)
		}
		body := parseErrorBody(t, raw)
		if body.Error.Code != "not_found" {
			t.Fatalf("%s code = %q, want not_found", path, body.Error.Code)
		}
	}
}

// Load 报错或数据不是合法 JSON：LoadCategories 必须上抛，由启动路径拒绝启动。
func TestLoadCategoriesErrors(t *testing.T) {
	if _, err := LoadCategories(&fakeStore{err: io.ErrUnexpectedEOF}); err == nil {
		t.Fatal("Load 报错必须上抛")
	}
	if _, err := LoadCategories(&fakeStore{data: []byte(`{"grids":`), found: true}); err == nil {
		t.Fatal("非法 JSON 必须上抛")
	}
}

// 启动时 Load 一次并缓存：后续请求不再回源对象存储。
func TestCategoriesLoadedOnceAndCached(t *testing.T) {
	_, raw := loadTestCategories(t)
	st := &fakeStore{data: raw, found: true}
	cats, err := LoadCategories(st)
	if err != nil {
		t.Fatalf("LoadCategories: %v", err)
	}
	if st.loads != 1 {
		t.Fatalf("启动时 Load 次数 = %d, want 1", st.loads)
	}
	srv := newCategoriesServer(t, cats)

	for _, path := range []string{"/categories", "/categories/Journal", "/categories/Context", "/categories/Nope"} {
		resp, _ := getJSON(t, srv.URL+path)
		resp.Body.Close()
	}
	if st.loads != 1 {
		t.Fatalf("请求后 Load 次数 = %d, want 1（不得回源）", st.loads)
	}
}
