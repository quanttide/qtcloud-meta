package mdm

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-meta-provider/internal/config"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

func newMigrateEnv(t *testing.T) (store.Store, *Processor) {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Defaults()
	cfg.StoreDriver = "file"
	cfg.StorePath = dir
	st, err := store.New(store.Config{Driver: "file", Path: dir})
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	p := NewProcessor(st, LayoutFromConfig(cfg))
	p.Now = func() time.Time { return testNow }
	return st, p
}

// migrate-domain：把根下旧位置对象搬进 {domain}/，已在新位置就跳过（幂等），
// 不覆盖新对象、不注入/改写本体内容，搬完重建该域各 slug 的索引。
func TestMigrateDomainMovesObjectsIdempotentlyAndRebuildsIndex(t *testing.T) {
	st, p := newMigrateEnv(t)
	ontBytes := []byte(ontologyYAML)
	seed := map[string]string{
		"ontology/category.yaml": string(ontBytes),
		"golden/category/MDM-F-000001.json": `{
  "mdm_id": "MDM-F-000001",
  "name": "accounting",
  "label": "财务会计",
  "grid": "statement",
  "sources": [{"sys":"crm","id":"C100","synced_at":"2026-12-24T09:00:00Z"}],
  "updated_at": "2026-12-24T09:00:00Z"
}`,
		"golden/category/index.json":                 `{"stale":"MDM-F-999999"}`,
		"counter/category_seq.txt":                   "1",
		"mapping/crm/C100.json":                      `{"mdm_id":"MDM-F-000001","source_sys":"crm","source_id":"C100"}`,
		"mapping/erp/E200.json":                      `{"mdm_id":"MDM-F-000009","source_sys":"erp","source_id":"E200"}`,
		"quarantine/bad_20261224T100000Z.json":       `{"source_sys":"crm","source_id":"C9"}`,
		"quarantine/bad_20261224T100000Z.error.json": `{"rule":"constraint","reason":"label 不可为空"}`,
	}
	for key, raw := range seed {
		if err := st.Put(key, []byte(raw)); err != nil {
			t.Fatalf("seed %s: %v", key, err)
		}
	}

	res, err := p.MigrateDomain("meta", []string{"category"}, []string{"crm"})
	if err != nil {
		t.Fatalf("MigrateDomain: %v", err)
	}
	// 搬了 7 个对象：本体 1、计数器 1、黄金记录 2（记录 + 旧索引）、crm 映射 1、隔离 2。
	if res.Moved != 7 {
		t.Fatalf("Moved = %d, want 7", res.Moved)
	}
	if res.Rebuilt["category"] != 1 {
		t.Fatalf("Rebuilt = %+v, want category:1", res.Rebuilt)
	}
	for _, key := range []string{
		"meta/ontology/category.yaml",
		"meta/golden/category/MDM-F-000001.json",
		"meta/golden/category/index.json",
		"meta/counter/category_seq.txt",
		"meta/mapping/crm/C100.json",
		"meta/quarantine/bad_20261224T100000Z.json",
		"meta/quarantine/bad_20261224T100000Z.error.json",
	} {
		if _, found, err := st.Get(key); err != nil || !found {
			t.Fatalf("%s 应存在：found=%v err=%v", key, found, err)
		}
	}
	// 未在 --sources 里的来源不搬。
	if _, found, _ := st.Get("mapping/erp/E200.json"); !found {
		t.Fatal("未指定 sources 的映射不应被搬走")
	}
	if _, found, _ := st.Get("meta/mapping/erp/E200.json"); found {
		t.Fatal("未指定 sources 的映射不应出现在新域")
	}
	for _, key := range []string{
		"ontology/category.yaml",
		"golden/category/MDM-F-000001.json",
		"golden/category/index.json",
		"counter/category_seq.txt",
		"mapping/crm/C100.json",
		"quarantine/bad_20261224T100000Z.json",
		"quarantine/bad_20261224T100000Z.error.json",
	} {
		if _, found, _ := st.Get(key); found {
			t.Fatalf("旧对象 %s 应删除", key)
		}
	}
	// 本体内容原样搬运，不注入/改写 domain 字段。
	got, _, _ := st.Get("meta/ontology/category.yaml")
	if string(got) != string(ontBytes) {
		t.Fatalf("本体内容被改动：%q", got)
	}
	// 旧索引的 stale 键被重建覆盖为真实记录。
	index := map[string]any{}
	raw, _, _ := st.Get("meta/golden/category/index.json")
	if err := json.Unmarshal(raw, &index); err != nil {
		t.Fatal(err)
	}
	if index["accounting"] != "MDM-F-000001" {
		t.Fatalf("重建后 index = %v", index)
	}
	if _, stale := index["stale"]; stale {
		t.Fatalf("重建后 index 不应保留旧键：%v", index)
	}

	// 幂等：再跑一次不再搬、不覆盖新对象，索引仍重建成功。
	res2, err := p.MigrateDomain("meta", []string{"category"}, []string{"crm"})
	if err != nil {
		t.Fatalf("第二次 MigrateDomain: %v", err)
	}
	if res2.Moved != 0 {
		t.Fatalf("第二次 Moved = %d, want 0", res2.Moved)
	}
	if res2.Rebuilt["category"] != 1 {
		t.Fatalf("第二次 Rebuilt = %+v", res2.Rebuilt)
	}
}

