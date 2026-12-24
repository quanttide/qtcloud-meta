package mdm

import "fmt"

// Submit 的四种结果状态，与 HTTP 映射一一对应。
const (
	SubmitCreated          = "created"
	SubmitMerged           = "merged"
	SubmitValidationFailed = "validation_failed"
	SubmitQuarantined      = "quarantined"
)

// SubmitResult 是一次同步提交的处理结果。
type SubmitResult struct {
	Status        string // created / merged / validation_failed / quarantined
	MDMID         string // created / merged 时的主数据锚点
	Rule          string // validation_failed / quarantined 时的规则名
	Reason        string // validation_failed / quarantined 时的原因
	QuarantineKey string // quarantined 时写入的隔离对象键
}

// Submit 同步处理一条待判数据（POST /golden 的写入面）：
// 外壳与本体校验不过时返回 validation_failed（不落任何对象）；通过后
// 复用 process 的同一套处理逻辑（识别 → 新建或合并 → 写 mapping /
// 黄金记录 / index / counter），冲突等无法判定的情况写 quarantine 与
// .error.json 并返回 quarantined。内部存储、本体或索引故障一律返回 error，
// 不伪装成功。
func (p *Processor) Submit(domain, slug string, raw []byte) (SubmitResult, error) {
	rec, violation := parseInbox(raw)
	if violation != nil {
		return SubmitResult{Status: SubmitValidationFailed, Rule: violation.Rule, Reason: violation.Reason}, nil
	}
	ont, err := p.loadOntology(domain, slug)
	if err != nil {
		return SubmitResult{}, err
	}
	if violation := ont.ValidateData(rec.Data); violation != nil {
		return SubmitResult{Status: SubmitValidationFailed, Rule: violation.Rule, Reason: violation.Reason}, nil
	}
	index, err := p.loadIndex(domain, slug)
	if err != nil {
		return SubmitResult{}, err
	}
	now := p.now()
	outcome, mdmID, rule, reason, err := p.processRecord(ont, domain, slug, index, rec, now)
	if err != nil {
		return SubmitResult{}, err
	}
	if outcome == outcomeQuarantine {
		base := fmt.Sprintf("api_%s_%s", rec.SourceSys, rec.SourceID)
		qKey, err := p.quarantineObject(domain, base, "POST /domains/"+domain+"/golden/"+slug, raw, rec, rule, reason, now)
		if err != nil {
			return SubmitResult{}, err
		}
		return SubmitResult{
			Status:        SubmitQuarantined,
			Rule:          rule,
			Reason:        reason,
			QuarantineKey: qKey,
		}, nil
	}
	return SubmitResult{Status: outcome, MDMID: mdmID}, nil
}
