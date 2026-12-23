package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-meta-provider/internal/api"
	"github.com/quanttide/qtcloud-meta-provider/internal/config"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

// 身份客户端要注入 15 秒超时的 http.Client：toolkit 默认 5 秒会在容器冷启动时
// 被首次 TLS 握手吃满。
func TestNewIdentityClientTimeout(t *testing.T) {
	cfg := &config.Config{APIBaseURL: "https://api.quanttide.com"}
	client := newIdentityClient(cfg)
	if client.BaseURL != "https://api.quanttide.com/qtcloud-auth" {
		t.Fatalf("BaseURL = %q", client.BaseURL)
	}
	if client.HTTPClient == nil || client.HTTPClient.Timeout != 15*time.Second {
		t.Fatalf("HTTPClient 超时 = %v, want %v", client.HTTPClient, 15*time.Second)
	}
}

func TestShutdownTimeout(t *testing.T) {
	if shutdownTimeout != 10*time.Second {
		t.Fatalf("shutdownTimeout = %v, want 10s", shutdownTimeout)
	}
}

// 启动路径：第二份 store 读失败（目录占住对象名）必须让装配报错、拒绝启动。
func TestCategoriesStartupRejectsLoadFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "categories.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := store.New(store.Config{Driver: "file", Path: dir, Key: "categories.json"})
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	if _, err := api.LoadCategories(st); err == nil {
		t.Fatal("Load 读失败必须报错，启动路径据此拒绝启动")
	}
}

// 启动路径：对象尚未上传（found=false）不报错，进程照常启动。
func TestCategoriesStartupAllowsMissingObject(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(store.Config{Driver: "file", Path: dir, Key: "categories.json"})
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	cats, err := api.LoadCategories(st)
	if err != nil {
		t.Fatalf("found=false 不该拦启动：%v", err)
	}
	if cats.Found() {
		t.Fatal("缺对象时 Found 应为 false")
	}
}

// process / rebuild-index 子命令走通：file 驱临时工作目录，连续两次 process 验幂等。
func TestProcessAndRebuildIndexRun(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CONFIG_PATH", "")
	t.Setenv("QTCLOUD_META_STORE_DRIVER", "file")
	t.Setenv("QTCLOUD_META_STORE_PATH", dir)
	t.Setenv("QTCLOUD_META_STORE_KEY", "meta.json")
	t.Setenv("QTCLOUD_META_ONTOLOGY_KEY", "ontology/customer.yaml")
	t.Setenv("QTCLOUD_META_GOLDEN_PREFIX", "golden/customer/")
	t.Setenv("QTCLOUD_META_MAPPING_PREFIX", "mapping/")
	t.Setenv("QTCLOUD_META_COUNTER_KEY", "counter/customer_seq.txt")
	t.Setenv("QTCLOUD_META_INBOX_PREFIX", "inbox/")
	t.Setenv("QTCLOUD_META_QUARANTINE_PREFIX", "quarantine/")

	st, err := store.New(store.Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	ont := `entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code: {type: string, required: true, unique: true}
  name: {type: string, required: true}
  cust_type: {type: enum, values: [企业, 个人]}
constraints:
  - "cust_type=企业 时 credit_code 必填"
  - "name 不可为空"
`
	if err := st.Put("ontology/customer.yaml", []byte(ont)); err != nil {
		t.Fatal(err)
	}
	inbox := `{"source_sys":"crm","source_id":"C100","synced_at":"2026-12-24T10:00:00Z","data":{"credit_code":"91310000MA1KXXXX","name":"某某科技有限公司","cust_type":"企业"}}`
	if err := st.Put("inbox/a.json", []byte(inbox)); err != nil {
		t.Fatal(err)
	}
	if err := runProcess(); err != nil {
		t.Fatalf("runProcess: %v", err)
	}
	if _, found, err := st.Get("golden/customer/MDM-C-000001.json"); err != nil || !found {
		t.Fatalf("黄金记录未生成：found=%v err=%v", found, err)
	}
	if _, found, err := st.Get("inbox/a.json"); err != nil || found {
		t.Fatalf("inbox 未删除：found=%v err=%v", found, err)
	}
	// 同源同 ID 重投：再跑一次 process 只合并不新增记录。
	if err := st.Put("inbox/a2.json", []byte(inbox)); err != nil {
		t.Fatal(err)
	}
	if err := runProcess(); err != nil {
		t.Fatalf("第二次 runProcess: %v", err)
	}
	objs, err := st.List("golden/customer/")
	if err != nil {
		t.Fatal(err)
	}
	records := 0
	for _, o := range objs {
		if o.Key != "golden/customer/index.json" && !hasSuffixSlash(o.Key) {
			records++
		}
	}
	if records != 1 {
		t.Fatalf("重复投递产生重复记录：%v", objs)
	}
	if err := runRebuildIndex(); err != nil {
		t.Fatalf("runRebuildIndex: %v", err)
	}
	raw, _, _ := st.Get("golden/customer/index.json")
	if !strings.Contains(string(raw), "91310000MA1KXXXX") {
		t.Fatalf("重建索引不含识别字段：%s", raw)
	}
}

func hasSuffixSlash(s string) bool { return strings.HasSuffix(s, "/") }
