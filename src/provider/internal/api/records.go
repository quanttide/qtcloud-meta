package api

import (
	"fmt"
	"io"
	"net/http"

	"github.com/quanttide/qtcloud-meta-provider/internal/mdm"
	"github.com/quanttide/qtcloud-meta-provider/internal/ontology"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

// maxRecordBodyBytes 是 POST /records 请求体上限，防止无界读入。
const maxRecordBodyBytes = 1 << 20

// Records 提供唯一的写入端点 POST /records：接收一条父登记原始对象
// （source_sys / source_id / data，字段与 inbox 对象同形），先用现有
// ontology + mdm 口径校验，通过后写入 inbox/<source_sys>_<source_id>.json。
// 不提供同步查询；写入后仍由 process 子命令消费。
type Records struct {
	st     store.Store
	layout mdm.Layout
}

// NewRecords 装配记录创建端点；store 与对象布局来自启动配置。
func NewRecords(st store.Store, layout mdm.Layout) *Records {
	return &Records{st: st, layout: layout}
}

// RecordsHandler 处理 POST /records。端点公开、不校验身份（与 /categories 同口径）。
type RecordsHandler struct {
	Records *Records
}

func NewRecordsHandler(rec *Records) *RecordsHandler {
	return &RecordsHandler{Records: rec}
}

type recordCreatedResponse struct {
	Object string `json:"object"`
}

func (h *RecordsHandler) ServePOST(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.Records == nil || h.Records.st == nil {
		WriteError(w, "internal_error", "记录端点未装配", http.StatusInternalServerError)
		return
	}
	rec := h.Records

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRecordBodyBytes))
	if err != nil {
		WriteError(w, "validation_failed", "读取请求体失败："+err.Error(), http.StatusBadRequest)
		return
	}

	ont, err := rec.loadOntology()
	if err != nil {
		WriteError(w, "internal_error", err.Error(), http.StatusInternalServerError)
		return
	}

	inboxRec, violation := mdm.ValidateInbox(body, ont)
	if violation != nil {
		WriteError(w, "validation_failed", violation.Rule+"："+violation.Reason, http.StatusBadRequest)
		return
	}

	key := rec.layout.InboxKey(inboxRec.SourceSys, inboxRec.SourceID)
	if err := rec.st.Put(key, body); err != nil {
		WriteError(w, "internal_error", "写入 inbox 失败："+err.Error(), http.StatusInternalServerError)
		return
	}
	WriteJSON(w, recordCreatedResponse{Object: key}, http.StatusCreated)
}

// loadOntology 每次请求从对象存储重读本体，不在进程内缓存，与消费侧同口径。
// 读失败、本体缺失或本体无效一律返回错误，由调用方回 500，不伪装成功。
func (rec *Records) loadOntology() (*ontology.Ontology, error) {
	raw, found, err := rec.st.Get(rec.layout.OntologyKey)
	if err != nil {
		return nil, fmt.Errorf("读取本体 %s 失败：%w", rec.layout.OntologyKey, err)
	}
	if !found {
		return nil, fmt.Errorf("本体文件不存在：%s", rec.layout.OntologyKey)
	}
	ont, err := ontology.Parse(raw)
	if err != nil {
		return nil, err
	}
	return ont, nil
}