// 跨域同名 slug 共存：两个域各一份 category 本体，各自消费 inbox、各自对象与计数。
func TestCrossDomainSameSlugCoexist(t *testing.T) {
	st, p := newMigrateEnv(t)
	if err := st.Put("meta/ontology/category.yaml", []byte(ontologyYAML)); err != nil {
		t.Fatal(err)
	}
	payYAML := strings.Replace(strings.Replace(ontologyYAML, "domain: meta", "domain: pay", 1), "id_prefix: MDM-F-", "id_prefix: MDM-PF-", 1)
	if err := st.Put("pay/ontology/category.yaml", []byte(payYAML)); err != nil {
		t.Fatal(err)
	}
	inbox := inboxPayload("crm", "C100", "2026-12-24T09:00:00Z", validData("accounting", "财务会计"))
	raw, _ := json.Marshal(inbox)
	if err := st.Put("inbox/a.json", raw); err != nil {
		t.Fatal(err)
	}
	if res, err := p.Process("meta", "category"); err != nil || res.Created != 1 {
		t.Fatalf("meta Process res=%+v err=%v", res, err)
	}
	if _, found, _ := st.Get("pay/golden/category/index.json"); found {
		t.Fatal("meta 消费不应写 pay 域对象")
	}
	if err := st.Put("inbox/b.json", raw); err != nil {
		t.Fatal(err)
	}
	if res, err := p.Process("pay", "category"); err != nil || res.Created != 1 {
		t.Fatalf("pay Process res=%+v err=%v", res, err)
	}
	metaRaw, found, _ := st.Get("meta/golden/category/MDM-F-000001.json")
	if !found || !strings.Contains(string(metaRaw), "MDM-F-000001") {
		t.Fatalf("meta 记录 = %s found=%v", metaRaw, found)
	}
	payRaw, found, _ := st.Get("pay/golden/category/MDM-PF-000001.json")
	if !found || !strings.Contains(string(payRaw), "MDM-PF-000001") {
		t.Fatalf("pay 记录 = %s found=%v", payRaw, found)
	}
	objs, err := st.List("meta/mapping/")
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0)
	for _, o := range objs {
		if !strings.HasSuffix(o.Key, "/") {
			keys = append(keys, o.Key)
		}
	}
	sort.Strings(keys)
	if len(keys) != 1 || keys[0] != "meta/mapping/crm/C100.json" {
		t.Fatalf("meta mapping = %v", keys)
	}
}
