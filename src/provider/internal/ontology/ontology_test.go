package ontology

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleOntology = `domain: meta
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

// testdata 下 meta/pay 两域的夹具都可解析且 domain/slug/entity/id_prefix 正确。
func TestParseTestdataOntologyFixtures(t *testing.T) {
	cases := []struct {
		domain     string
		file       string
		slug       string
		entity     string
		idPrefix   string
		constraint int
	}{
		{"meta", "category.yaml", "category", "范畴", "MDM-F-", 2},
		{"meta", "ontology.yaml", "ontology", "本体", "MDM-O-", 2},
		{"meta", "golden.yaml", "golden", "黄金记录", "MDM-G-", 2},
		{"pay", "category.yaml", "category", "支付范畴", "MDM-PF-", 1},
		{"pay", "order.yaml", "order", "订单", "MDM-PO-", 1},
	}
	for _, tc := range cases {
		t.Run(tc.domain+"/"+tc.slug, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", tc.domain, "ontology", tc.file))
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			ont, err := Parse(raw)
			if err != nil {
				t.Fatalf("Parse(%s/%s): %v", tc.domain, tc.file, err)
			}
			if ont.Domain != tc.domain || ont.Slug != tc.slug || ont.Entity != tc.entity || ont.IDPrefix != tc.idPrefix {
				t.Fatalf("解析结果 = domain:%q slug:%q entity:%q id_prefix:%q", ont.Domain, ont.Slug, ont.Entity, ont.IDPrefix)
			}
			if len(ont.ConstraintRules) != tc.constraint {
				t.Fatalf("约束规则数 = %d, want %d", len(ont.ConstraintRules), tc.constraint)
			}
		})
	}
}

// 同一 slug 在不同域是两份独立本体（domain + slug 唯一定位）。
func TestParseSameSlugAcrossDomains(t *testing.T) {
	pay := strings.Replace(sampleOntology, "domain: meta", "domain: pay", 1)
	pay = strings.Replace(pay, "entity: 范畴", "entity: 支付范畴", 1)
	metaOnt, err := Parse([]byte(sampleOntology))
	if err != nil {
		t.Fatalf("Parse meta: %v", err)
	}
	payOnt, err := Parse([]byte(pay))
	if err != nil {
		t.Fatalf("Parse pay: %v", err)
	}
	if metaOnt.Domain != "meta" || payOnt.Domain != "pay" {
		t.Fatalf("domain = %q / %q", metaOnt.Domain, payOnt.Domain)
	}
	if metaOnt.Slug != "category" || payOnt.Slug != "category" {
		t.Fatalf("slug = %q / %q", metaOnt.Slug, payOnt.Slug)
	}
	if metaOnt.Entity == payOnt.Entity {
		t.Fatal("跨域同名 slug 应是两份独立本体")
	}
}

// 验收：{domain}/ontology/category.yaml 可解析出 domain、identity、attributes 与解析后的约束规则。
func TestParseValidOntology(t *testing.T) {
	ont, err := Parse([]byte(sampleOntology))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if ont.Domain != "meta" {
		t.Fatalf("Domain = %q", ont.Domain)
	}
	if ont.Slug != "category" {
		t.Fatalf("Slug = %q", ont.Slug)
	}
	if ont.Entity != "范畴" {
		t.Fatalf("Entity = %q", ont.Entity)
	}
	if ont.IDPrefix != "MDM-F-" {
		t.Fatalf("IDPrefix = %q", ont.IDPrefix)
	}
	if ont.Identity.By != "name" || ont.Identity.OnConflict != "quarantine" {
		t.Fatalf("Identity = %+v", ont.Identity)
	}
	if len(ont.Attributes) != 6 {
		t.Fatalf("Attributes 数量 = %d, want 6", len(ont.Attributes))
	}
	name := ont.Attributes["name"]
	if name.Type != "string" || !name.Required || !name.Unique {
		t.Fatalf("name = %+v", name)
	}
	label := ont.Attributes["label"]
	if label.Type != "string" || !label.Required {
		t.Fatalf("label = %+v", label)
	}
	grid := ont.Attributes["grid"]
	if grid.Type != "enum" || len(grid.Values) != 3 ||
		grid.Values[0] != "statement" || grid.Values[1] != "procedural" || grid.Values[2] != "ungridded" {
		t.Fatalf("grid = %+v", grid)
	}
	if len(ont.Constraints) != 2 || len(ont.ConstraintRules) != 2 {
		t.Fatalf("Constraints = %v, rules = %+v", ont.Constraints, ont.ConstraintRules)
	}
	cond := ont.ConstraintRules[0]
	if cond.Kind != ConstraintConditionalRequired || cond.WhenAttr != "grid" || cond.WhenValue != "ungridded" || cond.Attr != "role" {
		t.Fatalf("条件规则 = %+v", cond)
	}
	notEmpty := ont.ConstraintRules[1]
	if notEmpty.Kind != ConstraintNotEmpty || notEmpty.Attr != "label" {
		t.Fatalf("不可为空规则 = %+v", notEmpty)
	}
}

// entity 只需非空，不限定取值。
func TestParseAcceptsArbitraryNonEmptyEntity(t *testing.T) {
	raw := strings.Replace(sampleOntology, "entity: 范畴", "entity: 供应商", 1)
	ont, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("entity 非空应可解析：%v", err)
	}
	if ont.Entity != "供应商" {
		t.Fatalf("Entity = %q", ont.Entity)
	}
}

func TestParseSupportsBlockAttributes(t *testing.T) {
	raw := `domain: meta
