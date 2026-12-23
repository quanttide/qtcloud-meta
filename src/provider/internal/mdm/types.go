// Package mdm 实现主数据 + 配套本体 MVP：串行消费 inbox、按本体校验、
// 幂等合并/新建、写 mapping/黄金记录/倒排索引/计数器、隔离异常，以及离线重建索引。
package mdm

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-meta-provider/internal/config"
)

// ErrOntologyNotFound 表示某 slug 的本体对象不存在（HTTP 映射 404）。
var ErrOntologyNotFound = errors.New("本体文件不存在")

// Layout 是主数据对象的键与前缀，全部来自 internal/config 三段式；
// 按实体的 ontology slug 分片。
type Layout struct {
	OntologyPrefix   string
	GoldenPrefix     string
	MappingPrefix    string
	CounterPrefix    string
	InboxPrefix      string
	QuarantinePrefix string
}

// LayoutFromConfig 从配置取对象布局；前缀统一规范为以 / 结尾。
func LayoutFromConfig(cfg *config.Config) Layout {
	return Layout{
		OntologyPrefix:   normalizePrefix(cfg.OntologyPrefix),
		GoldenPrefix:     normalizePrefix(cfg.GoldenPrefix),
		MappingPrefix:    normalizePrefix(cfg.MappingPrefix),
		CounterPrefix:    normalizePrefix(cfg.CounterPrefix),
		InboxPrefix:      normalizePrefix(cfg.InboxPrefix),
		QuarantinePrefix: normalizePrefix(cfg.QuarantinePrefix),
	}
}

func normalizePrefix(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	if !strings.HasSuffix(s, "/") {
		s += "/"
	}
	return s
}

// OntologyKey 是某实体本体对象的键：ontology/{slug}.yaml。
func (l Layout) OntologyKey(slug string) string { return l.OntologyPrefix + slug + ".yaml" }

// GoldenPrefixFor 是某实体黄金记录与前缀目录的对象前缀。
func (l Layout) GoldenPrefixFor(slug string) string { return l.GoldenPrefix + slug + "/" }

// IndexKey 是某实体倒排索引对象键。
func (l Layout) IndexKey(slug string) string { return l.GoldenPrefixFor(slug) + "index.json" }

// GoldenKey 是某实体单条黄金记录的对象键。
func (l Layout) GoldenKey(slug, mdmID string) string {
	return l.GoldenPrefixFor(slug) + mdmID + ".json"
}

// CounterKey 是某实体 MDM_ID 序号计数器键：counter/{slug}_seq.txt。
func (l Layout) CounterKey(slug string) string { return l.CounterPrefix + slug + "_seq.txt" }

// MappingKey 是源 ID 映射对象键。
func (l Layout) MappingKey(sourceSys, sourceID string) string {
	return l.MappingPrefix + sourceSys + "/" + sourceID + ".json"
}

// Source 是黄金记录里的来源条目。
type Source struct {
	Sys      string `json:"sys"`
	ID       string `json:"id"`
	SyncedAt string `json:"synced_at"`
}

// Golden 是黄金记录；字段值在 JSON 里与 mdm_id/sources/updated_at 同层。
type Golden struct {
	MDMID     string
	Fields    map[string]any
	Sources   []Source
	UpdatedAt string
}

func newGolden(mdmID string, fields map[string]any, src Source, now string) *Golden {
	g := &Golden{
		MDMID:     mdmID,
		Fields:    map[string]any{},
		Sources:   []Source{src},
		UpdatedAt: now,
	}
	mergeFields(g.Fields, fields)
	return g
}

func mergeFields(dst, src map[string]any) {
	for k, v := range src {
		if fieldNonEmpty(v) {
			dst[k] = v
		}
	}
}

func fieldNonEmpty(v any) bool {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x) != ""
	case []string:
		return len(x) > 0
	case []any:
		return len(x) > 0
	default:
		return false
	}
}

func mergeGolden(g *Golden, fields map[string]any, src Source, now string) {
	if g.Fields == nil {
		g.Fields = map[string]any{}
	}
	mergeFields(g.Fields, fields)
	found := false
	for i := range g.Sources {
		if g.Sources[i].Sys == src.Sys && g.Sources[i].ID == src.ID {
			g.Sources[i].SyncedAt = src.SyncedAt
			found = true
			break
		}
	}
	if !found {
		g.Sources = append(g.Sources, src)
	}
	g.UpdatedAt = now
}

func goldenJSON(g *Golden) ([]byte, error) {
	m := map[string]any{}
	for k, v := range g.Fields {
		if fieldNonEmpty(v) {
			m[k] = v
		}
	}
	m["mdm_id"] = g.MDMID
	sources := g.Sources
	if sources == nil {
		sources = []Source{}
	}
	m["sources"] = sources
	m["updated_at"] = g.UpdatedAt
	return json.MarshalIndent(m, "", "  ")
}

func parseGolden(raw []byte) (*Golden, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, fmt.Errorf("不是合法 JSON 对象：%w", err)
	}
	if top == nil {
		return nil, fmt.Errorf("不是合法 JSON 对象")
	}
	g := &Golden{Fields: map[string]any{}}
	for k, v := range top {
		switch k {
		case "mdm_id":
			if err := json.Unmarshal(v, &g.MDMID); err != nil {
				return nil, fmt.Errorf("mdm_id 不合法：%w", err)
			}
		case "sources":
			if err := json.Unmarshal(v, &g.Sources); err != nil {
				return nil, fmt.Errorf("sources 不合法：%w", err)
			}
		case "updated_at":
			if err := json.Unmarshal(v, &g.UpdatedAt); err != nil {
				return nil, fmt.Errorf("updated_at 不合法：%w", err)
			}
		default:
			var s string
			if err := json.Unmarshal(v, &s); err == nil {
				g.Fields[k] = s
				continue
			}
			var list []string
			if err := json.Unmarshal(v, &list); err != nil {
				return nil, fmt.Errorf("字段 %s 不是字符串或字符串数组：%w", k, err)
			}
			g.Fields[k] = list
		}
	}
	if strings.TrimSpace(g.MDMID) == "" {
		return nil, fmt.Errorf("缺少 mdm_id")
	}
	return g, nil
}

// Mapping 是源 ID → MDM_ID 的映射对象。
type Mapping struct {
	MDMID     string `json:"mdm_id"`
	SourceSys string `json:"source_sys"`
	SourceID  string `json:"source_id"`
}

func parseMapping(raw []byte) (*Mapping, error) {
	var m Mapping
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("不是合法 JSON 对象：%w", err)
	}
	if strings.TrimSpace(m.MDMID) == "" {
		return nil, fmt.Errorf("缺少 mdm_id")
	}
	return &m, nil
}

// ErrorRecord 是 quarantine/*.error.json 的对象形状。
type ErrorRecord struct {
	SourceObject string `json:"source_object"`
	FailedAt     string `json:"failed_at"`
	SourceSys    string `json:"source_sys"`
	SourceID     string `json:"source_id"`
	Rule         string `json:"rule"`
	Reason       string `json:"reason"`
}

// InboxRecord 是 inbox/*.json 解析后的原始接入对象。
type InboxRecord struct {
	SourceSys string
	SourceID  string
	SyncedAt  string
	Data      map[string]any
}

// nowUTC 统一用 ISO 8601 UTC 秒级时间。
func formatUTC(t time.Time) string { return t.UTC().Format(time.RFC3339) }
