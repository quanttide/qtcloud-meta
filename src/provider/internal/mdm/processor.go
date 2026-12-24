package mdm

import (
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-meta-provider/internal/ontology"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

// Result 是一轮串行消费的计数。
type Result struct {
	Processed   int
	Created     int
	Merged      int
	Quarantined int
}

const (
	outcomeCreated    = "created"
	outcomeMerged     = "merged"
	outcomeQuarantine = "quarantine"
)

// Processor 是单消费者串行处理函数：无状态、可重试、幂等。
type Processor struct {
	st     store.Store
	layout Layout
	Now    func() time.Time
}

// NewProcessor 装配处理器；对象布局来自配置。
func NewProcessor(st store.Store, layout Layout) *Processor {
	return &Processor{st: st, layout: layout, Now: time.Now}
}

func (p *Processor) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

// Process 一轮串行消费：列举 inbox/*.json 按对象名排序，按 domain + slug 对应本体逐个处理。
//
// 本体或索引损坏时停止消费、不动任何 inbox 对象并返回错误；单条数据异常
// 进 quarantine 并写 .error.json，随后删除 inbox 原对象。
func (p *Processor) Process(domain, slug string) (Result, error) {
	ont, err := p.loadOntology(domain, slug)
	if err != nil {
		return Result{}, err
	}
	index, err := p.loadIndex(domain, slug)
	if err != nil {
		return Result{}, err
	}
	objs, err := p.st.List(p.layout.InboxPrefix)
	if err != nil {
		return Result{}, fmt.Errorf("列举 inbox 失败：%w", err)
	}
	sort.Slice(objs, func(i, j int) bool { return objs[i].Key < objs[j].Key })

	var res Result
	for _, obj := range objs {
		key := obj.Key
		if strings.HasSuffix(key, "/") || !strings.HasSuffix(key, ".json") {
			continue
		}
		raw, found, err := p.st.Get(key)
		if err != nil {
			return res, fmt.Errorf("读取 inbox 对象 %s 失败：%w", key, err)
		}
		if !found {
			continue
		}
		res.Processed++
		now := p.now()

		rec, violation := parseInbox(raw)
		if violation != nil {
			if err := p.quarantineInbox(domain, key, raw, rec, violation.Rule, violation.Reason, now); err != nil {
				return res, err
			}
			res.Quarantined++
			continue
		}
		if violation := ont.ValidateData(rec.Data); violation != nil {
			if err := p.quarantineInbox(domain, key, raw, rec, violation.Rule, violation.Reason, now); err != nil {
				return res, err
			}
			res.Quarantined++
			continue
		}

		outcome, _, rule, reason, err := p.processRecord(ont, domain, slug, index, rec, now)
		if err != nil {
			return res, err
		}
		if outcome == outcomeQuarantine {
			if err := p.quarantineInbox(domain, key, raw, rec, rule, reason, now); err != nil {
				return res, err
			}
			res.Quarantined++
			continue
		}
		if err := p.st.Delete(key); err != nil {
			return res, fmt.Errorf("删除 inbox 对象 %s 失败：%w", key, err)
		}
		if outcome == outcomeCreated {
			res.Created++
		} else if outcome == outcomeMerged {
			res.Merged++
		}
	}
	return res, nil
}

func (p *Processor) loadOntology(domain, slug string) (*ontology.Ontology, error) {
	if !ontology.ValidDomain(domain) {
		return nil, fmt.Errorf("domain 不合法（仅允许 [a-z][a-z0-9-]*）：%q", domain)
	}
	if !validSlug(slug) {
		return nil, fmt.Errorf("slug 不合法（仅允许 [a-z][a-z0-9-]*）：%q", slug)
	}
	key := p.layout.OntologyKey(domain, slug)
	raw, found, err := p.st.Get(key)
	if err != nil {
		return nil, fmt.Errorf("读取本体 %s 失败：%w", key, err)
	}
	if !found {
		return nil, fmt.Errorf("%w：%s，停止消费", ErrOntologyNotFound, key)
	}
	ont, err := ontology.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%w，停止消费", err)
	}
	if ont.Domain != domain || ont.Slug != slug {
		return nil, fmt.Errorf("本体 domain/slug 与路径不一致（本体 %s/%s，路径 %s/%s），停止消费",
			ont.Domain, ont.Slug, domain, slug)
	}
	return ont, nil
}

