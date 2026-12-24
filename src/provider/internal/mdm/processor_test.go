package mdm

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-meta-provider/internal/config"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

const ontologyYAML = `domain: meta
slug: category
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

var testNow = time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)

type env struct {
	t    *testing.T
	st   store.Store
	proc *Processor
	cfg  *config.Config
	now  time.Time
}

func newEnv(t *testing.T) *env {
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
	now := testNow
	p.Now = func() time.Time { return now }
	e := &env{t: t, st: st, proc: p, cfg: cfg, now: now}
	if err := st.Put("meta/ontology/category.yaml", []byte(ontologyYAML)); err != nil {
		t.Fatalf("put ontology: %v", err)
	}
	return e
}

func (e *env) putInbox(name string, payload any) {
	e.t.Helper()
	var raw []byte
	switch v := payload.(type) {
	case string:
		raw = []byte(v)
	default:
		var err error
		raw, err = json.Marshal(payload)
		if err != nil {
			e.t.Fatalf("marshal inbox: %v", err)
		}
	}
	if err := e.st.Put(e.proc.layout.InboxPrefix+name, raw); err != nil {
		e.t.Fatalf("put inbox: %v", err)
	}
}

func inboxPayload(sys, id, syncedAt string, data map[string]any) map[string]any {
	return map[string]any{
		"source_sys": sys,
		"source_id":  id,
		"synced_at":  syncedAt,
		"data":       data,
	}
}

func validData(name, label string) map[string]any {
	return map[string]any{
		"name":  name,
		"label": label,
		"grid":  "statement",
		"row":   "A",
		"col":   "1",
	}
}

func (e *env) getJSON(key string) map[string]any {
	e.t.Helper()
	raw, found, err := e.st.Get(key)
	if err != nil {
		e.t.Fatalf("Get %s: %v", key, err)
	}
	if !found {
		e.t.Fatalf("对象不存在：%s", key)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		e.t.Fatalf("解析 %s: %v（%s）", key, err, raw)
	}
	return m
}

func (e *env) mustExist(key string) []byte {
	e.t.Helper()
	raw, found, err := e.st.Get(key)
	if err != nil || !found {
		e.t.Fatalf("对象 %s 应存在：found=%v err=%v", key, found, err)
	}
	return raw
}

func (e *env) mustMissing(key string) {
	e.t.Helper()
	raw, found, err := e.st.Get(key)
	if err != nil {
		e.t.Fatalf("Get %s: %v", key, err)
	}
	if found {
		e.t.Fatalf("对象 %s 不应存在：%s", key, raw)
	}
}

func (e *env) goldenKeys() []string {
	e.t.Helper()
	objs, err := e.st.List(e.proc.layout.DomainPrefix("meta") + e.proc.layout.GoldenPrefix)
	if err != nil {
		e.t.Fatalf("List golden: %v", err)
	}
	var keys []string
	for _, o := range objs {
		if strings.HasSuffix(o.Key, ".json") && !strings.HasSuffix(o.Key, "/index.json") {
			keys = append(keys, o.Key)
		}
	}
	return keys
}

func (e *env) quarantineKeys() (data, errs []string) {
	e.t.Helper()
	objs, err := e.st.List(e.proc.layout.QuarantinePrefixFor("meta"))
	if err != nil {
		e.t.Fatalf("List quarantine: %v", err)
	}
	for _, o := range objs {
		if strings.HasSuffix(o.Key, "/") {
			continue
		}
		if strings.HasSuffix(o.Key, ".error.json") {
			errs = append(errs, o.Key)
		} else {
			data = append(data, o.Key)
		}
	}
	return data, errs
}

// 验收：合规数据投递 → 生成黄金记录 + index + mapping + counter，删 inbox。
func TestProcessValidCreatesGoldenIndexMapping(t *testing.T) {
	e := newEnv(t)
	e.putInbox("a.json", inboxPayload("crm", "C100", "2026-12-24T09:00:00Z", validData("accounting", "财务会计")))

	res, err := e.proc.Process("meta", "category")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if res.Processed != 1 || res.Created != 1 || res.Merged != 0 || res.Quarantined != 0 {
		t.Fatalf("Result = %+v", res)
	}
	e.mustMissing("inbox/a.json")
	e.mustMissing("meta/golden/category/index.json.tmp")

	mapping := e.getJSON("meta/mapping/crm/C100.json")
	if mapping["mdm_id"] != "MDM-F-000001" || mapping["source_sys"] != "crm" || mapping["source_id"] != "C100" {
		t.Fatalf("mapping = %v", mapping)
	}
	golden := e.getJSON("meta/golden/category/MDM-F-000001.json")
	if golden["mdm_id"] != "MDM-F-000001" || golden["name"] != "accounting" || golden["label"] != "财务会计" {
		t.Fatalf("golden = %v", golden)
	}
	if golden["updated_at"] != "2026-12-24T10:00:00Z" {
		t.Fatalf("updated_at = %v", golden["updated_at"])
	}
	sources, _ := golden["sources"].([]any)
	if len(sources) != 1 {
		t.Fatalf("sources = %v", golden["sources"])
	}
	src := sources[0].(map[string]any)
	if src["sys"] != "crm" || src["id"] != "C100" || src["synced_at"] != "2026-12-24T09:00:00Z" {
		t.Fatalf("source = %v", src)
	}
	index := e.getJSON("meta/golden/category/index.json")
	if index["accounting"] != "MDM-F-000001" {
		t.Fatalf("index = %v", index)
	}
	raw, found, err := e.st.Get("meta/counter/category_seq.txt")
	if err != nil || !found || string(raw) != "1" {
		t.Fatalf("counter = %q found=%v err=%v", raw, found, err)
	}
	if len(e.goldenKeys()) != 1 {
		t.Fatalf("黄金记录数 = %d, want 1", len(e.goldenKeys()))
	}
}

// 验收：同识别字段数据投递 → 命中合并，不产生新记录；非空覆盖旧值、空值不覆盖。
func TestSameIdentityMergesWithoutNewRecord(t *testing.T) {
	e := newEnv(t)
	e.putInbox("a.json", inboxPayload("crm", "C100", "2026-12-24T09:00:00Z", validData("accounting", "旧名称")))
	if res, err := e.proc.Process("meta", "category"); err != nil || res.Created != 1 {
		t.Fatalf("首次 Process res=%+v err=%v", res, err)
	}

	e.putInbox("b.json", inboxPayload("erp", "E200", "2026-12-24T09:30:00Z", map[string]any{
		"name":  "accounting",
		"label": "新名称",
		"grid":  "statement",
		"row":   "A",
		"col":   "",
	}))
	res, err := e.proc.Process("meta", "category")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if res.Created != 0 || res.Merged != 1 || res.Quarantined != 0 {
		t.Fatalf("Result = %+v", res)
	}
	if keys := e.goldenKeys(); len(keys) != 1 || keys[0] != "meta/golden/category/MDM-F-000001.json" {
		t.Fatalf("同识别字段不应新建记录：%v", keys)
	}
	golden := e.getJSON("meta/golden/category/MDM-F-000001.json")
	if golden["label"] != "新名称" {
		t.Fatalf("非空新值应覆盖旧值：%v", golden["label"])
	}
	if golden["col"] != "1" {
		t.Fatalf("空值不应覆盖旧值：%v", golden["col"])
	}
	sources := golden["sources"].([]any)
	if len(sources) != 2 {
		t.Fatalf("sources 应追加到 2 条：%v", sources)
	}
	if got := e.getJSON("meta/mapping/erp/E200.json"); got["mdm_id"] != "MDM-F-000001" {
		t.Fatalf("第二来源 mapping = %v", got)
	}
	raw, _, _ := e.st.Get("meta/counter/category_seq.txt")
	if string(raw) != "1" {
		t.Fatalf("counter 不应递增：%q", raw)
	}
}

// 验收：同一 source_sys + source_id 重复投递 → 不产生重复黄金记录，来源去重更新。
func TestRepeatSourceSysIDIsIdempotent(t *testing.T) {
	e := newEnv(t)
	e.putInbox("a.json", inboxPayload("crm", "C101", "2026-12-24T09:00:00Z", validData("journal", "首投")))
	if _, err := e.proc.Process("meta", "category"); err != nil {
		t.Fatalf("Process: %v", err)
	}
	e.putInbox("a2.json", inboxPayload("crm", "C101", "2026-12-24T11:00:00Z", validData("journal", "重投")))
	res, err := e.proc.Process("meta", "category")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if res.Created != 0 || res.Merged != 1 {
		t.Fatalf("Result = %+v", res)
	}
	if keys := e.goldenKeys(); len(keys) != 1 {
		t.Fatalf("重复投递不得产生重复黄金记录：%v", keys)
	}
	golden := e.getJSON("meta/golden/category/MDM-F-000001.json")
	if golden["label"] != "重投" {
		t.Fatalf("label = %v", golden["label"])
	}
	sources := golden["sources"].([]any)
	if len(sources) != 1 {
		t.Fatalf("sources 应按 sys+id 去重：%v", sources)
	}
	src := sources[0].(map[string]any)
	if src["synced_at"] != "2026-12-24T11:00:00Z" {
		t.Fatalf("已存在来源应更新 synced_at：%v", src)
	}
	raw, _, _ := e.st.Get("meta/counter/category_seq.txt")
	if string(raw) != "1" {
		t.Fatalf("counter = %q, want 1", raw)
	}
}

// 验收：违反必填/类型/枚举/约束 → 进入 quarantine 并附 error.json，删 inbox。
func TestViolationsQuarantined(t *testing.T) {
	cases := []struct {
		name     string
		payload  any
		wantRule string
	}{
		{"required", inboxPayload("crm", "C1", "2026-12-24T09:00:00Z", map[string]any{
			"label": "某范畴", "grid": "statement",
		}), "required"},
		{"type", inboxPayload("crm", "C2", "2026-12-24T09:00:00Z", map[string]any{
			"name": "cat-type", "label": "某范畴", "grid": "statement", "row": 123,
		}), "type"},
		{"enum", inboxPayload("crm", "C3", "2026-12-24T09:00:00Z", map[string]any{
			"name": "cat-enum", "label": "某范畴", "grid": "外星人",
		}), "enum"},
		{"constraint", inboxPayload("crm", "C4", "2026-12-24T09:00:00Z", map[string]any{
			"name": "cat-un", "label": "某范畴", "grid": "ungridded",
		}), "constraint"},
		{"invalid_json", "{not-json", "invalid_json"},
		{"missing source_id", map[string]any{"source_sys": "crm", "data": validData("X", "Y")}, "required"},
		{"bad source_sys format", inboxPayload("crm/../x", "C6", "2026-12-24T09:00:00Z", validData("X", "Y")), "format"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			e.putInbox("bad.json", tc.payload)
			res, err := e.proc.Process("meta", "category")
			if err != nil {
				t.Fatalf("Process: %v", err)
			}
			if res.Quarantined != 1 || res.Created != 0 {
				t.Fatalf("Result = %+v", res)
			}
			e.mustMissing("inbox/bad.json")
			if len(e.goldenKeys()) != 0 {
				t.Fatalf("隔离数据不得产生黄金记录：%v", e.goldenKeys())
			}
			dataKeys, errKeys := e.quarantineKeys()
			if len(dataKeys) != 1 || len(errKeys) != 1 {
				t.Fatalf("隔离对象 = %v / %v", dataKeys, errKeys)
			}
			if !strings.HasPrefix(dataKeys[0], "meta/quarantine/bad_20261224T100000Z") {
				t.Fatalf("隔离对象命名 = %q", dataKeys[0])
			}
			if !strings.HasSuffix(errKeys[0], ".error.json") {
				t.Fatalf("错误对象命名 = %q", errKeys[0])
			}
			errObj := e.getJSON(errKeys[0])
			if errObj["source_object"] != "inbox/bad.json" || errObj["rule"] != tc.wantRule {
				t.Fatalf("error.json = %v, want rule=%s", errObj, tc.wantRule)
			}
			if errObj["failed_at"] != "2026-12-24T10:00:00Z" || errObj["reason"] == "" {
				t.Fatalf("error.json 缺时间或原因：%v", errObj)
			}
		})
	}
}

// 解析出的两条约束规则在记录校验时生效并触发 quarantine。
func TestParsedConstraintRulesQuarantine(t *testing.T) {
	cases := []struct {
		name     string
		data     map[string]any
		wantRule string
	}{
		{
			name:     "条件命中缺目标属性",
			data:     map[string]any{"name": "cat-cond", "label": "某范畴", "grid": "ungridded"},
			wantRule: "grid=ungridded 时 role 必填",
		},
		{
			name:     "值为空违约束",
			data:     map[string]any{"name": "cat-empty", "label": "   ", "grid": "statement"},
			wantRule: "label 不可为空",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			e.putInbox("w.json", inboxPayload("crm", "W1", "2026-12-24T09:00:00Z", tc.data))
			res, err := e.proc.Process("meta", "category")
			if err != nil {
				t.Fatalf("Process: %v", err)
			}
			if res.Quarantined != 1 {
				t.Fatalf("Result = %+v", res)
			}
			_, errKeys := e.quarantineKeys()
			if len(errKeys) != 1 {
				t.Fatalf("缺少 error.json：%v", errKeys)
			}
			errObj := e.getJSON(errKeys[0])
			if errObj["rule"] != "constraint" || errObj["reason"] != tc.wantRule {
				t.Fatalf("error.json = %v", errObj)
			}
		})
	}
}

// 验收：mapping 与识别字段冲突 → quarantine（不动黄金记录与映射）。
func TestMappingConflictQuarantined(t *testing.T) {
	e := newEnv(t)
	if err := e.st.Put("meta/mapping/crm/C200.json", []byte(`{"mdm_id":"MDM-F-000009","source_sys":"crm","source_id":"C200"}`)); err != nil {
		t.Fatal(err)
	}
	if err := e.st.Put("meta/golden/category/MDM-F-000009.json", []byte(`{
  "mdm_id": "MDM-F-000009",
  "name": "management",
  "label": "已存在范畴",
  "grid": "statement",
  "sources": [{"sys":"crm","id":"C200","synced_at":"2026-12-23T09:00:00Z"}],
  "updated_at": "2026-12-23T09:00:00Z"
}`)); err != nil {
		t.Fatal(err)
	}
	e.putInbox("conflict.json", inboxPayload("crm", "C200", "2026-12-24T09:00:00Z", validData("accounting", "新范畴")))
	res, err := e.proc.Process("meta", "category")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if res.Quarantined != 1 || res.Created != 0 || res.Merged != 0 {
		t.Fatalf("Result = %+v", res)
	}
	e.mustMissing("inbox/conflict.json")
	_, errKeys := e.quarantineKeys()
	if len(errKeys) != 1 {
		t.Fatalf("缺少 error.json：%v", errKeys)
	}
	errObj := e.getJSON(errKeys[0])
	if errObj["rule"] != "conflict" || !strings.Contains(errObj["reason"].(string), "name") {
		t.Fatalf("error.json = %v", errObj)
	}
	golden := e.getJSON("meta/golden/category/MDM-F-000009.json")
	if golden["name"] != "management" || golden["label"] != "已存在范畴" {
		t.Fatalf("冲突时黄金记录不应被改：%v", golden)
	}
}

// 验收：mapping 占位后中断，重试可补建黄金记录且不新取号（counter 不增/不建）。
func TestMappingPlaceholderRetryRebuildsGoldenWithoutNewNumber(t *testing.T) {
	e := newEnv(t)
	if err := e.st.Put("meta/mapping/crm/C300.json", []byte(`{"mdm_id":"MDM-F-000007","source_sys":"crm","source_id":"C300"}`)); err != nil {
		t.Fatal(err)
	}
	e.putInbox("retry.json", inboxPayload("crm", "C300", "2026-12-24T09:00:00Z", validData("ledger", "补建范畴")))
	res, err := e.proc.Process("meta", "category")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if res.Created != 1 || res.Quarantined != 0 {
		t.Fatalf("Result = %+v", res)
	}
	e.mustMissing("inbox/retry.json")
	golden := e.getJSON("meta/golden/category/MDM-F-000007.json")
	if golden["mdm_id"] != "MDM-F-000007" || golden["name"] != "ledger" {
		t.Fatalf("补建黄金记录不对：%v", golden)
	}
	if _, found, err := e.st.Get("meta/counter/category_seq.txt"); err != nil || found {
		t.Fatalf("补建不应新取号/写 counter：found=%v err=%v", found, err)
	}
	index := e.getJSON("meta/golden/category/index.json")
	if index["ledger"] != "MDM-F-000007" {
		t.Fatalf("补建后 index = %v", index)
	}
	if keys := e.goldenKeys(); len(keys) != 1 || keys[0] != "meta/golden/category/MDM-F-000007.json" {
		t.Fatalf("黄金记录 = %v", keys)
	}
}

// 验收：relations 不参与计算，不影响处理结果。
func TestRelationsDoNotAffectProcessing(t *testing.T) {
	e := newEnv(t)
	raw := strings.Replace(ontologyYAML, "constraints:",
		"relations:\n  - 属于: 不存在实体: {} []\n  - 关联: [a, b]\nconstraints:", 1)
	if err := e.st.Put("meta/ontology/category.yaml", []byte(raw)); err != nil {
		t.Fatal(err)
	}
	e.putInbox("r.json", inboxPayload("crm", "C400", "2026-12-24T09:00:00Z", validData("profit", "利润表")))
	res, err := e.proc.Process("meta", "category")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if res.Created != 1 || res.Quarantined != 0 {
		t.Fatalf("Result = %+v", res)
	}
	golden := e.getJSON("meta/golden/category/MDM-F-000001.json")
	if golden["name"] != "profit" {
		t.Fatalf("golden = %v", golden)
	}
	if _, ok := golden["relations"]; ok {
		t.Fatalf("relations 不应参与计算/写入：%v", golden)
	}
}

// 验收：index.json 损坏时停止消费；rebuild-index 可从黄金前缀重建。
func TestCorruptIndexStopsConsumptionAndRebuildRestores(t *testing.T) {
	e := newEnv(t)
	e.putInbox("a.json", inboxPayload("crm", "C100", "2026-12-24T09:00:00Z", validData("cat-a", "第一家")))
	if _, err := e.proc.Process("meta", "category"); err != nil {
		t.Fatalf("首次 Process: %v", err)
	}

	// 另一条新 inbox 等着处理；把 index 弄坏后应停止消费、不移动它。
	e.putInbox("b.json", inboxPayload("crm", "C200", "2026-12-24T09:30:00Z", validData("cat-b", "第二家")))
	if err := e.st.Put("meta/golden/category/index.json", []byte(`{"cat-a":`)); err != nil {
		t.Fatal(err)
	}
	res, err := e.proc.Process("meta", "category")
	if err == nil || !strings.Contains(err.Error(), "索引") {
		t.Fatalf("索引损坏必须报错停止消费：res=%+v err=%v", res, err)
	}
	e.mustExist("inbox/b.json")
	if len(e.goldenKeys()) != 1 {
		t.Fatalf("停止消费时不得新增记录：%v", e.goldenKeys())
	}
	if dataKeys, errKeys := e.quarantineKeys(); len(dataKeys) != 0 || len(errKeys) != 0 {
		t.Fatalf("索引损坏不应把 inbox 送隔离区：%v / %v", dataKeys, errKeys)
	}

	n, err := e.proc.RebuildIndex("meta", "category")
	if err != nil {
		t.Fatalf("RebuildIndex: %v", err)
	}
	if n != 1 {
		t.Fatalf("重建记录数 = %d, want 1", n)
	}
	index := e.getJSON("meta/golden/category/index.json")
	if index["cat-a"] != "MDM-F-000001" {
		t.Fatalf("重建后 index = %v", index)
	}

	res, err = e.proc.Process("meta", "category")
	if err != nil {
		t.Fatalf("重建后 Process: %v", err)
	}
	if res.Created != 1 || res.Quarantined != 0 {
		t.Fatalf("重建后应继续消费：%+v", res)
	}
	index = e.getJSON("meta/golden/category/index.json")
	if index["cat-a"] != "MDM-F-000001" || index["cat-b"] != "MDM-F-000002" {
		t.Fatalf("重建后继续消费的 index = %v", index)
	}
	e.mustMissing("inbox/b.json")
}

// 本体无效：停止消费、不动 inbox、不写隔离区，报错说明哪条不合法。
func TestInvalidOntologyStopsConsumptionWithoutMovingInbox(t *testing.T) {
	e := newEnv(t)
	bad := strings.Replace(ontologyYAML, "slug: category\n", "", 1)
	if err := e.st.Put("meta/ontology/category.yaml", []byte(bad)); err != nil {
		t.Fatal(err)
	}
	e.putInbox("a.json", inboxPayload("crm", "C100", "2026-12-24T09:00:00Z", validData("accounting", "财务会计")))
	_, err := e.proc.Process("meta", "category")
	if err == nil || !strings.Contains(err.Error(), "slug") {
		t.Fatalf("本体无效必须报错并说明哪条不合法：%v", err)
	}
	e.mustExist("inbox/a.json")
	if dataKeys, errKeys := e.quarantineKeys(); len(dataKeys) != 0 || len(errKeys) != 0 {
		t.Fatalf("本体无效不得移动 inbox 到隔离区：%v / %v", dataKeys, errKeys)
	}
	if len(e.goldenKeys()) != 0 {
		t.Fatalf("本体无效不得产生记录：%v", e.goldenKeys())
	}
}

// 同一轮多个 inbox 按对象名排序串行处理，分配稳定序号。
func TestProcessSerialInKeyOrder(t *testing.T) {
	e := newEnv(t)
	e.putInbox("b.json", inboxPayload("crm", "CB", "2026-12-24T09:00:00Z", validData("cat-b", "乙")))
	e.putInbox("a.json", inboxPayload("crm", "CA", "2026-12-24T09:00:00Z", validData("cat-a", "甲")))
	res, err := e.proc.Process("meta", "category")
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if res.Created != 2 || res.Processed != 2 {
		t.Fatalf("Result = %+v", res)
	}
	if got := e.getJSON("meta/mapping/crm/CA.json")["mdm_id"]; got != "MDM-F-000001" {
		t.Fatalf("a.json 应先处理分配 1：%v", got)
	}
	if got := e.getJSON("meta/mapping/crm/CB.json")["mdm_id"]; got != "MDM-F-000002" {
		t.Fatalf("b.json 应分配 2：%v", got)
	}
}
