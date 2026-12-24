// Package ontology 解析本体文件（固定子集）并按本体校验数据。
//
// 只解析 docs/dev-guide/provider.md 第 4 节规定的子集：
//   - domain 必填，仅允许 [a-z][a-z0-9-]*；domain + slug 唯一定位一份本体；
//   - slug 必填，仅允许 [a-z][a-z0-9-]*（域内唯一，对象键与路径段）；
//   - entity 非空即可（不限定取值）；
//   - id_prefix 必填，匹配 ^MDM-[A-Z]{1,2}-$；
//   - identity.by 必须指向 attributes 中 required:true 且 unique:true 的字段；
//   - identity.on_conflict 仅支持 quarantine；
//   - attributes 的 type 支持 string / enum / list，支持的属性键：
//     type、required、unique、pattern、values；list 只写 type，不带 values；
//   - constraints 支持两类通用语法：
//     「<属性> 不可为空」与「<enum属性>=<取值> 时 <属性> 必填」；
//     本体校验时解析并核对属性/枚举取值，记录校验时执行规则；list 值的
//     「不可为空」指字符串数组非空；
//   - relations 保留但不解析、不参与计算。
//
// 本体每次处理与每次 HTTP 读写请求都从对象存储重新读取，不在进程内缓存。
package ontology

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ConstraintKind 是约束规则的类型。
type ConstraintKind string

const (
	// ConstraintNotEmpty 表示「<属性> 不可为空」。
	ConstraintNotEmpty ConstraintKind = "not_empty"
	// ConstraintConditionalRequired 表示「<enum属性>=<取值> 时 <属性> 必填」。
	ConstraintConditionalRequired ConstraintKind = "conditional_required"
)

// ConstraintRule 是解析后的约束规则。
type ConstraintRule struct {
	Raw       string
	Kind      ConstraintKind
	Attr      string // 目标属性
	WhenAttr  string // 条件属性（仅 conditional_required）
	WhenValue string // 条件取值（仅 conditional_required）
}

var (
	domainPattern           = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	slugPattern             = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	idPrefixPattern         = regexp.MustCompile(`^MDM-[A-Z]{1,2}-$`)
	reConstraintNotEmpty    = regexp.MustCompile(`^(\S+)\s+不可为空$`)
	reConstraintConditional = regexp.MustCompile(`^(\S+?)\s*=\s*(\S+)\s+时\s+(\S+)\s+必填$`)
)

const (
	constraintSyntaxHint           = "仅支持「<属性> 不可为空」或「<enum属性>=<取值> 时 <属性> 必填」"
	constraintInvalidSyntaxMessage = "本体无效：constraint %q 语法不合法（%s）"
)

// IdentityRule 是本体里的识别规则。
type IdentityRule struct {
	By         string
	OnConflict string
}

// Attribute 是一个属性定义；Pattern 为未编译原文，re 为编译结果。
type Attribute struct {
	Name     string
	Type     string // string / enum
	Required bool
	Unique   bool
	Pattern  string
	Values   []string

	re *regexp.Regexp
}

// Ontology 是解析并校验通过的本体。
type Ontology struct {
	Domain         string
	Slug           string
	Entity         string
	Identity       IdentityRule
	IDPrefix       string
	Attributes     map[string]Attribute
	AttributeOrder []string // 保持 YAML 中的声明顺序，校验顺序稳定
	Constraints    []string
	// ConstraintRules 是 Constraints 解析出的规则，记录校验时逐条执行。
	ConstraintRules []ConstraintRule
}

// Violation 是一次数据校验失败的规则与原因，直接映射到 quarantine 的 error.json。
type Violation struct {
	Rule   string
	Reason string
}

func (v *Violation) Error() string { return v.Reason }

type yamlLine struct {
	num    int
	indent int
	text   string
}

// ValidDomain 报告域名是否合法（仅允许 [a-z][a-z0-9-]*）。
func ValidDomain(domain string) bool { return domainPattern.MatchString(domain) }

