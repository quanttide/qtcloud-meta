package mdm

import (
	"fmt"
	"strings"

	"github.com/quanttide/qtcloud-meta-provider/internal/ontology"
)

// MigrateResult 是一次 migrate-domain 的计数：Moved 是本次从根下旧位置
// 搬进域段的对象数；Rebuilt 是每个 slug 重建索引扫到的黄金记录数。
type MigrateResult struct {
	Moved   int
	Rebuilt map[string]int
}

// MigrateDomain 把根下旧位置的对象搬进 {domain}/：本体、黄金记录、计数器
// 按 slugs 处理，mapping 按 sources（source_sys 列表）处理，quarantine 全量
// 搬入该域。逐个对象「先拷到新键再删旧键」；目标键已存在时跳过拷贝（不覆盖
// 新对象），旧键仍在则删掉旧键。幂等：重复执行不重复搬运、不覆盖已有新对象。
// 不注入本体文件里的 domain 字段——由写方负责。搬完后对该域每个 slug 重建索引。
func (p *Processor) MigrateDomain(domain string, slugs, sources []string) (MigrateResult, error) {
	if !ontology.ValidDomain(domain) {
		return MigrateResult{}, fmt.Errorf("domain 不合法（仅允许 [a-z][a-z0-9-]*）：%q", domain)
	}
	if len(slugs) == 0 {
		return MigrateResult{}, fmt.Errorf("至少需要一个 slug")
	}
	for _, slug := range slugs {
		if !validSlug(slug) {
			return MigrateResult{}, fmt.Errorf("slug 不合法（仅允许 [a-z][a-z0-9-]*）：%q", slug)
		}
	}
	for _, sys := range sources {
		if !IsSafeID(sys) {
			return MigrateResult{}, fmt.Errorf("source_sys 仅允许 [A-Za-z0-9_-]+：%q", sys)
		}
	}

	res := MigrateResult{Rebuilt: map[string]int{}}
	// ontology/{slug}.yaml 与 counter/{slug}_seq.txt：单对象位置。
	for _, slug := range slugs {
		oldOnt := p.layout.OntologyPrefix + slug + ".yaml"
		newOnt := p.layout.OntologyKey(domain, slug)
		moved, err := p.moveObject(oldOnt, newOnt)
		if err != nil {
			return res, err
		}
		if moved {
			res.Moved++
		}
		oldCounter := p.layout.CounterPrefix + slug + "_seq.txt"
		newCounter := p.layout.CounterKey(domain, slug)
		moved, err = p.moveObject(oldCounter, newCounter)
		if err != nil {
			return res, err
		}
		if moved {
			res.Moved++
		}
		// golden/{slug}/… 整目录对象。
		oldGolden := p.layout.GoldenPrefix + slug + "/"
		newGolden := p.layout.GoldenPrefixFor(domain, slug)
		n, err := p.movePrefix(oldGolden, newGolden)
		if err != nil {
			return res, err
		}
		res.Moved += n
	}
	// mapping/{source_sys}/…：只搬指定的来源系统。
	for _, sys := range sources {
		oldMapping := p.layout.MappingPrefix + sys + "/"
		newMapping := p.layout.DomainPrefix(domain) + p.layout.MappingPrefix + sys + "/"
		n, err := p.movePrefix(oldMapping, newMapping)
		if err != nil {
			return res, err
		}
		res.Moved += n
	}
	// quarantine/…
	n, err := p.movePrefix(p.layout.QuarantinePrefix, p.layout.QuarantinePrefixFor(domain))
	if err != nil {
		return res, err
	}
	res.Moved += n

	for _, slug := range slugs {
		count, err := p.RebuildIndex(domain, slug)
		if err != nil {
			return res, err
		}
		res.Rebuilt[slug] = count
	}
	return res, nil
}

// movePrefix 把 oldPrefix 下的对象逐个搬到 newPrefix 下；跳过目录占位。
func (p *Processor) movePrefix(oldPrefix, newPrefix string) (int, error) {
	objs, err := p.st.List(oldPrefix)
	if err != nil {
		return 0, fmt.Errorf("列举旧位置 %s 失败：%w", oldPrefix, err)
	}
	moved := 0
	for _, obj := range objs {
		key := obj.Key
		if strings.HasSuffix(key, "/") {
			continue
		}
		rel := strings.TrimPrefix(key, oldPrefix)
		if rel == "" {
			continue
		}
		ok, err := p.moveObject(key, newPrefix+rel)
		if err != nil {
			return moved, err
		}
		if ok {
			moved++
		}
	}
	return moved, nil
}

// moveObject 把一个对象从旧键搬到新键：新键不存在时先拷贝，再删旧键；
// 新键已存在时不覆盖（幂等跳过）。返回是否实际处理了旧对象。
func (p *Processor) moveObject(oldKey, newKey string) (bool, error) {
	raw, oldFound, err := p.st.Get(oldKey)
	if err != nil {
		return false, fmt.Errorf("读取旧对象 %s 失败：%w", oldKey, err)
	}
	if !oldFound {
		return false, nil
	}
	_, newFound, err := p.st.Get(newKey)
	if err != nil {
		return false, fmt.Errorf("读取新对象 %s 失败：%w", newKey, err)
	}
	if !newFound {
		if err := p.st.Put(newKey, raw); err != nil {
			return false, fmt.Errorf("写入新对象 %s 失败：%w", newKey, err)
		}
	}
	if err := p.st.Delete(oldKey); err != nil {
		return false, fmt.Errorf("删除旧对象 %s 失败：%w", oldKey, err)
	}
	return true, nil
}

func validSlug(slug string) bool {
	if slug == "" {
		return false
	}
	for _, r := range slug {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
			return false
		}
	}
	return slug[0] >= 'a' && slug[0] <= 'z'
}