func (p *Processor) loadIndex(domain, slug string) (map[string]string, error) {
	key := p.layout.IndexKey(domain, slug)
	raw, found, err := p.st.Get(key)
	if err != nil {
		return nil, fmt.Errorf("读取索引 %s 失败：%w", key, err)
	}
	if !found {
		return map[string]string{}, nil
	}
	var index map[string]string
	if err := json.Unmarshal(raw, &index); err != nil {
		return nil, fmt.Errorf("索引 %s 损坏，停止消费：%w", key, err)
	}
	if index == nil {
		return nil, fmt.Errorf("索引 %s 损坏，停止消费：内容为空对象以外的值", key)
	}
	return index, nil
}

func (p *Processor) processRecord(ont *ontology.Ontology, domain, slug string, index map[string]string, rec InboxRecord, now time.Time) (outcome, mdmID, rule, reason string, err error) {
	fields := ont.KnownData(rec.Data)
	idRaw, ok := fields[ont.Identity.By]
	idVal, isStr := idRaw.(string)
	if !ok || !isStr || strings.TrimSpace(idVal) == "" {
		return outcomeQuarantine, "", "identity", fmt.Sprintf("识别字段缺失：%s", ont.Identity.By), nil
	}
	src := Source{Sys: rec.SourceSys, ID: rec.SourceID, SyncedAt: rec.SyncedAt}
	if strings.TrimSpace(src.SyncedAt) == "" {
		src.SyncedAt = formatUTC(now)
	}
	nowStr := formatUTC(now)
	mapKey := p.layout.MappingKey(domain, rec.SourceSys, rec.SourceID)

	mapRaw, mapFound, err := p.st.Get(mapKey)
	if err != nil {
		return "", "", "", "", fmt.Errorf("读取映射 %s 失败：%w", mapKey, err)
	}
	if mapFound {
		mapping, err := parseMapping(mapRaw)
		if err != nil {
			return "", "", "", "", fmt.Errorf("解析映射 %s 失败：%w", mapKey, err)
		}
		id := mapping.MDMID
		gkey := p.layout.GoldenKey(domain, slug, id)
		g, gFound, err := p.getGolden(gkey)
		if err != nil {
			return "", "", "", "", err
		}
		if gFound {
			existing, _ := g.Fields[ont.Identity.By].(string)
			if existing != idVal {
				return outcomeQuarantine, "", "conflict",
					fmt.Sprintf("识别字段 %s 与黄金记录不一致：已有=%q 新值=%q", ont.Identity.By, existing, idVal), nil
			}
			mergeGolden(g, fields, src, nowStr)
			if err := p.putGolden(gkey, g); err != nil {
				return "", "", "", "", err
			}
			if err := p.setIndex(domain, slug, index, idVal, id); err != nil {
				return "", "", "", "", err
			}
			return outcomeMerged, id, "", "", nil
		}
		// mapping 占位后中断：按 mapping 里的 mdm_id 补建黄金记录，不新取号。
		if existing, taken := index[idVal]; taken && existing != id {
			return outcomeQuarantine, "", "conflict",
				fmt.Sprintf("识别字段 %s 已映射到其他记录：%s", ont.Identity.By, existing), nil
		}
		g = newGolden(id, fields, src, nowStr)
		if err := p.putGolden(gkey, g); err != nil {
			return "", "", "", "", err
		}
		if err := p.setIndex(domain, slug, index, idVal, id); err != nil {
			return "", "", "", "", err
		}
		return outcomeCreated, id, "", "", nil
	}

	if id, hit := index[idVal]; hit {
		gkey := p.layout.GoldenKey(domain, slug, id)
		g, gFound, err := p.getGolden(gkey)
		if err != nil {
			return "", "", "", "", err
		}
		if !gFound {
			return outcomeQuarantine, "", "conflict",
				fmt.Sprintf("索引指向的黄金记录不存在：%s", id), nil
		}
		existing, _ := g.Fields[ont.Identity.By].(string)
		if existing != idVal {
			return outcomeQuarantine, "", "conflict",
				fmt.Sprintf("识别字段 %s 与索引指向的黄金记录不一致：已有=%q 新值=%q", ont.Identity.By, existing, idVal), nil
		}
		mergeGolden(g, fields, src, nowStr)
		if err := p.putGolden(gkey, g); err != nil {
			return "", "", "", "", err
		}
		if err := p.setIndex(domain, slug, index, idVal, id); err != nil {
			return "", "", "", "", err
		}
		if err := p.putMapping(mapKey, Mapping{MDMID: id, SourceSys: rec.SourceSys, SourceID: rec.SourceID}); err != nil {
			return "", "", "", "", err
		}
		return outcomeMerged, id, "", "", nil
	}

	// 未命中：新建写序 counter 取号 → mapping 占位 → 黄金记录 → index。
	id, err := p.allocateMDMID(domain, slug, ont.IDPrefix)
	if err != nil {
		return "", "", "", "", err
	}
	if err := p.putMapping(mapKey, Mapping{MDMID: id, SourceSys: rec.SourceSys, SourceID: rec.SourceID}); err != nil {
		return "", "", "", "", err
	}
	g := newGolden(id, fields, src, nowStr)
	gkey := p.layout.GoldenKey(domain, slug, id)
	if err := p.putGolden(gkey, g); err != nil {
		return "", "", "", "", err
	}
	if err := p.setIndex(domain, slug, index, idVal, id); err != nil {
		return "", "", "", "", err
	}
	return outcomeCreated, id, "", "", nil
}