// Parse 解析并校验本体文件；任何一条不合法都返回说明哪条不合法的错误。
func Parse(raw []byte) (*Ontology, error) {
	lines, err := splitYAMLLines(raw)
	if err != nil {
		return nil, err
	}
	ont := &Ontology{
		Attributes: map[string]Attribute{},
	}
	seenEntity := false
	seenDomain := false
	seenSlug := false
	seenIDPrefix := false
	seenIdentity := false
	seenAttributes := false

	i := 0
	for i < len(lines) {
		ln := lines[i]
		if ln.indent != 0 {
			return nil, fmt.Errorf("本体第 %d 行缩进不合法", ln.num)
		}
		key, val, ok := splitKV(ln.text)
		if !ok {
			return nil, fmt.Errorf("本体第 %d 行不是 key: value：%q", ln.num, ln.text)
		}
		i++
		switch key {
		case "domain":
			ont.Domain = parseScalar(val)
			seenDomain = true
		case "slug":
			ont.Slug = parseScalar(val)
			seenSlug = true
		case "entity":
			ont.Entity = parseScalar(val)
			seenEntity = true
		case "id_prefix":
			ont.IDPrefix = parseScalar(val)
			seenIDPrefix = true
		case "identity":
			seenIdentity = true
			i, err = parseIdentity(lines, i, val, ont)
			if err != nil {
				return nil, err
			}
		case "attributes":
			seenAttributes = true
			i, err = parseAttributes(lines, i, val, ont)
			if err != nil {
				return nil, err
			}
		case "relations":
			// relations 保留但不解析、不参与计算：跳过它下面的所有缩进行。
			for i < len(lines) && lines[i].indent > 0 {
				i++
			}
		case "constraints":
			i, err = parseConstraints(lines, i, val, ont)
			if err != nil {
				return nil, err
			}
		default:
			// 未知顶层块不解析、跳过其缩进内容。
			for i < len(lines) && lines[i].indent > 0 {
				i++
			}
		}
	}

	if !seenDomain || strings.TrimSpace(ont.Domain) == "" {
		return nil, errors.New("本体无效：缺少 domain")
	}
	if !domainPattern.MatchString(ont.Domain) {
		return nil, fmt.Errorf("本体无效：domain %q 不合法（仅允许 [a-z][a-z0-9-]*）", ont.Domain)
	}
	if !seenSlug || strings.TrimSpace(ont.Slug) == "" {
		return nil, errors.New("本体无效：缺少 slug")
	}
	if !slugPattern.MatchString(ont.Slug) {
		return nil, fmt.Errorf("本体无效：slug %q 不合法（仅允许 [a-z][a-z0-9-]*）", ont.Slug)
	}
	if !seenEntity || strings.TrimSpace(ont.Entity) == "" {
		return nil, errors.New("本体无效：缺少 entity")
	}
	if !seenIDPrefix || strings.TrimSpace(ont.IDPrefix) == "" {
		return nil, errors.New("本体无效：缺少 id_prefix")
	}
	if !idPrefixPattern.MatchString(ont.IDPrefix) {
		return nil, fmt.Errorf("本体无效：id_prefix %q 不合法（应匹配 ^MDM-[A-Z]{1,2}-$）", ont.IDPrefix)
	}
	if !seenIdentity {
		return nil, errors.New("本体无效：缺少 identity")
	}
	if strings.TrimSpace(ont.Identity.By) == "" {
		return nil, errors.New("本体无效：identity.by 缺失")
	}
	if ont.Identity.OnConflict != "quarantine" {
		return nil, fmt.Errorf("本体无效：identity.on_conflict 仅支持 quarantine，实际为 %q", ont.Identity.OnConflict)
	}
	if !seenAttributes || len(ont.Attributes) == 0 {
		return nil, errors.New("本体无效：缺少 attributes")
	}
	idAttr, ok := ont.Attributes[ont.Identity.By]
	if !ok {
		return nil, fmt.Errorf("本体无效：identity.by=%s 不在 attributes 中", ont.Identity.By)
	}
	if !idAttr.Required || !idAttr.Unique {
		return nil, fmt.Errorf("本体无效：identity.by=%s 必须为 required:true 且 unique:true 字段", ont.Identity.By)
	}
	for _, name := range ont.AttributeOrder {
		attr := ont.Attributes[name]
		if attr.Type != "string" && attr.Type != "enum" && attr.Type != "list" {
			return nil, fmt.Errorf("本体无效：属性 %s 的类型 %q 不支持（仅支持 string / enum / list）", name, attr.Type)
		}
		if attr.Type == "enum" && len(attr.Values) == 0 {
			return nil, fmt.Errorf("本体无效：enum 属性 %s 缺少 values", name)
		}
		if attr.Type == "list" && len(attr.Values) > 0 {
			return nil, fmt.Errorf("本体无效：list 属性 %s 不带 values", name)
		}
		if attr.Type == "list" && attr.Pattern != "" {
			return nil, fmt.Errorf("本体无效：list 属性 %s 不带 pattern", name)
		}
	}
	rules := make([]ConstraintRule, 0, len(ont.Constraints))
	for _, c := range ont.Constraints {
		rule, err := parseConstraintRule(c, ont)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	ont.ConstraintRules = rules
	return ont, nil
}

// parseConstraintRule 解析一条约束并在本体校验阶段核对属性与取值。
func parseConstraintRule(raw string, ont *Ontology) (ConstraintRule, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ConstraintRule{}, fmt.Errorf("本体无效：constraint 不能为空")
	}

	if m := reConstraintNotEmpty.FindStringSubmatch(text); m != nil {
		attr := m[1]
		if _, ok := ont.Attributes[attr]; !ok {
			return ConstraintRule{}, fmt.Errorf("本体无效：constraint %q 指向不存在的属性 %s", text, attr)
		}
		return ConstraintRule{
			Raw:  raw,
			Kind: ConstraintNotEmpty,
			Attr: attr,
		}, nil
	}

	if m := reConstraintConditional.FindStringSubmatch(text); m != nil {
		whenAttr, whenValue, attr := m[1], m[2], m[3]
		enumAttr, ok := ont.Attributes[whenAttr]
		if !ok {
			return ConstraintRule{}, fmt.Errorf("本体无效：constraint %q 的条件属性 %s 不存在", text, whenAttr)
		}
		if enumAttr.Type != "enum" {
			return ConstraintRule{}, fmt.Errorf("本体无效：constraint %q 的条件属性 %s 不是 enum", text, whenAttr)
		}
		valueOK := false
		for _, v := range enumAttr.Values {
			if v == whenValue {
				valueOK = true
				break
			}
		}
		if !valueOK {
			return ConstraintRule{}, fmt.Errorf("本体无效：constraint %q 的取值 %s 不在属性 %s 的枚举范围", text, whenValue, whenAttr)
		}
		if _, ok := ont.Attributes[attr]; !ok {
			return ConstraintRule{}, fmt.Errorf("本体无效：constraint %q 指向不存在的属性 %s", text, attr)
		}
		return ConstraintRule{
			Raw:       raw,
			Kind:      ConstraintConditionalRequired,
			Attr:      attr,
			WhenAttr:  whenAttr,
			WhenValue: whenValue,
		}, nil
	}

	return ConstraintRule{}, fmt.Errorf(constraintInvalidSyntaxMessage, text, constraintSyntaxHint)
}

