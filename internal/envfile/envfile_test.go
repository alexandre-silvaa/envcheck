package envfile

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		want       map[string]string
		duplicates []string
	}{
		{
			name:  "arquivo vazio",
			input: "",
			want:  map[string]string{},
		},
		{
			name:  "pares simples",
			input: "A=1\nB=dois\n",
			want:  map[string]string{"A": "1", "B": "dois"},
		},
		{
			name:  "ignora comentários e linhas em branco",
			input: "# comentário\n\nA=1\n   # outro\n",
			want:  map[string]string{"A": "1"},
		},
		{
			name:  "prefixo export",
			input: "export A=1\nexport   B=2\n",
			want:  map[string]string{"A": "1", "B": "2"},
		},
		{
			name:  "espaços ao redor do igual",
			input: "A = 1\n",
			want:  map[string]string{"A": "1"},
		},
		{
			name:  "aspas duplas com escapes",
			input: `A="oi\nmundo \"x\""` + "\n",
			want:  map[string]string{"A": "oi\nmundo \"x\""},
		},
		{
			name:  "aspas simples são literais",
			input: `A='oi\nmundo'` + "\n",
			want:  map[string]string{"A": `oi\nmundo`},
		},
		{
			name:  "comentário inline em valor sem aspas",
			input: "A=1 # comentário\n",
			want:  map[string]string{"A": "1"},
		},
		{
			name:  "hash dentro de aspas não é comentário",
			input: `A="a # b"` + "\n",
			want:  map[string]string{"A": "a # b"},
		},
		{
			name:  "valor vazio",
			input: "A=\nB=\"\"\n",
			want:  map[string]string{"A": "", "B": ""},
		},
		{
			name:  "valor multilinha entre aspas",
			input: "A=\"linha1\nB=falso\nlinha3\"\nC=3\n",
			want:  map[string]string{"A": "linha1\nB=falso\nlinha3", "C": "3"},
		},
		{
			name:  "finais de linha CRLF",
			input: "A=1\r\nB=2\r\n",
			want:  map[string]string{"A": "1", "B": "2"},
		},
		{
			name:       "chave duplicada: vale a última e avisa",
			input:      "A=1\nB=2\nA=3\n",
			want:       map[string]string{"A": "3", "B": "2"},
			duplicates: []string{"A"},
		},
		{
			name:  "linha sem igual é ignorada",
			input: "SOLTA\nA=1\n",
			want:  map[string]string{"A": "1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if !reflect.DeepEqual(got.Values, tt.want) {
				t.Errorf("Values = %#v, quero %#v", got.Values, tt.want)
			}
			if !reflect.DeepEqual(got.Duplicates, tt.duplicates) {
				t.Errorf("Duplicates = %#v, quero %#v", got.Duplicates, tt.duplicates)
			}
		})
	}
}

func TestParseAspaNaoFechada(t *testing.T) {
	_, err := Parse(strings.NewReader("A=1\nB=\"sem fim\nC=3\n"))
	if err == nil {
		t.Fatal("esperava erro para aspa não fechada")
	}
	if !strings.Contains(err.Error(), "linha 2") {
		t.Errorf("erro deveria citar a linha 2, veio: %v", err)
	}
}

func TestKeys(t *testing.T) {
	f := File{Values: map[string]string{"B": "2", "A": "1", "C": "3"}}
	want := []string{"A", "B", "C"}
	if got := f.Keys(); !reflect.DeepEqual(got, want) {
		t.Errorf("Keys() = %v, quero %v", got, want)
	}
}

func TestParseFileInexistente(t *testing.T) {
	if _, err := ParseFile("nao-existe.env"); err == nil {
		t.Fatal("esperava erro para arquivo inexistente")
	}
}
