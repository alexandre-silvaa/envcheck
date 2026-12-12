// Package envfile lê arquivos .env.
//
// O parser guarda os valores em memória (necessário para parsear aspas e
// multilinha e para a comparação opcional de valores), mas nenhuma função
// deste pacote os imprime ou registra em log.
package envfile

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// File é o resultado da leitura de um arquivo .env.
type File struct {
	// Values mapeia chave -> valor. Em chaves duplicadas vale a última.
	Values map[string]string
	// Duplicates lista, em ordem de aparição, as chaves definidas mais de uma vez.
	Duplicates []string
}

// Keys devolve as chaves do arquivo em ordem alfabética.
func (f File) Keys() []string {
	keys := make([]string, 0, len(f.Values))
	for k := range f.Values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ParseFile lê e parseia o arquivo em path.
func ParseFile(path string) (File, error) {
	f, err := os.Open(path)
	if err != nil {
		return File{}, err
	}
	defer func() { _ = f.Close() }() // arquivo só de leitura: o erro de Close não importa

	file, err := Parse(f)
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}
	return file, nil
}

// Parse lê um .env de r. Linhas sem "=" são ignoradas; uma aspa que não fecha
// é erro.
func Parse(r io.Reader) (File, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return File{}, err
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	file := File{Values: map[string]string{}}
	reportedDup := map[string]bool{}

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))

		key, rest, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			continue
		}

		startLine := i + 1
		value, consumed, err := parseValue(strings.TrimSpace(rest), lines[i+1:])
		if err != nil {
			return File{}, fmt.Errorf("linha %d: %w", startLine, err)
		}
		i += consumed

		if _, exists := file.Values[key]; exists && !reportedDup[key] {
			file.Duplicates = append(file.Duplicates, key)
			reportedDup[key] = true
		}
		file.Values[key] = value
	}

	return file, nil
}

// parseValue interpreta o texto após o "=". Para valores entre aspas que se
// estendem por várias linhas, consome linhas de following e devolve quantas
// usou.
func parseValue(rest string, following []string) (value string, consumed int, err error) {
	if rest == "" {
		return "", 0, nil
	}

	quote := rest[0]
	if quote != '"' && quote != '\'' {
		// Sem aspas: o comentário inline começa em " #".
		if idx := strings.Index(rest, " #"); idx >= 0 {
			rest = rest[:idx]
		}
		return strings.TrimSpace(rest), 0, nil
	}

	var sb strings.Builder
	current := rest[1:]
	for {
		end := closingQuote(current, quote)
		if end >= 0 {
			sb.WriteString(current[:end])
			break
		}
		if consumed >= len(following) {
			return "", 0, fmt.Errorf("aspa %c não fechada", quote)
		}
		sb.WriteString(current)
		sb.WriteByte('\n')
		current = following[consumed]
		consumed++
	}

	out := sb.String()
	if quote == '"' {
		out = unescape(out)
	}
	return out, consumed, nil
}

// closingQuote devolve o índice da aspa de fechamento em s, ou -1. Em aspas
// duplas, "\" escapa o caractere seguinte.
func closingQuote(s string, quote byte) int {
	for i := 0; i < len(s); i++ {
		if quote == '"' && s[i] == '\\' {
			i++
			continue
		}
		if s[i] == quote {
			return i
		}
	}
	return -1
}

var unescaper = strings.NewReplacer(`\n`, "\n", `\r`, "\r", `\t`, "\t", `\"`, `"`, `\\`, `\`)

func unescape(s string) string {
	return unescaper.Replace(s)
}