// splitYAMLLines 去掉空行与整行注释，记录缩进。
func splitYAMLLines(raw []byte) ([]yamlLine, error) {
	var out []yamlLine
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	for idx, rawLine := range strings.Split(text, "\n") {
		trimmedRight := strings.TrimRight(rawLine, " \t")
		trimmed := strings.TrimSpace(trimmedRight)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || trimmed == "---" {
			continue
		}
		indent := 0
		for _, r := range trimmedRight {
			if r == ' ' {
				indent++
				continue
			}
			if r == '\t' {
				return nil, fmt.Errorf("本体第 %d 行用了 Tab 缩进，请用空格", idx+1)
			}
			break
		}
		out = append(out, yamlLine{num: idx + 1, indent: indent, text: trimmed})
	}
	return out, nil
}

func parseIdentity(lines []yamlLine, i int, val string, ont *Ontology) (int, error) {
	if strings.TrimSpace(val) != "" {
		props, err := parseInlineMap(val)
		if err != nil {
			return i, err
		}
		applyIdentityProps(ont, props)
		return i, nil
	}
	// identity 的字段期望同一缩进层级。
	for i < len(lines) && lines[i].indent > 0 {
		key, v, ok := splitKV(lines[i].text)
		if !ok {
			return i, fmt.Errorf("本体第 %d 行 identity 字段不合法：%q", lines[i].num, lines[i].text)
		}
		switch key {
		case "by":
			ont.Identity.By = parseScalar(v)
		case "on_conflict":
			ont.Identity.OnConflict = parseScalar(v)
		}
		i++
	}
	return i, nil
}

