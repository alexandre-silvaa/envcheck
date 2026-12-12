// Package diff compara dois arquivos .env.
package diff

import (
	"sort"

	"github.com/alexandre-silvaa/envcheck/internal/envfile"
)

// Options controla a comparação.
type Options struct {
	// Ignore lista chaves que não entram na comparação.
	Ignore []string
	// CompareValues liga a comparação de valores. Desligado por padrão: assim
	// nenhum valor entra no Result e não há como vazá-los na saída.
	CompareValues bool
}

// Change descreve uma chave presente nos dois arquivos com valores diferentes.
type Change struct {
	Key   string
	Ref   string
	Other string
}

// Result é o resultado da comparação. Todas as listas vêm ordenadas por chave.
type Result struct {
	// Missing: chaves da referência que faltam no outro arquivo.
	Missing []string
	// Extra: chaves do outro arquivo que não existem na referência.
	Extra []string
	// Changed: só é preenchido com Options.CompareValues.
	Changed []Change
}

// HasDifferences informa se há qualquer diferença.
func (r Result) HasDifferences() bool {
	return len(r.Missing) > 0 || len(r.Extra) > 0 || len(r.Changed) > 0
}

// Compare compara other em relação à referência ref.
func Compare(ref, other envfile.File, opts Options) Result {
	ignored := make(map[string]bool, len(opts.Ignore))
	for _, k := range opts.Ignore {
		ignored[k] = true
	}

	var res Result

	for _, k := range ref.Keys() {
		if ignored[k] {
			continue
		}
		otherValue, ok := other.Values[k]
		if !ok {
			res.Missing = append(res.Missing, k)
			continue
		}
		if opts.CompareValues && ref.Values[k] != otherValue {
			res.Changed = append(res.Changed, Change{Key: k, Ref: ref.Values[k], Other: otherValue})
		}
	}

	for _, k := range other.Keys() {
		if ignored[k] {
			continue
		}
		if _, ok := ref.Values[k]; !ok {
			res.Extra = append(res.Extra, k)
		}
	}

	sort.Strings(res.Missing)
	sort.Strings(res.Extra)
	sort.Slice(res.Changed, func(i, j int) bool { return res.Changed[i].Key < res.Changed[j].Key })

	return res
}
