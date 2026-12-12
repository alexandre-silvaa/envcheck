package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	segredoRef   = "segredo-da-referencia"
	segredoOutro = "segredo-do-outro"
)

// setup cria arquivos .env temporários e devolve seus caminhos.
func setup(t *testing.T) (ref, prod string) {
	t.Helper()
	dir := t.TempDir()
	ref = filepath.Join(dir, ".env.example")
	prod = filepath.Join(dir, ".env.prod")
	write(t, ref, "A=1\nB=2\nTOKEN="+segredoRef+"\n")
	write(t, prod, "A=1\nC=3\nTOKEN="+segredoOutro+"\n")
	return ref, prod
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errBuf bytes.Buffer
	cmd := New(&out, &errBuf)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errBuf.String(), err
}

func TestCompareMostraDiferencas(t *testing.T) {
	ref, prod := setup(t)
	out, _, err := run(t, "compare", ref, prod)
	if err != nil {
		t.Fatalf("sem --strict não deveria falhar: %v", err)
	}
	for _, want := range []string{"- B", "+ C"} {
		if !strings.Contains(out, want) {
			t.Errorf("saída deveria conter %q:\n%s", want, out)
		}
	}
}

func TestStrictRetornaCodigo1(t *testing.T) {
	ref, prod := setup(t)
	_, _, err := run(t, "compare", "--strict", ref, prod)
	var exitErr *ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("esperava ExitError com código 1, veio %v", err)
	}
}

func TestStrictSemDiferencasNaoFalha(t *testing.T) {
	ref, _ := setup(t)
	if _, _, err := run(t, "compare", "--strict", ref, ref); err != nil {
		t.Fatalf("arquivos iguais não deveriam falhar: %v", err)
	}
}

func TestIgnore(t *testing.T) {
	ref, prod := setup(t)
	out, _, err := run(t, "compare", "--strict", "--ignore", "B,C", ref, prod)
	if err != nil {
		t.Fatalf("com B e C ignorados não deveria haver diferença: %v\n%s", err, out)
	}
}

func TestMultiplosArquivos(t *testing.T) {
	ref, prod := setup(t)
	staging := filepath.Join(filepath.Dir(ref), ".env.staging")
	write(t, staging, "A=1\nB=2\nTOKEN=x\n")
	out, _, err := run(t, "compare", ref, prod, staging)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, ".env.prod") || !strings.Contains(out, ".env.staging") {
		t.Errorf("saída deveria ter os dois arquivos:\n%s", out)
	}
}

func TestJSON(t *testing.T) {
	ref, prod := setup(t)
	out, _, err := run(t, "compare", "--format", "json", ref, prod)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid([]byte(out)) {
		t.Errorf("saída não é JSON válido:\n%s", out)
	}
}

// Regra de segurança central do projeto.
func TestNenhumValorVazaPorPadrao(t *testing.T) {
	ref, prod := setup(t)
	for _, args := range [][]string{
		{"compare", ref, prod},
		{"compare", "--format", "json", ref, prod},
		{"compare", "--values", ref, prod},
		{"compare", "--values", "--format", "json", ref, prod},
	} {
		out, errOut, err := run(t, args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		for _, secret := range []string{segredoRef, segredoOutro} {
			if strings.Contains(out, secret) || strings.Contains(errOut, secret) {
				t.Errorf("%v vazou um valor (%q):\n%s%s", args, secret, out, errOut)
			}
		}
	}
}

func TestValuesDetectaMudancaMascarada(t *testing.T) {
	ref, prod := setup(t)
	out, _, err := run(t, "compare", "--values", ref, prod)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "TOKEN") {
		t.Errorf("--values deveria apontar TOKEN como diferente:\n%s", out)
	}
}

func TestRevealMostraValores(t *testing.T) {
	ref, prod := setup(t)
	out, _, err := run(t, "compare", "--values", "--reveal", ref, prod)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, segredoRef) || !strings.Contains(out, segredoOutro) {
		t.Errorf("--reveal deveria mostrar os valores:\n%s", out)
	}
}

func TestRevealExigeValues(t *testing.T) {
	ref, prod := setup(t)
	if _, _, err := run(t, "compare", "--reveal", ref, prod); err == nil {
		t.Fatal("--reveal sem --values deveria falhar")
	}
}

func TestFormatoInvalido(t *testing.T) {
	ref, prod := setup(t)
	if _, _, err := run(t, "compare", "--format", "xml", ref, prod); err == nil {
		t.Fatal("formato inválido deveria falhar")
	}
}

func TestAvisoDeDuplicata(t *testing.T) {
	ref, prod := setup(t)
	write(t, prod, "A=1\nA=2\n")
	_, errOut, err := run(t, "compare", ref, prod)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut, "A") || !strings.Contains(errOut, "duplicada") {
		t.Errorf("esperava aviso de chave duplicada no stderr:\n%s", errOut)
	}
}

func TestArquivoInexistente(t *testing.T) {
	ref, _ := setup(t)
	if _, _, err := run(t, "compare", ref, "nao-existe.env"); err == nil {
		t.Fatal("arquivo inexistente deveria falhar")
	}
}

func TestCheck(t *testing.T) {
	ref, prod := setup(t)
	out, _, err := run(t, "check", ref, prod)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "- B") {
		t.Errorf("check deveria apontar B ausente:\n%s", out)
	}
}

func TestCompareExigePeloMenosDoisArquivos(t *testing.T) {
	ref, _ := setup(t)
	if _, _, err := run(t, "compare", ref); err == nil {
		t.Fatal("compare com um só arquivo deveria falhar")
	}
}