func applyIdentityProps(ont *Ontology, props map[string]string) {
	if v, ok := props["by"]; ok {
		ont.Identity.By = parseScalar(v)
	}
	if v, ok := props["on_conflict"]; ok {
		ont.Identity.OnConflict = parseScalar(v)
	}
}

func parseAttributes(lines []yamlLine, i int, val string, ont *Ontology) (int, error) {
	if strings.TrimSpace(val) != "" {
		return i, errors.New("本体无效：attributes 需为缩进映射")
	}
	baseIndent := -1
	for i < len(lines) && lines[i].indent > 0 {
		ln := lines[i]
		if baseIndent == -1 {
			baseIndent = ln.indent
		}
		if ln.indent != baseIndent {
			return i, fmt.Errorf("本体第 %d 行 attributes 缩进不一致", ln.num)
		}
		name, rest, ok := splitKV(ln.text)
		if !ok || strings.TrimSpace(name) == "" {
			return i, fmt.Errorf("本体第 %d 行属性定义不合法：%q", ln.num, ln.text)
		}
		i++
		props := map[string]string{}
		if strings.TrimSpace(rest) != "" {
			inline, err := parseInlineMap(rest)
			if err != nil {
				return i, fmt.Errorf("本体第 %d 行属性 %s：%w", ln.num, name, err)
			}
			props = inline
		} else {
			for i < len(lines) && lines[i].indent > baseIndent {
				subKey, subVal, ok := splitKV(lines[i].text)
				if !ok {
					return i, fmt.Errorf("本体第 %d 行属性 %s 子项不合法：%q", lines[i].num, name, lines[i].text)
				}
				props[subKey] = subVal
				i++
			}
		}
		attr, err := buildAttribute(name, props)
		if err != nil {
			return i, fmt.Errorf("本体无效：%w", err)
		}
		ont.Attributes[name] = attr
		ont.AttributeOrder = append(ont.AttributeOrder, name)
	}
	return i, nil
}

func buildAttribute(name string, props map[string]string) (Attribute, error) {
	attr := Attribute{Name: name}
	for k, raw := range props {
		v := parseScalar(raw)
		switch k {
		case "type":
			attr.Type = v
		case "required":
			b, err := parseBool(v)
			if err != nil {
				return attr, fmt.Errorf("属性 %s 的 required 不合法：%w", name, err)
			}
			attr.Required = b
		case "unique":
			b, err := parseBool(v)
			if err != nil {
				return attr, fmt.Errorf("属性 %s 的 unique 不合法：%w", name, err)
			}
			attr.Unique = b
		case "pattern":
			attr.Pattern = v
			re, err := regexp.Compile(v)
			if err != nil {
				return attr, fmt.Errorf("属性 %s 的 pattern 不是合法正则：%w", name, err)
			}
			attr.re = re
		case "values":
			vals, err := parseInlineList(raw)
			if err != nil {
				return attr, fmt.Errorf("属性 %s 的 values 不合法：%w", name, err)
			}
			attr.Values = vals
		default:
			return attr, fmt.Errorf("属性 %s 含不支持的项 %q（仅支持 type/required/unique/pattern/values）", name, k)
		}
	}
	return attr, nil
}

