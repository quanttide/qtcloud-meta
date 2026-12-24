package mdm

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-meta-provider/internal/ontology"
)

type conformanceCases struct {
	OntologyInvalid []struct {
		Name string `json:"name"`
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"ontologyInvalid"`
	PendingValid []struct {
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	} `json:"pendingValid"`
	PendingInvalid []struct {
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	} `json:"pendingInvalid"`
}

// 与 CLI 共读 fixtures/conformance：同一份本体与待判数据，两端判据结果必须一致。
func TestConformanceFixtures(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "..", "fixtures", "conformance")
	ontologyYAML, err := os.ReadFile(filepath.Join(dir, "ontology.yaml"))
	if err != nil {
		t.Fatalf("读共享本体夹具：%v", err)
	}
	rawCases, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatalf("读共享用例清单：%v", err)
	}
	var cases conformanceCases
	if err := json.Unmarshal(rawCases, &cases); err != nil {
		t.Fatalf("解析共享用例清单：%v", err)
	}

	base, err := ontology.Parse(ontologyYAML)
	if err != nil {
		t.Fatalf("共享本体应合规：%v", err)
	}

	for _, tc := range cases.OntologyInvalid {
		mutated := strings.Replace(string(ontologyYAML), tc.From, tc.To, 1)
		if mutated == string(ontologyYAML) {
			t.Fatalf("%s：变异未命中夹具原文", tc.Name)
		}
		if _, err := ontology.Parse([]byte(mutated)); err == nil {
			t.Errorf("%s：应判本体不合规，但解析通过", tc.Name)
		}
	}

	for _, tc := range cases.PendingValid {
		rec, violation := parseInbox([]byte(tc.Input))
		if violation != nil {
			t.Errorf("%s：外壳应合规，实为 %s：%s", tc.Name, violation.Rule, violation.Reason)
			continue
		}
		if violation := base.ValidateData(rec.Data); violation != nil {
			t.Errorf("%s：属性应合规，实为 %s：%s", tc.Name, violation.Rule, violation.Reason)
		}
	}

	for _, tc := range cases.PendingInvalid {
		rec, violation := parseInbox([]byte(tc.Input))
		if violation == nil {
			violation = base.ValidateData(rec.Data)
		}
		if violation == nil {
			t.Errorf("%s：应判待判数据不合规，但校验通过", tc.Name)
		}
	}
}