func (p *Processor) allocateMDMID(domain, slug, prefix string) (string, error) {
	key := p.layout.CounterKey(domain, slug)
	raw, found, err := p.st.Get(key)
	if err != nil {
		return "", fmt.Errorf("读取计数器 %s 失败：%w", key, err)
	}
	seq := 0
	if found {
		s := strings.TrimSpace(string(raw))
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return "", fmt.Errorf("计数器 %s 损坏：%q", key, s)
		}
		seq = n
	}
	seq++
	if err := p.st.Put(key, []byte(strconv.Itoa(seq))); err != nil {
		return "", fmt.Errorf("写计数器 %s 失败：%w", key, err)
	}
	return fmt.Sprintf("%s%06d", prefix, seq), nil
}

func (p *Processor) getGolden(key string) (*Golden, bool, error) {
	raw, found, err := p.st.Get(key)
	if err != nil {
		return nil, false, fmt.Errorf("读取黄金记录 %s 失败：%w", key, err)
	}
	if !found {
		return nil, false, nil
	}
	g, err := parseGolden(raw)
	if err != nil {
		return nil, false, fmt.Errorf("解析黄金记录 %s 失败：%w", key, err)
	}
	return g, true, nil
}

func (p *Processor) putGolden(key string, g *Golden) error {
	raw, err := goldenJSON(g)
	if err != nil {
		return fmt.Errorf("序列化黄金记录失败：%w", err)
	}
	if err := p.st.Put(key, raw); err != nil {
		return fmt.Errorf("写黄金记录 %s 失败：%w", key, err)
	}
	return nil
}

func (p *Processor) putMapping(key string, m Mapping) error {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化映射失败：%w", err)
	}
	if err := p.st.Put(key, raw); err != nil {
		return fmt.Errorf("写映射 %s 失败：%w", key, err)
	}
	return nil
}

func (p *Processor) setIndex(domain, slug string, index map[string]string, idVal, mdmID string) error {
	if index[idVal] == mdmID {
		return nil
	}
	index[idVal] = mdmID
	raw, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化索引失败：%w", err)
	}
	key := p.layout.IndexKey(domain, slug)
	if err := p.st.Put(key, raw); err != nil {
		return fmt.Errorf("写索引 %s 失败：%w", key, err)
	}
	return nil
}