func parseConstraints(lines []yamlLine, i int, val string, ont *Ontology) (int, error) {
	if strings.TrimSpace(val) != "" {
		vals, err := parseInlineList(val)
		if err != nil {
			return i, fmt.Errorf("本体 constraints 不合法：%w", err)
		}
		ont.Constraints = append(ont.Constraints, vals...)
		return i, nil
	}
	for i < len(lines) && lines[i].indent > 0 {
		text := strings.TrimSpace(lines[i].text)
		if !strings.HasPrefix(text, "-") {
			return i, fmt.Errorf("本体第 %d 行 constraints 列表项不合法：%q", lines[i].num, lines[i].text)
		}
		item := strings.TrimSpace(strings.TrimPrefix(text, "-"))
		ont.Constraints = append(ont.Constraints, parseScalar(item))
		i++
	}
	return i, nil
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("%q 不是 true/false", s)
	}
}

// parseScalar 去掉 YAML 标量的引号与首尾空白。
func parseScalar(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") && len(s) >= 2 {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
		return strings.Trim(s, "\"")
	}
	if strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'") && len(s) >= 2 {
		inner := s[1 : len(s)-1]
		return strings.ReplaceAll(inner, "''", "'")
	}
	for _, pair := range [][2]string{{"“", "”"}, {"‘", "’"}} {
		if strings.HasPrefix(s, pair[0]) && strings.HasSuffix(s, pair[1]) && len(s) >= 2 {
			return strings.TrimSpace(s[len(pair[0]) : len(s)-len(pair[1])])
		}
	}
	return s
}

// splitKV 在引号外找第一个冒号，拆成 key 与 value。
func splitKV(s string) (key, val string, ok bool) {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == ':' {
			return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:]), true
		}
	}
	return "", "", false
}

// parseInlineMap 解析 {k: v, k2: v2}；值可带引号、方括号列表。
func parseInlineMap(s string) (map[string]string, error) {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "{") || !strings.HasSuffix(t, "}") {
		return nil, fmt.Errorf("期望内联映射 {…}，实际为 %q", t)
	}
	inner := strings.TrimSpace(t[1 : len(t)-1])
	out := map[string]string{}
	if inner == "" {
		return out, nil
	}
	for _, part := range splitTopLevel(inner, ',') {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := splitKV(part)
		if !ok || k == "" {
			return nil, fmt.Errorf("内联映射项不合法：%q", part)
		}
		out[k] = v
	}
	return out, nil
}

// parseInlineList 解析 [a, b, c]；也接受单个标量作为单元素列表。
func parseInlineList(s string) ([]string, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil, nil
	}
	if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
		inner := strings.TrimSpace(t[1 : len(t)-1])
		if inner == "" {
			return nil, nil
		}
		var out []string
		for _, part := range splitTopLevel(inner, ',') {
			out = append(out, parseScalar(part))
		}
		return out, nil
	}
	return []string{parseScalar(t)}, nil
}

