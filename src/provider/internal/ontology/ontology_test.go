package ontology

import (
	"strings"
	"testing"
)

const sampleOntology = `entity: 客户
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

// 验收：ontology/customer.yaml 可解析出 identity、attributes、两条白名单 constraints；
// relations 保留但不解析。
func TestParseValidOntology(t *testing.T) {
	ont, err := Parse([]byte(sampleOntology))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if ont.Entity != "客户" {
		t.Fatalf("Entity = %q", ont.Entity)
	}
	if ont.Identity.By != "credit_code" || ont.Identity.OnConflict != "quarantine" {
		t.Fatalf("Identity = %+v", ont.Identity)
	}
	if len(ont.Attributes) != 4 {
		t.Fatalf("Attributes 数量 = %d, want 4", len(ont.Attributes))
	}
	cc := ont.Attributes["credit_code"]
	if cc.Type != "string" || !cc.Required || !cc.Unique {
		t.Fatalf("credit_code = %+v", cc)
	}
	ct := ont.Attributes["cust_type"]
	if ct.Type != "enum" || len(ct.Values) != 2 || ct.Values[0] != "企业" || ct.Values[1] != "个人" {
		t.Fatalf("cust_type = %+v", ct)
	}
	phone := ont.Attributes["phone"]
	if phone.Type != "string" || phone.Pattern != "^1[0-9]{10}$" || phone.re == nil {
		t.Fatalf("phone = %+v", phone)
	}
	if len(ont.Constraints) != 2 || ont.Constraints[0] != ConstraintEnterpriseCreditCode || ont.Constraints[1] != ConstraintNameNotEmpty {
		t.Fatalf("Constraints = %v", ont.Constraints)
	}
}

func TestParseSupportsBlockAttributes(t *testing.T) {
	raw := `entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code:
    type: string
    required: true
    unique: true
  name:
    type: string
    required: true
constraints:
  - cust_type=企业 时 credit_code 必填
  - name 不可为空
`
	ont, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !ont.Attributes["credit_code"].Required || !ont.Attributes["name"].Required {
		t.Fatalf("块式属性没解析出来：%+v", ont.Attributes)
	}
}

func TestParseRejectsInvalidOntology(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantSub string
	}{
		{
			name:    "entity 非客户",
			raw:     strings.Replace(sampleOntology, "entity: 客户", "entity: 供应商", 1),
			wantSub: "entity",
		},
		{
			name:    "identity.by 缺失",
			raw:     strings.Replace(sampleOntology, "  by: credit_code\n", "", 1),
			wantSub: "identity.by",
		},
		{
			name: "identity.by 非 required+unique",
			raw: strings.Replace(sampleOntology,
				"  credit_code: {type: string, required: true, unique: true}",
				"  credit_code: {type: string, required: true, unique: false}", 1),
			wantSub: "required:true 且 unique:true",
		},
		{
			name:    "on_conflict 非 quarantine",
			raw:     strings.Replace(sampleOntology, "on_conflict: quarantine", "on_conflict: merge", 1),
			wantSub: "on_conflict",
		},
		{
			name:    "非白名单 constraint",
			raw:     strings.Replace(sampleOntology, "  - \"name 不可为空\"", "  - \"phone 必填\"", 1),
			wantSub: "非白名单",
		},
		{
			name:    "属性类型非 string/enum",
			raw:     strings.Replace(sampleOntology, "phone:        {type: string", "phone:        {type: integer", 1),
			wantSub: "不支持",
		},
		{
			name:    "enum 缺 values",
			raw:     strings.Replace(sampleOntology, "cust_type:    {type: enum, values: [企业, 个人]}", "cust_type:    {type: enum}", 1),
			wantSub: "values",
		},
		{
			name:    "缺 entity",
			raw:     strings.Replace(sampleOntology, "entity: 客户\n", "", 1),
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

// 属性校验：必填 / 类型 / 枚举 / pattern / 两条白名单约束。
func TestValidateData(t *testing.T) {
	ont := mustParse(t)
	valid := map[string]any{
		"credit_code": "91310000MA1KXXXX",
		"name":        "某某科技有限公司",
		"cust_type":   "企业",
		"phone":       "13800000000",
	}
	if v := ont.ValidateData(valid); v != nil {
		t.Fatalf("合规数据不该报错：%+v", v)
	}
	if got, ok := ont.IdentityValue(valid); !ok || got != "91310000MA1KXXXX" {
		t.Fatalf("IdentityValue = %q, %v", got, ok)
	}

	cases := []struct {
		name     string
		mutate   func(map[string]any)
		wantRule string
		wantSub  string
	}{
		{"required name", func(m map[string]any) { delete(m, "name") }, "required", "name 不可为空"},
		{"required credit_code", func(m map[string]any) { delete(m, "credit_code") }, "required", "credit_code"},
		{"type", func(m map[string]any) { m["phone"] = 13800000000 }, "type", "phone"},
		{"enum", func(m map[string]any) { m["cust_type"] = "其他" }, "enum", "cust_type"},
		{"pattern", func(m map[string]any) { m["phone"] = "2380000000" }, "pattern", "phone"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := map[string]any{}
			for k, v := range valid {
				data[k] = v
			}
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

	// 两条白名单约束单独验证：把 credit_code / name 设为可选，让约束分支真正走到。
	constraintOnt := `entity: 客户
identity:
  by: tax_id
  on_conflict: quarantine
attributes:
  tax_id: {type: string, required: true, unique: true}
  credit_code: {type: string}
  name: {type: string}
  cust_type: {type: enum, values: [企业, 个人]}
constraints:
  - "cust_type=企业 时 credit_code 必填"
  - "name 不可为空"
`
	ont2, err := Parse([]byte(constraintOnt))
	if err != nil {
		t.Fatalf("Parse constraint ontology: %v", err)
	}
	v := ont2.ValidateData(map[string]any{
		"tax_id": "T-1", "name": "某公司", "cust_type": "企业", "credit_code": "",
	})
	if v == nil || v.Rule != "constraint" || v.Reason != ConstraintEnterpriseCreditCode {
		t.Fatalf("企业缺 credit_code 应报白名单约束：%+v", v)
	}
	v = ont2.ValidateData(map[string]any{
		"tax_id": "T-1", "name": "   ", "cust_type": "个人", "credit_code": "C-1",
	})
	if v == nil || v.Rule != "constraint" || v.Reason != ConstraintNameNotEmpty {
		t.Fatalf("name 为空应报白名单约束：%+v", v)
	}
}

// 只解析固定子集：relations 的内容再怪也不影响校验结果。
func TestRelationsIgnored(t *testing.T) {
	raw := strings.Replace(sampleOntology, "relations:\n  - 隶属于: 客户",
		"relations:\n  - 隶属于: 不存在实体: {} []", 1)
	ont, err := Parse([]byte(raw))
	if err != nil {
		t.Fatalf("relations 不该影响解析：%v", err)
	}
	if ont.Identity.By != "credit_code" || len(ont.Constraints) != 2 {
		t.Fatalf("解析结果被 relations 影响：%+v", ont)
	}
}