// quarantineObject 写入隔离对象与 .error.json；base 是隔离对象名去掉时间戳与 .json 的前缀。
func (p *Processor) quarantineObject(domain, base, sourceObject string, raw []byte, rec InboxRecord, rule, reason string, now time.Time) (string, error) {
	ts := now.UTC().Format("20060102T150405Z")
	qPrefix := p.layout.QuarantinePrefixFor(domain)
	qKey := qPrefix + base + "_" + ts + ".json"
	eKey := qPrefix + base + "_" + ts + ".error.json"

	if err := p.st.Put(qKey, raw); err != nil {
		return "", fmt.Errorf("写隔离对象 %s 失败：%w", qKey, err)
	}
	errRec := ErrorRecord{
		SourceObject: sourceObject,
		FailedAt:     formatUTC(now),
		SourceSys:    rec.SourceSys,
		SourceID:     rec.SourceID,
		Rule:         rule,
		Reason:       reason,
	}
	errRaw, err := json.MarshalIndent(errRec, "", "  ")
	if err != nil {
		return "", fmt.Errorf("序列化隔离错误失败：%w", err)
	}
	if err := p.st.Put(eKey, errRaw); err != nil {
		return "", fmt.Errorf("写隔离错误 %s 失败：%w", eKey, err)
	}
	return qKey, nil
}

// quarantineInbox 把一条 inbox 对象移入隔离区并删除原对象。
func (p *Processor) quarantineInbox(domain, objKey string, raw []byte, rec InboxRecord, rule, reason string, now time.Time) error {
	base := strings.TrimSuffix(path.Base(objKey), ".json")
	if _, err := p.quarantineObject(domain, base, objKey, raw, rec, rule, reason, now); err != nil {
		return err
	}
	if err := p.st.Delete(objKey); err != nil {
		return fmt.Errorf("删除 inbox 对象 %s 失败：%w", objKey, err)
	}
	return nil
}

// parseInbox 解析并校验 inbox 对象外壳：source_sys/source_id/data 必填，
// source_sys/source_id 仅允许 [A-Za-z0-9_-]+。
func parseInbox(raw []byte) (InboxRecord, *ontology.Violation) {
	var rec InboxRecord
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return rec, &ontology.Violation{Rule: "invalid_json", Reason: "数据对象 JSON 无效：" + err.Error()}
	}
	if top == nil {
		return rec, &ontology.Violation{Rule: "invalid_json", Reason: "数据对象 JSON 无效：不是对象"}
	}
	readString := func(name string) (string, *ontology.Violation) {
		rawVal, ok := top[name]
		if !ok || strings.TrimSpace(string(rawVal)) == "null" {
			return "", &ontology.Violation{Rule: "required", Reason: name + " 必填"}
		}
		var s string
		if err := json.Unmarshal(rawVal, &s); err != nil {
			return "", &ontology.Violation{Rule: "format", Reason: name + " 必须为字符串"}
		}
		if strings.TrimSpace(s) == "" {
			return "", &ontology.Violation{Rule: "required", Reason: name + " 必填"}
		}
		return s, nil
	}
	var v *ontology.Violation
	if rec.SourceSys, v = readString("source_sys"); v != nil {
		return rec, v
	}
	if rec.SourceID, v = readString("source_id"); v != nil {
		return rec, v
	}
	if !isSafeID(rec.SourceSys) {
		return rec, &ontology.Violation{Rule: "format", Reason: "source_sys 仅允许 [A-Za-z0-9_-]+"}
	}
	if !isSafeID(rec.SourceID) {
		return rec, &ontology.Violation{Rule: "format", Reason: "source_id 仅允许 [A-Za-z0-9_-]+"}
	}
	if rawSync, ok := top["synced_at"]; ok && strings.TrimSpace(string(rawSync)) != "null" {
		var s string
		if err := json.Unmarshal(rawSync, &s); err != nil {
			return rec, &ontology.Violation{Rule: "format", Reason: "synced_at 必须为字符串"}
		}
		rec.SyncedAt = s
	}
	rawData, ok := top["data"]
	if !ok || strings.TrimSpace(string(rawData)) == "null" {
		return rec, &ontology.Violation{Rule: "required", Reason: "data 必填"}
	}
	var data map[string]any
	if err := json.Unmarshal(rawData, &data); err != nil || data == nil {
		return rec, &ontology.Violation{Rule: "type", Reason: "data 必须为属性对象"}
	}
	rec.Data = data
	return rec, nil
}

// IsSafeID 报告标识是否只含 [A-Za-z0-9_-]（路径段与映射键的合法字符）。
func IsSafeID(s string) bool { return isSafeID(s) }

func isSafeID(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}