// splitTopLevel 按分隔符拆分，忽略引号与方括号/花括号内部的分隔符。
func splitTopLevel(s string, sep byte) []string {
	var parts []string
	var quote byte
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '[', '{':
			depth++
		case ']', '}':
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// ValidateData 按本体校验一条 inbox data；返回 nil 表示通过。
func (o *Ontology) ValidateData(data map[string]any) *Violation {
	if violation := o.validateConstraints(data); violation != nil {
		return violation
	}
	for _, name := range o.AttributeOrder {
		attr := o.Attributes[name]
		raw, exists := data[name]
		if !exists || raw == nil {
			if attr.Required {
				return requiredViolation(name)
			}
			continue
		}
		if attr.Type == "list" {
			list, ok := toList(raw)
			if !ok {
				return &Violation{Rule: "type", Reason: fmt.Sprintf("%s 类型应为 list（字符串数组）", name)}
			}
			if len(list) == 0 && attr.Required {
				return requiredViolation(name)
			}
			for _, elem := range list {
				if strings.TrimSpace(elem) == "" {
					return &Violation{Rule: "type", Reason: fmt.Sprintf("%s 的元素必须为非空字符串", name)}
				}
			}
			continue
		}
		str, isStr := raw.(string)
		if !isStr {
			return &Violation{Rule: "type", Reason: fmt.Sprintf("%s 类型应为 %s", name, attr.Type)}
		}
		if strings.TrimSpace(str) == "" {
			if attr.Required {
				return requiredViolation(name)
			}
			continue
		}
		if attr.Type == "enum" {
			ok := false
			for _, v := range attr.Values {
				if str == v {
					ok = true
					break
				}
			}
			if !ok {
				return &Violation{Rule: "enum", Reason: fmt.Sprintf("%s 取值不在枚举范围内：%s", name, str)}
			}
		}
		if attr.re != nil && !attr.re.MatchString(str) {
			return &Violation{Rule: "pattern", Reason: fmt.Sprintf("%s 不匹配正则 %s", name, attr.Pattern)}
		}
	}

	if strings.TrimSpace(stringField(data, o.Identity.By)) == "" {
		return &Violation{Rule: "identity", Reason: fmt.Sprintf("识别字段缺失：%s", o.Identity.By)}
	}
	return nil
}

// validateConstraints 执行本体解析出的约束规则。
func (o *Ontology) validateConstraints(data map[string]any) *Violation {
	for _, rule := range o.ConstraintRules {
		switch rule.Kind {
		case ConstraintNotEmpty:
			if constraintFieldEmpty(data, rule.Attr) {
				return &Violation{Rule: "constraint", Reason: rule.Raw}
			}
		case ConstraintConditionalRequired:
			if v, _ := data[rule.WhenAttr].(string); v == rule.WhenValue {
				if constraintFieldEmpty(data, rule.Attr) {
					return &Violation{Rule: "constraint", Reason: rule.Raw}
				}
			}
		}
	}
	return nil
}

// constraintFieldEmpty 报告字段是否缺失或为空；list 值为空指数组为空。
// 非字符串/非数组值留给属性类型校验。
func constraintFieldEmpty(data map[string]any, name string) bool {
	raw, exists := data[name]
	if !exists || raw == nil {
		return true
	}
	switch v := raw.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []any:
		return len(v) == 0
	case []string:
		return len(v) == 0
	default:
		return false
	}
}

// toList 把记录里的 list 值转成字符串列表；元素非字符串整项不合法。
func toList(raw any) ([]string, bool) {
	switch v := raw.(type) {
	case []string:
		return v, true
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	default:
		return nil, false
	}
}

func requiredViolation(name string) *Violation {
	return &Violation{Rule: "required", Reason: fmt.Sprintf("%s 必填", name)}
}

func stringField(data map[string]any, name string) string {
	s, _ := data[name].(string)
	return s
}

// IdentityValue 取识别字段的非空字符串值。
func (o *Ontology) IdentityValue(data map[string]any) (string, bool) {
	s, ok := data[o.Identity.By].(string)
	if !ok || strings.TrimSpace(s) == "" {
		return "", false
	}
	return s, true
}

// KnownData 只保留本体声明属性的非空值（字符串或字符串数组），用于写黄金记录与合并。
func (o *Ontology) KnownData(data map[string]any) map[string]any {
	out := map[string]any{}
	for _, name := range o.AttributeOrder {
		attr := o.Attributes[name]
		raw, exists := data[name]
		if !exists || raw == nil {
			continue
		}
		if attr.Type == "list" {
			list, ok := toList(raw)
			if !ok || len(list) == 0 {
				continue
			}
			out[name] = list
			continue
		}
		s, ok := raw.(string)
		if !ok || strings.TrimSpace(s) == "" {
			continue
		}
		out[name] = s
	}
	return out
}
