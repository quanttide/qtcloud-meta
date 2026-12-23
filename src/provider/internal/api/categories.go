package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/quanttide/qtcloud-meta-provider/internal/store"
)

// cell 是范畴的原子条目：name 是稳定标识（与 lite 的 TS 模型同形），label 是中文名。
type cell struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

// grid 是九宫格：rows × cols 与 cells 一一对应。
type grid struct {
	Name   string   `json:"name"`
	Title  string   `json:"title"`
	RowDim string   `json:"rowDim"`
	ColDim string   `json:"colDim"`
	Rows   []string `json:"rows"`
	Cols   []string `json:"cols"`
	Cells  [][]cell `json:"cells"`
}

// ungriddedCategory 是不占格的标准范畴。
type ungriddedCategory struct {
	Cell cell   `json:"cell"`
	Role string `json:"role"`
}

// categoryData 是 categories.json 的对象形状；字段名与 lite 的 TS 模型一致，不改动。
type categoryData struct {
	Source    string              `json:"source"`
	UpdatedAt string              `json:"updatedAt"`
	Grids     []grid              `json:"grids"`
	Ungridded []ungriddedCategory `json:"ungridded"`
}

// Categories 是启动时加载一次的只读范畴数据，请求时不再回源对象存储。
// found=false 表示对象尚未上传：进程照常启动，两个范畴端点回 404 not_found。
type Categories struct {
	raw   []byte
	data  categoryData
	found bool
}

// Found 报告启动时是否读到了范畴对象。
func (c *Categories) Found() bool { return c != nil && c.found }

// LoadCategories 从 store 加载范畴对象一次并缓存。
// Load 返回 error（鉴权、网络、桶不存在、本地读失败）或对象不是合法 JSON 时上抛，
// 由启动路径决定拒绝启动；found=false 不是错误，返回空数据。
func LoadCategories(st store.Store) (*Categories, error) {
	raw, found, err := st.Load()
	if err != nil {
		return nil, fmt.Errorf("加载范畴数据失败：%w", err)
	}
	if !found {
		return &Categories{}, nil
	}
	return NewCategories(raw)
}

// NewCategories 解析一份范畴对象原文并缓存，供启动装配与测试用。
func NewCategories(raw []byte) (*Categories, error) {
	var data categoryData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("解析范畴数据失败：%w", err)
	}
	return &Categories{raw: raw, data: data, found: true}, nil
}

// gridCategoryDetail 是格内范畴的单条响应形状。
type gridCategoryDetail struct {
	Name      string `json:"name"`
	Label     string `json:"label"`
	Grid      string `json:"grid"`
	GridTitle string `json:"gridTitle"`
	Row       string `json:"row"`
	Col       string `json:"col"`
}

// ungriddedCategoryDetail 是不占格范畴的单条响应形状。
type ungriddedCategoryDetail struct {
	Name      string `json:"name"`
	Label     string `json:"label"`
	Ungridded bool   `json:"ungridded"`
	Role      string `json:"role"`
}

// CategoriesHandler 提供两个只读端点：GET /categories 与 GET /categories/{name}。
// 两者公开、不校验身份（与 /healthz、/version 同条口径）。
type CategoriesHandler struct {
	Cats *Categories
}

func NewCategoriesHandler(cats *Categories) *CategoriesHandler {
	return &CategoriesHandler{Cats: cats}
}

func (h *CategoriesHandler) ServeList(w http.ResponseWriter, _ *http.Request) {
	if h.Cats == nil || !h.Cats.found {
		WriteError(w, "not_found", "范畴数据不存在", http.StatusNotFound)
		return
	}
	// 原样返回 categories.json 的对象内容：不添不改字段。
	WriteJSON(w, json.RawMessage(h.Cats.raw), http.StatusOK)
}

func (h *CategoriesHandler) ServeGET(w http.ResponseWriter, r *http.Request) {
	if h.Cats == nil || !h.Cats.found {
		WriteError(w, "not_found", "范畴数据不存在", http.StatusNotFound)
		return
	}
	name := strings.TrimSpace(r.PathValue("name"))
	if name != "" {
		for _, g := range h.Cats.data.Grids {
			for i, row := range g.Rows {
				if i >= len(g.Cells) {
					continue
				}
				for j, col := range g.Cols {
					if j >= len(g.Cells[i]) {
						continue
					}
					c := g.Cells[i][j]
					if strings.EqualFold(c.Name, name) {
						WriteJSON(w, gridCategoryDetail{
							Name:      c.Name,
							Label:     c.Label,
							Grid:      g.Name,
							GridTitle: g.Title,
							Row:       row,
							Col:       col,
						}, http.StatusOK)
						return
					}
				}
			}
		}
		for _, u := range h.Cats.data.Ungridded {
			if strings.EqualFold(u.Cell.Name, name) {
				WriteJSON(w, ungriddedCategoryDetail{
					Name:      u.Cell.Name,
					Label:     u.Cell.Label,
					Ungridded: true,
					Role:      u.Role,
				}, http.StatusOK)
				return
			}
		}
	}
	WriteError(w, "not_found", "范畴不存在："+name, http.StatusNotFound)
}
