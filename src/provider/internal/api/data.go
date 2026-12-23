package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"

	"github.com/quanttide/qtcloud-meta-provider/internal/mdm"
	"github.com/quanttide/qtcloud-meta-provider/internal/ontology"
	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

// maxSubmitBody 是 POST /golden 请求体上限（1 MiB）。
const maxSubmitBody = 1 << 20

// maxOntologyBody 是 PUT /ontology 请求体上限（1 MiB）。
const maxOntologyBody = 1 << 20

var mdmIDPattern = regexp.MustCompile(`^MDM-C-[0-9]{6}$`)

var quarantineNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*\.json$`)

// DataHandler 是主数据 REST 读写口：数据面仍是对象存储里的那些对象
// （ontology / golden / mapping / index / quarantine），REST 是它们之上的
// 读写口。读面公开、免鉴权；写面（POST /golden、PUT /ontology）按身份云回查判人。
// 本体不缓存在进程内：读、写后读与处理都直接从对象存储读取，PUT 成功即对后续请求生效。
type DataHandler struct {
	Store  store.Store
	Layout mdm.Layout
	Proc   *mdm.Processor
}

// NewDataHandler 装配主数据读写口；对象键与前缀全部来自 mdm.Layout（配置派生）。
func NewDataHandler(st store.Store, layout mdm.Layout) *DataHandler {
	return &DataHandler{
		Store:  st,
		Layout: layout,
		Proc:   mdm.NewProcessor(st, layout),
	}
}

// writeRawJSON 原样写一个 JSON 对象（不重新编码、不添不改字段）。
func writeRawJSON(w http.ResponseWriter, raw []byte, status int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

// ServeGoldenList GET /golden：列举黄金记录（排除 index.json），?limit= 截断。
func (h *DataHandler) ServeGoldenList(w http.ResponseWriter, r *http.Request) {
	limit := 0
	if v := strings.TrimSpace(r.URL.Query().Get("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			WriteError(w, "invalid_argument", "limit 必须为正整数", http.StatusBadRequest)
			return
		}
		limit = n
	}
	objs, err := h.Store.List(h.Layout.GoldenPrefix)
	if err != nil {
		WriteError(w, "internal_error", "列举黄金记录失败："+err.Error(), http.StatusInternalServerError)
		return
	}
	items := make([]json.RawMessage, 0)
	for _, obj := range objs {
		key := obj.Key
		if strings.HasSuffix(key, "/") {
			continue
		}
		rel := strings.TrimPrefix(key, h.Layout.GoldenPrefix)
		if rel == "index.json" || strings.Contains(rel, "/") || !strings.HasSuffix(rel, ".json") {
			continue
		}
		raw, found, err := h.Store.Get(key)
		if err != nil {
			WriteError(w, "internal_error", "读取黄金记录失败："+err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			continue
		}
		if !json.Valid(raw) {
			WriteError(w, "internal_error", "黄金记录不是合法 JSON："+key, http.StatusInternalServerError)
			return
		}
		items = append(items, json.RawMessage(raw))
		if limit > 0 && len(items) >= limit {
			break
		}
	}
	WriteJSON(w, items, http.StatusOK)
}

// ServeGolden GET /golden/{mdm_id}：单条黄金记录。
func (h *DataHandler) ServeGolden(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("mdm_id"))
	if !mdmIDPattern.MatchString(id) {
		WriteError(w, "invalid_argument", "mdm_id 格式不合法（应为 MDM-C-{6位序号}）："+id, http.StatusBadRequest)
		return
	}
	h.serveObject(w, h.Layout.GoldenKey(id), "黄金记录不存在："+id)
}

// ServeIndex GET /golden/index：倒排索引原文。
func (h *DataHandler) ServeIndex(w http.ResponseWriter, _ *http.Request) {
	h.serveObject(w, h.Layout.IndexKey(), "倒排索引不存在")
}

// ServeMapping GET /mapping/{source_sys}/{source_id}：映射查询。
func (h *DataHandler) ServeMapping(w http.ResponseWriter, r *http.Request) {
	sys := r.PathValue("source_sys")
	id := r.PathValue("source_id")
	if !mdm.IsSafeID(sys) || !mdm.IsSafeID(id) {
		WriteError(w, "invalid_argument", "source_sys 与 source_id 仅允许 [A-Za-z0-9_-]+", http.StatusBadRequest)
		return
	}
	h.serveObject(w, h.Layout.MappingKey(sys, id), "映射不存在："+sys+"/"+id)
}

// PutOntologyHandler PUT /ontology：整份替换唯一本体对象。
// 需要 Authorization: Bearer...判人（失败一律 identity.WriteHTTPError）；
// 请求体为本体 YAML 原文（不强制 Content-Type，宽容接受 text/yaml、
// application/yaml 或纯文本）；写入前用 internal/ontology 的同一套解析与校验，
// 不合规回 400 validation_failed 且不覆盖已有本体；合规覆盖写 cfg.OntologyKey
// 并回 200 {"object":"<OntologyKey>"}；写失败 500 internal_error。
// 本体不缓存在进程内，写成功后后续 GET /ontology 与 POST /golden 立即读到新本体。
func (h *DataHandler) PutOntologyHandler(auth *identity.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if auth == nil {
			WriteError(w, "internal_error", "身份客户端未配置", http.StatusInternalServerError)
			return
		}
		if _, err := auth.UserInfo(r.Context(), r.Header.Get("Authorization")); err != nil {
			identity.WriteHTTPError(w, err)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxOntologyBody+1))
		if err != nil {
			WriteError(w, "invalid_argument", "读取请求体失败："+err.Error(), http.StatusBadRequest)
			return
		}
		if len(body) > maxOntologyBody {
			WriteError(w, "payload_too_large", "请求体过大（上限 1 MiB）", http.StatusRequestEntityTooLarge)
			return
		}
		if strings.TrimSpace(string(body)) == "" {
			WriteError(w, "validation_failed", "本体无效：请求体为空", http.StatusBadRequest)
			return
		}
		if _, err := ontology.Parse(body); err != nil {
			WriteError(w, "validation_failed", err.Error(), http.StatusBadRequest)
			return
		}
		if err := h.Store.Put(h.Layout.OntologyKey, body); err != nil {
			WriteError(w, "internal_error", "写入本体失败："+err.Error(), http.StatusInternalServerError)
			return
		}
		WriteJSON(w, map[string]string{"object": h.Layout.OntologyKey}, http.StatusOK)
	}
}

// ServeOntology GET /ontology：本体文件原文（YAML）。
func (h *DataHandler) ServeOntology(w http.ResponseWriter, _ *http.Request) {
	raw, found, err := h.Store.Get(h.Layout.OntologyKey)
	if err != nil {
		WriteError(w, "internal_error", "读取本体失败："+err.Error(), http.StatusInternalServerError)
		return
	}
	if !found {
		WriteError(w, "not_found", "本体文件不存在", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

// serveObject 原样读取一个存储对象；读失败 500、不存在 404，不伪装空。
func (h *DataHandler) serveObject(w http.ResponseWriter, key, notFoundMessage string) {
	raw, found, err := h.Store.Get(key)
	if err != nil {
		WriteError(w, "internal_error", "读取对象失败："+err.Error(), http.StatusInternalServerError)
		return
	}
	if !found {
		WriteError(w, "not_found", notFoundMessage, http.StatusNotFound)
		return
	}
	writeRawJSON(w, raw, http.StatusOK)
}

// QuarantineItem 是隔离区列表的一行：对象名 + 对应 .error.json 的规则与原因。
type QuarantineItem struct {
	Name         string `json:"name"`
	Rule         string `json:"rule"`
	Reason       string `json:"reason"`
	FailedAt     string `json:"failed_at,omitempty"`
	SourceObject string `json:"source_object,omitempty"`
	SourceSys    string `json:"source_sys,omitempty"`
	SourceID     string `json:"source_id,omitempty"`
}

// ServeQuarantineList GET /quarantine：隔离区列表（含 .error.json 的 rule/reason）。
func (h *DataHandler) ServeQuarantineList(w http.ResponseWriter, _ *http.Request) {
	prefix := h.Layout.QuarantinePrefix
	objs, err := h.Store.List(prefix)
	if err != nil {
		WriteError(w, "internal_error", "列举隔离区失败："+err.Error(), http.StatusInternalServerError)
		return
	}
	names := make([]string, 0)
	for _, obj := range objs {
		key := obj.Key
		if strings.HasSuffix(key, "/") {
			continue
		}
		rel := strings.TrimPrefix(key, prefix)
		if strings.Contains(rel, "/") || !strings.HasSuffix(rel, ".json") || strings.HasSuffix(rel, ".error.json") {
			continue
		}
		names = append(names, rel)
	}
	sort.Strings(names)

	items := make([]QuarantineItem, 0, len(names))
	for _, name := range names {
		item := QuarantineItem{Name: name}
		base := strings.TrimSuffix(name, ".json")
		errKey := prefix + base + ".error.json"
		raw, found, err := h.Store.Get(errKey)
		if err != nil {
			WriteError(w, "internal_error", "读取隔离错误对象失败："+err.Error(), http.StatusInternalServerError)
			return
		}
		if found {
			var rec mdm.ErrorRecord
			if err := json.Unmarshal(raw, &rec); err != nil {
				WriteError(w, "internal_error", "隔离错误对象不是合法 JSON："+errKey, http.StatusInternalServerError)
				return
			}
			item.Rule = rec.Rule
			item.Reason = rec.Reason
			item.FailedAt = rec.FailedAt
			item.SourceObject = rec.SourceObject
			item.SourceSys = rec.SourceSys
			item.SourceID = rec.SourceID
		}
		items = append(items, item)
	}
	WriteJSON(w, items, http.StatusOK)
}

// ServeQuarantineObject GET /quarantine/{name}：单个隔离对象原文。
func (h *DataHandler) ServeQuarantineObject(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !quarantineNamePattern.MatchString(name) || strings.Contains(name, "..") {
		WriteError(w, "invalid_argument", "隔离对象名不合法："+name, http.StatusBadRequest)
		return
	}
	h.serveObject(w, h.Layout.QuarantinePrefix+name, "隔离对象不存在："+name)
}

// SubmitHandler POST /golden：同步写入一条待判数据。
// 需要 Authorization: Bearer，先回查身份云判人（失败一律 identity.WriteHTTPError）；
// 通过后按本体校验（不过 400 validation_failed），再复用 process 同一套处理逻辑：
// 新建/合并 201、冲突进隔离 422 quarantined。
func (h *DataHandler) SubmitHandler(auth *identity.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if auth == nil {
			WriteError(w, "internal_error", "身份客户端未配置", http.StatusInternalServerError)
			return
		}
		if _, err := auth.UserInfo(r.Context(), r.Header.Get("Authorization")); err != nil {
			identity.WriteHTTPError(w, err)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxSubmitBody+1))
		if err != nil {
			WriteError(w, "invalid_argument", "读取请求体失败："+err.Error(), http.StatusBadRequest)
			return
		}
		if len(body) > maxSubmitBody {
			WriteError(w, "invalid_argument", "请求体过大（上限 1 MiB）", http.StatusBadRequest)
			return
		}
		res, err := h.Proc.Submit(body)
		if err != nil {
			WriteError(w, "internal_error", "处理失败："+err.Error(), http.StatusInternalServerError)
			return
		}
		switch res.Status {
		case mdm.SubmitCreated, mdm.SubmitMerged:
			WriteJSON(w, map[string]string{"mdm_id": res.MDMID, "action": res.Status}, http.StatusCreated)
		case mdm.SubmitValidationFailed:
			WriteError(w, "validation_failed", res.Rule+"："+res.Reason, http.StatusBadRequest)
		case mdm.SubmitQuarantined:
			WriteError(w, "quarantined", fmt.Sprintf("%s：%s", res.Rule, res.Reason), http.StatusUnprocessableEntity)
		default:
			WriteError(w, "internal_error", "未知处理结果："+res.Status, http.StatusInternalServerError)
		}
	}
}
