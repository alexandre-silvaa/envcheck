package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alexandre-silvaa/envcheck/internal/diff"
)

func sample() []FileReport {
	return []FileReport{{
		Name: ".env.prod",
		Result: diff.Result{
			Missing: []string{"DB_URL"},
			Extra:   []string{"LEGADO"},
			Changed: []diff.Change{{Key: "API_KEY", Ref: "valor-ref", Other: "valor-outro"}},
		},
	}}
}

func TestTable(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, ".env.example", sample(), Options{Format: FormatTable}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{".env.example", ".env.prod", "ausentes (1)", "- DB_URL", "extras (1)", "+ LEGADO", "valores diferentes (1)", "API_KEY"} {
		if !strings.Contains(out, want) {
			t.Errorf("saída deveria conter %q:\n%s", want, out)
		}
	}
}

func TestTableSemDiferencas(t *testing.T) {
	var buf bytes.Buffer
	reports := []FileReport{{Name: ".env"}}
	if err := Write(&buf, ".env.example", reports, Options{Format: FormatTable}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "sem diferenças") {
		t.Errorf("esperava 'sem diferenças':\n%s", buf.String())
	}
}

func TestValoresMascaradosPorPadrao(t *testing.T) {
	for _, format := range []Format{FormatTable, FormatJSON} {
		var buf bytes.Buffer
		if err := Write(&buf, ".env.example", sample(), Options{Format: format}); err != nil {
			t.Fatal(err)
		}
		out := buf.String()
		if strings.Contains(out, "valor-ref") || strings.Contains(out, "valor-outro") {
			t.Errorf("formato %s vazou valores sem Reveal:\n%s", format, out)
		}
		if !strings.Contains(out, "API_KEY") {
			t.Errorf("formato %s deveria citar a chave API_KEY:\n%s", format, out)
		}
	}
}

func TestRevealMostraValores(t *testing.T) {
	for _, format := range []Format{FormatTable, FormatJSON} {
		var buf bytes.Buffer
		if err := Write(&buf, ".env.example", sample(), Options{Format: format, Reveal: true}); err != nil {
			t.Fatal(err)
		}
		out := buf.String()
		if !strings.Contains(out, "valor-ref") || !strings.Contains(out, "valor-outro") {
			t.Errorf("formato %s deveria mostrar valores com Reveal:\n%s", format, out)
		}
	}
}

func TestJSONEstrutura(t *testing.T) {
	var buf bytes.Buffer
	reports := append(sample(), FileReport{Name: ".env.staging"})
	if err := Write(&buf, ".env.example", reports, Options{Format: FormatJSON}); err != nil {
		t.Fatal(err)
	}

	var got struct {
		Reference string `json:"reference"`
		Files     []struct {
			File    string           `json:"file"`
			Missing []string         `json:"missing"`
			Extra   []string         `json:"extra"`
			Changed []map[string]any `json:"changed"`
		} `json:"files"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, buf.String())
	}
	if got.Reference != ".env.example" || len(got.Files) != 2 {
		t.Fatalf("estrutura inesperada: %+v", got)
	}
	// Listas vazias devem ser [] e não null, para facilitar o uso com jq.
	if !strings.Contains(buf.String(), `"missing": []`) {
		t.Errorf("listas vazias deveriam ser []:\n%s", buf.String())
	}
	if _, ok := got.Files[0].Changed[0]["ref"]; ok {
		t.Error("campo 'ref' não deveria existir sem Reveal")
	}
}

func TestFormatoInvalido(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, "x", nil, Options{Format: "xml"}); err == nil {
		t.Fatal("esperava erro para formato inválido")
	}
}
