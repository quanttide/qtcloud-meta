package mdm

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RebuildIndex 离线扫描某域某 slug 的 {domain}/golden/{slug}/*.json 重建 index.json。
// 索引损坏时人工运行；不读旧 index.json，也不修改黄金记录本身。
func (p *Processor) RebuildIndex(domain, slug string) (int, error) {
	ont, err := p.loadOntology(domain, slug)
	if err != nil {
		return 0, err
	}
	prefix := p.layout.GoldenPrefixFor(domain, slug)
	objs, err := p.st.List(prefix)
	if err != nil {
		return 0, fmt.Errorf("列举黄金记录失败：%w", err)
	}
	index := map[string]string{}
	count := 0
	for _, obj := range objs {
		key := obj.Key
		if strings.HasSuffix(key, "/") || !strings.HasSuffix(key, ".json") {
			continue
		}
		rel := strings.TrimPrefix(key, prefix)
		if strings.Contains(rel, "/") || rel == "index.json" {
			continue
		}
		raw, found, err := p.st.Get(key)
		if err != nil {
			return count, fmt.Errorf("读取黄金记录 %s 失败：%w", key, err)
		}
		if !found {
			continue
		}
		g, err := parseGolden(raw)
		if err != nil {
			return count, fmt.Errorf("解析黄金记录 %s 失败：%w", key, err)
		}
		idVal, ok := g.Fields[ont.Identity.By].(string)
		if !ok || strings.TrimSpace(idVal) == "" {
			return count, fmt.Errorf("黄金记录 %s 缺少识别字段 %s", key, ont.Identity.By)
		}
		if prev, exists := index[idVal]; exists && prev != g.MDMID {
			return count, fmt.Errorf("识别字段 %s 重复映射：%s 与 %s", idVal, prev, g.MDMID)
		}
		index[idVal] = g.MDMID
		count++
	}
	raw, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return count, fmt.Errorf("序列化索引失败：%w", err)
	}
	key := p.layout.IndexKey(domain, slug)
	if err := p.st.Put(key, raw); err != nil {
		return count, fmt.Errorf("写索引 %s 失败：%w", key, err)
	}
	return count, nil
}
