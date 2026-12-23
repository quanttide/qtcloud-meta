// Package mdm 实现客户主数据 + 配套本体 MVP：串行消费 inbox、按本体校验、
// 幂等合并/新建、写 mapping/黄金记录/倒排索引/计数器、隔离异常，以及离线重建索引。
package mdm

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-meta-provider/internal/config"
)

// Layout 是主数据对象的键与前缀，全部来自 internal/config 三段式。
type Layout struct {
	OntologyKey      string
	GoldenPrefix     string
	MappingPrefix    string
	CounterKey       string
	InboxPrefix      string
	QuarantinePrefix string
}

// LayoutFromConfig 从配置取对象布局；前缀统一规范为以 / 结尾。
func LayoutFromConfig(cfg *config.Config) Layout {
	return Layout{
		OntologyKey:      cfg.OntologyKey,
		GoldenPrefix:     normalizePrefix(cfg.GoldenPrefix),
		MappingPrefix:    normalizePrefix(cfg.MappingPrefix),
		CounterKey:       cfg.CounterKey,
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

func (l Layout) indexKey() string { return l.GoldenPrefix + "index.json" }

func (l Layout) goldenKey(mdmID string) string { return l.GoldenPrefix + mdmID + ".json" }

func (l Layout) mappingKey(sourceSys, sourceID string) string {
	return l.MappingPrefix + sourceSys + "/" + sourceID + ".json"
}

// InboxKey 是 REST 创建端点写入的 inbox 对象键：<source_sys>_<source_id>.json。
// 同一 source_sys + source_id 重投覆盖同一个对象，不积垃圾。
func (l Layout) InboxKey(sourceSys, sourceID string) string {
	prefix := l.InboxPrefix
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	return prefix + sourceSys + "_" + sourceID + ".json"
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
	Fields    map[string]string
	Sources   []Source
	UpdatedAt string
}

func newGolden(mdmID string, fields map[string]string, src Source, now string) *Golden {
	g := &Golden{
		MDMID:     mdmID,
		Fields:    map[string]string{},
		Sources:   []Source{src},
		UpdatedAt: now,
	}
	mergeFields(g.Fields, fields)
	return g
}

func mergeFields(dst, src map[string]string) {
	for k, v := range src {
		if strings.TrimSpace(v) != "" {
			dst[k] = v
		}
	}
}

func mergeGolden(g *Golden, fields map[string]string, src Source, now string) {
	if g.Fields == nil {
		g.Fields = map[string]string{}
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
		if strings.TrimSpace(v) != "" {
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
	g := &Golden{Fields: map[string]string{}}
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
			if err := json.Unmarshal(v, &s); err != nil {
				return nil, fmt.Errorf("字段 %s 不是字符串：%w", k, err)
			}
			g.Fields[k] = s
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
