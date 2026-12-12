package diff

import (
	"reflect"
	"testing"

	"github.com/alexandre-silvaa/envcheck/internal/envfile"
)

func file(kv map[string]string) envfile.File {
	return envfile.File{Values: kv}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name        string
		ref, other  map[string]string
		opts        Options
		wantMissing []string
		wantExtra   []string
		wantChanged []Change
	}{
		{
			name:  "iguais",
			ref:   map[string]string{"A": "1", "B": "2"},
			other: map[string]string{"A": "x", "B": "y"},
		},
		{
			name:        "faltando e sobrando, ordenados",
			ref:         map[string]string{"A": "1", "B": "2", "C": "3"},
			other:       map[string]string{"A": "1", "Z": "9", "Y": "8"},
			wantMissing: []string{"B", "C"},
			wantExtra:   []string{"Y", "Z"},
		},
		{
			name:        "ignora chaves informadas nos dois lados",
			ref:         map[string]string{"A": "1", "SECRETA": "x"},
			other:       map[string]string{"A": "1", "OUTRA": "y"},
			opts:        Options{Ignore: []string{"SECRETA", "OUTRA"}},
			wantMissing: nil,
			wantExtra:   nil,
		},
		{
			name:  "sem CompareValues, valores diferentes não aparecem",
			ref:   map[string]string{"A": "1"},
			other: map[string]string{"A": "2"},
		},
		{
			name:        "com CompareValues, lista valores diferentes",
			ref:         map[string]string{"A": "1", "B": "igual"},
			other:       map[string]string{"A": "2", "B": "igual"},
			opts:        Options{CompareValues: true},
			wantChanged: []Change{{Key: "A", Ref: "1", Other: "2"}},
		},
		{
			name:  "CompareValues respeita ignore",
			ref:   map[string]string{"A": "1"},
			other: map[string]string{"A": "2"},
			opts:  Options{CompareValues: true, Ignore: []string{"A"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compare(file(tt.ref), file(tt.other), tt.opts)
			if !reflect.DeepEqual(got.Missing, tt.wantMissing) {
				t.Errorf("Missing = %v, quero %v", got.Missing, tt.wantMissing)
			}
			if !reflect.DeepEqual(got.Extra, tt.wantExtra) {
				t.Errorf("Extra = %v, quero %v", got.Extra, tt.wantExtra)
			}
			if !reflect.DeepEqual(got.Changed, tt.wantChanged) {
				t.Errorf("Changed = %v, quero %v", got.Changed, tt.wantChanged)
			}
		})
	}
}

func TestHasDifferences(t *testing.T) {
	if (Result{}).HasDifferences() {
		t.Error("Result vazio não deveria ter diferenças")
	}
	for _, r := range []Result{
		{Missing: []string{"A"}},
		{Extra: []string{"A"}},
		{Changed: []Change{{Key: "A"}}},
	} {
		if !r.HasDifferences() {
			t.Errorf("%+v deveria ter diferenças", r)
		}
	}
}

// Garante a regra de segurança: por padrão nenhum valor entra no resultado.
func TestCompareNaoVazaValoresPorPadrao(t *testing.T) {
	ref := file(map[string]string{"A": "segredo-ref"})
	other := file(map[string]string{"A": "segredo-other", "B": "segredo-b"})
	got := Compare(ref, other, Options{})
	if len(got.Changed) != 0 {
		t.Fatalf("Changed deveria estar vazio, veio %v", got.Changed)
	}
}