slug: category
entity: 范畴
identity:
  by: name
  on_conflict: quarantine
id_prefix: MDM-F-
attributes:
  name:
    type: string
    required: true
    unique: true
  label:
    type: string
    required: true
constraints:
  - label 不可为空
`
	ont, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !ont.Attributes["name"].Required || !ont.Attributes["label"].Required {
		t.Fatalf("块式属性没解析出来：%+v", ont.Attributes)
	}
	if len(ont.ConstraintRules) != 1 || ont.ConstraintRules[0].Attr != "label" {
		t.Fatalf("块式约束没解析出来：%+v", ont.ConstraintRules)
	}
}

func TestParseRejectsInvalidOntology(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantSub string
	}{
		{
			name:    "entity 为空",
			raw:     strings.Replace(sampleOntology, "entity: 范畴", "entity:   ", 1),
			wantSub: "entity",
		},
		{
			name:    "domain 缺失",
			raw:     strings.Replace(sampleOntology, "domain: meta\n", "", 1),
			wantSub: "domain",
		},
		{
			name:    "domain 不合法",
			raw:     strings.Replace(sampleOntology, "domain: meta", "domain: Meta_1", 1),
			wantSub: "domain",
		},
		{
			name:    "slug 缺失",
			raw:     strings.Replace(sampleOntology, "slug: category\n", "", 1),
			wantSub: "slug",
		},
		{
			name:    "slug 不合法",
			raw:     strings.Replace(sampleOntology, "slug: category", "slug: 1_bad", 1),
			wantSub: "slug",
		},
		{
			name:    "id_prefix 缺失",
			raw:     strings.Replace(sampleOntology, "id_prefix: MDM-F-\n", "", 1),
			wantSub: "id_prefix",
		},
		{
			name:    "id_prefix 不合法",
			raw:     strings.Replace(sampleOntology, "id_prefix: MDM-F-", "id_prefix: MDM-CAT-", 1),
			wantSub: "id_prefix",
		},
		{
			name:    "identity.by 缺失",
			raw:     strings.Replace(sampleOntology, "  by: name\n", "", 1),
			wantSub: "identity.by",
		},
		{
			name: "identity.by 非 required+unique",
			raw: strings.Replace(sampleOntology,
				"  name:  {type: string, required: true, unique: true}",
				"  name:  {type: string, required: true, unique: false}", 1),
			wantSub: "required:true 且 unique:true",
		},
		{
			name:    "on_conflict 非 quarantine",
			raw:     strings.Replace(sampleOntology, "on_conflict: quarantine", "on_conflict: merge", 1),
			wantSub: "on_conflict",
		},
		{
			name:    "约束语法不合法",
			raw:     strings.Replace(sampleOntology, `  - "label 不可为空"`, `  - "label 不能空"`, 1),
			wantSub: "语法",
		},
		{
			name:    "约束指向不存在属性",
			raw:     strings.Replace(sampleOntology, `  - "label 不可为空"`, `  - "ghost 不可为空"`, 1),
			wantSub: "不存在的属性",
		},
		{
			name:    "条件属性不存在",
			raw:     strings.Replace(sampleOntology, `"grid=ungridded 时 role 必填"`, `"ghost=ungridded 时 role 必填"`, 1),
			wantSub: "不存在",
		},
		{
			name:    "条件属性不是 enum",
			raw:     strings.Replace(sampleOntology, `"grid=ungridded 时 role 必填"`, `"name=accounting 时 role 必填"`, 1),
			wantSub: "不是 enum",
		},
		{
			name:    "枚举取值不在 values",
			raw:     strings.Replace(sampleOntology, `"grid=ungridded 时 role 必填"`, `"grid=floating 时 role 必填"`, 1),
			wantSub: "枚举范围",
		},
		{
			name:    "条件目标属性不存在",
			raw:     strings.Replace(sampleOntology, `"grid=ungridded 时 role 必填"`, `"grid=ungridded 时 ghost 必填"`, 1),
			wantSub: "不存在的属性",
		},
		{
			name:    "属性类型非 string/enum/list",
			raw:     strings.Replace(sampleOntology, "role:  {type: string}", "role:  {type: integer}", 1),
			wantSub: "不支持",
		},
		{
			name:    "list 属性带 values",
			raw:     strings.Replace(sampleOntology, "role:  {type: string}", "role:  {type: list, values: [a]}", 1),
			wantSub: "list",
		},
		{
			name:    "enum 缺 values",
			raw:     strings.Replace(sampleOntology, "grid:  {type: enum, values: [statement, procedural, ungridded]}", "grid:  {type: enum}", 1),
			wantSub: "values",
		},
		{
			name:    "缺 entity",
			raw:     strings.Replace(sampleOntology, "entity: 范畴\n", "", 1),
			wantSub: "entity",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.raw))
			if err == nil {
				t.Fatal("非法本体必须报错")
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("错误信息 = %q，应说明哪条不合法（want %q）", err.Error(), tc.wantSub)
			}
		})
	}
}

func mustParse(t *testing.T) *Ontology {
	t.Helper()
	ont, err := Parse([]byte(sampleOntology))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return ont
}

func validCategoryData() map[string]any {
	return map[string]any{
		"name":  "accounting",
		"label": "财务会计",
		"grid":  "statement",
		"row":   "A",
		"col":   "1",
	}
}

// 属性校验：必填 / 类型 / 枚举 / pattern / 解析出的约束规则。
func TestValidateData(t *testing.T) {
	ont := mustParse(t)
	valid := validCategoryData()
	if v := ont.ValidateData(valid); v != nil {
		t.Fatalf("合规数据不该报错：%+v", v)
	}
	if got, ok := ont.IdentityValue(valid); !ok || got != "accounting" {
		t.Fatalf("IdentityValue = %q, %v", got, ok)
	}

	// grid=ungridded 时 role 必填；补上 role 即合法。
	ungridded := validCategoryData()
	ungridded["grid"] = "ungridded"
	if v := ont.ValidateData(ungridded); v == nil || v.Rule != "constraint" ||
		v.Reason != "grid=ungridded 时 role 必填" {
		t.Fatalf("ungridded 缺 role 应报约束：%+v", v)
	}
	ungridded["role"] = "notes"
	if v := ont.ValidateData(ungridded); v != nil {
		t.Fatalf("ungridded 带 role 应合法：%+v", v)
	}

	cases := []struct {
		name     string
		mutate   func(map[string]any)
		wantRule string
		wantSub  string
	}{
		{"label 为空", func(m map[string]any) { m["label"] = "   " }, "constraint", "label 不可为空"},
		{"label 缺失", func(m map[string]any) { delete(m, "label") }, "constraint", "label 不可为空"},
		{"required name", func(m map[string]any) { delete(m, "name") }, "required", "name 必填"},
		{"type", func(m map[string]any) { m["row"] = 1 }, "type", "row"},
		{"enum", func(m map[string]any) { m["grid"] = "其他" }, "enum", "grid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := validCategoryData()
			tc.mutate(data)
			v := ont.ValidateData(data)
			if v == nil {
				t.Fatal("违规数据必须校验失败")
			}
			if v.Rule != tc.wantRule || !strings.Contains(v.Reason, tc.wantSub) {
				t.Fatalf("Violation = %+v, want rule=%s sub=%q", v, tc.wantRule, tc.wantSub)
			}
		})
	}
}

// 可选属性的「不可为空」约束在属性校验之外真正生效。
func TestNotEmptyConstraintOnOptionalAttribute(t *testing.T) {
	raw := strings.Replace(sampleOntology,
		"label: {type: string, required: true}",
		"label: {type: string}", 1)
	ont, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	data := validCategoryData()
	delete(data, "label")
	if v := ont.ValidateData(data); v == nil || v.Rule != "constraint" || v.Reason != "label 不可为空" {
		t.Fatalf("可选属性为空应报约束：%+v", v)
	}
}

func TestValidatePattern(t *testing.T) {
	raw := `domain: meta
