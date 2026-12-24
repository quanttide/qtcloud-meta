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

// 身份调用端要注入 15 秒超时的 http.Client：toolkit 默认 5 秒会在容器冷启动时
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
	t.Setenv("QTCLOUD_META_ONTOLOGY_PREFIX", "ontology/")
	t.Setenv("QTCLOUD_META_GOLDEN_PREFIX", "golden/")
	t.Setenv("QTCLOUD_META_MAPPING_PREFIX", "mapping/")
	t.Setenv("QTCLOUD_META_COUNTER_PREFIX", "counter/")
	t.Setenv("QTCLOUD_META_INBOX_PREFIX", "inbox/")
	t.Setenv("QTCLOUD_META_QUARANTINE_PREFIX", "quarantine/")

	st, err := store.New(store.Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	ont := `domain: meta
slug: category
entity: 范畴
identity:
  by: name
  on_conflict: quarantine
id_prefix: MDM-F-
attributes:
  name: {type: string, required: true, unique: true}
  label: {type: string, required: true}
  grid: {type: enum, values: [statement, procedural, ungridded]}
  role: {type: string}
constraints:
  - "grid=ungridded 时 role 必填"
  - "label 不可为空"
`
	if err := st.Put("meta/ontology/category.yaml", []byte(ont)); err != nil {
		t.Fatal(err)
	}
	inbox := `{"source_sys":"crm","source_id":"C100","synced_at":"2026-12-24T10:00:00Z","data":{"name":"accounting","label":"财务会计","grid":"statement"}}`
	if err := st.Put("inbox/a.json", []byte(inbox)); err != nil {
		t.Fatal(err)
	}
	if err := runProcess("meta", "category"); err != nil {
		t.Fatalf("runProcess: %v", err)
	}
	if _, found, err := st.Get("meta/golden/category/MDM-F-000001.json"); err != nil || !found {
		t.Fatalf("黄金记录未生成：found=%v err=%v", found, err)
	}
	if _, found, err := st.Get("inbox/a.json"); err != nil || found {
		t.Fatalf("inbox 未删除：found=%v err=%v", found, err)
	}
	// 同源同 ID 重投：再跑一次 process 只合并不新增记录。
	if err := st.Put("inbox/a2.json", []byte(inbox)); err != nil {
		t.Fatal(err)
	}
	if err := runProcess("meta", "category"); err != nil {
		t.Fatalf("第二次 runProcess: %v", err)
	}
	objs, err := st.List("meta/golden/category/")
	if err != nil {
		t.Fatal(err)
	}
	records := 0
	for _, o := range objs {
		if o.Key != "meta/golden/category/index.json" && !hasSuffixSlash(o.Key) {
			records++
		}
	}
	if records != 1 {
		t.Fatalf("重复投递产生重复记录：%v", objs)
	}
	if err := runRebuildIndex("meta", "category"); err != nil {
		t.Fatalf("runRebuildIndex: %v", err)
	}
	raw, _, _ := st.Get("meta/golden/category/index.json")
	if !strings.Contains(string(raw), "accounting") {
		t.Fatalf("重建索引不含识别字段：%s", raw)
	}
}

func hasSuffixSlash(s string) bool { return strings.HasSuffix(s, "/") }

func TestParseMigrateArgs(t *testing.T) {
	domain, slugs, sources, err := parseMigrateArgs([]string{"--domain", "meta", "--slugs", "category, ontology", "--sources", "crm,erp"})
	if err != nil {
		t.Fatalf("parseMigrateArgs: %v", err)
	}
	if domain != "meta" || len(slugs) != 2 || slugs[0] != "category" || slugs[1] != "ontology" ||
		len(sources) != 2 || sources[0] != "crm" || sources[1] != "erp" {
		t.Fatalf("解析结果 = domain:%q slugs:%v sources:%v", domain, slugs, sources)
	}
	if _, _, _, err := parseMigrateArgs([]string{"--slugs", "category"}); err == nil {
		t.Fatal("缺 --domain 应报错")
	}
	if _, _, _, err := parseMigrateArgs([]string{"--domain", "meta"}); err == nil {
		t.Fatal("缺 --slugs 应报错")
	}
	if _, _, _, err := parseMigrateArgs([]string{"--domain", "meta", "--slugs", "category", "extra"}); err == nil {
		t.Fatal("位置参数应报错")
	}
	_, slugs, sources, err = parseMigrateArgs([]string{"--domain", "meta", "--slugs", "category"})
	if err != nil || len(slugs) != 1 || len(sources) != 0 {
		t.Fatalf("省略 --sources 应可行：slugs=%v sources=%v err=%v", slugs, sources, err)
	}
}

// migrate-domain 子命令走通（file 驱临时目录）：旧根下对象搬进域段并重建索引，幂等。
func TestMigrateDomainRun(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CONFIG_PATH", "")
	t.Setenv("QTCLOUD_META_STORE_DRIVER", "file")
	t.Setenv("QTCLOUD_META_STORE_PATH", dir)
	clearMetaPrefixEnv(t)

	st, err := store.New(store.Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	ont := `domain: meta
slug: category
entity: 范畴
identity:
  by: name
  on_conflict: quarantine
id_prefix: MDM-F-
attributes:
  name: {type: string, required: true, unique: true}
  label: {type: string, required: true}
constraints:
  - "label 不可为空"
`
	if err := st.Put("ontology/category.yaml", []byte(ont)); err != nil {
		t.Fatal(err)
	}
	if err := st.Put("golden/category/MDM-F-000001.json", []byte(`{"mdm_id":"MDM-F-000001","name":"accounting","label":"财务会计"}`)); err != nil {
		t.Fatal(err)
	}
	if err := st.Put("counter/category_seq.txt", []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := runMigrateDomain("meta", []string{"category"}, nil); err != nil {
		t.Fatalf("runMigrateDomain: %v", err)
	}
	for _, key := range []string{"meta/ontology/category.yaml", "meta/golden/category/MDM-F-000001.json", "meta/golden/category/index.json", "meta/counter/category_seq.txt"} {
		if _, found, err := st.Get(key); err != nil || !found {
			t.Fatalf("%s 应存在：found=%v err=%v", key, found, err)
		}
	}
	for _, key := range []string{"ontology/category.yaml", "golden/category/MDM-F-000001.json", "counter/category_seq.txt"} {
		if _, found, _ := st.Get(key); found {
			t.Fatalf("旧对象 %s 应删除", key)
		}
	}
	raw, _, _ := st.Get("meta/golden/category/index.json")
	if !strings.Contains(string(raw), "accounting") {
		t.Fatalf("重建索引不含识别字段：%s", raw)
	}
	if err := runMigrateDomain("meta", []string{"category"}, nil); err != nil {
		t.Fatalf("第二次 runMigrateDomain: %v", err)
	}
}

func clearMetaPrefixEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"QTCLOUD_META_ONTOLOGY_PREFIX",
		"QTCLOUD_META_GOLDEN_PREFIX",
		"QTCLOUD_META_MAPPING_PREFIX",
		"QTCLOUD_META_COUNTER_PREFIX",
		"QTCLOUD_META_INBOX_PREFIX",
		"QTCLOUD_META_QUARANTINE_PREFIX",
	} {
		t.Setenv(key, "")
	}
}