slug: category
entity: 范畴
identity:
  by: name
  on_conflict: quarantine
id_prefix: MDM-F-
attributes:
  name: {type: string, required: true, unique: true}
  code: {type: string, pattern: "^[A-Z]{2}[0-9]{2}$"}
`
	ont, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if v := ont.ValidateData(map[string]any{"name": "accounting", "code": "AB12"}); v != nil {
		t.Fatalf("匹配正则应合法：%+v", v)
	}
	v := ont.ValidateData(map[string]any{"name": "accounting", "code": "12345"})
	if v == nil || v.Rule != "pattern" || !strings.Contains(v.Reason, "code") {
		t.Fatalf("不匹配正则应报 pattern：%+v", v)
	}
}

// list 属性：记录里必须是字符串数组、元素非空；「不可为空」＝数组非空。
func TestValidateListType(t *testing.T) {
	raw := `domain: meta
slug: golden
entity: 黄金记录
identity:
  by: mdm_id
  on_conflict: quarantine
id_prefix: MDM-G-
attributes:
  mdm_id: {type: string, required: true, unique: true}
  sources: {type: list}
constraints:
  - "sources 不可为空"
`
	ont, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if v := ont.ValidateData(map[string]any{
		"mdm_id":  "MDM-G-000001",
		"sources": []any{"crm:C100", "erp:E200"},
	}); v != nil {
		t.Fatalf("合法 list 不该报错：%+v", v)
	}
	cases := []struct {
		name     string
		sources  any
		wantRule string
		wantSub  string
	}{
		{"空数组违约束", []any{}, "constraint", "sources 不可为空"},
		{"缺字段违约束", nil, "constraint", "sources 不可为空"},
		{"不是数组", "crm:C100", "type", "list"},
		{"元素非字符串", []any{"ok", 123}, "type", "list"},
		{"元素为空字符串", []any{"ok", "  "}, "type", "非空"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := map[string]any{"mdm_id": "MDM-G-000001"}
			if tc.sources != nil {
				data["sources"] = tc.sources
			}
			v := ont.ValidateData(data)
			if v == nil {
				t.Fatal("违规 list 必须校验失败")
			}
			if v.Rule != tc.wantRule || !strings.Contains(v.Reason, tc.wantSub) {
				t.Fatalf("Violation = %+v, want rule=%s sub=%q", v, tc.wantRule, tc.wantSub)
			}
		})
	}
}

// 只解析固定子集：relations 的内容再怪也不影响校验结果。
func TestRelationsIgnored(t *testing.T) {
	raw := strings.Replace(sampleOntology, "constraints:",
		"relations:\n  - 属于: 不存在实体: {} []\nconstraints:", 1)
	ont, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("relations 不该影响解析：%v", err)
	}
	if ont.Identity.By != "name" || len(ont.Constraints) != 2 || len(ont.ConstraintRules) != 2 {
		t.Fatalf("解析结果被 relations 影响：%+v", ont)
	}
}
