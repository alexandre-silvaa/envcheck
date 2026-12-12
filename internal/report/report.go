// Package report formata o resultado da comparação.
//
// Valores só aparecem na saída com Options.Reveal; caso contrário são
// mascarados (tabela) ou omitidos (JSON).
package report

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/alexandre-silvaa/envcheck/internal/diff"
)

// Format é o formato de saída.
type Format string

const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
)

const mask = "***"

// FileReport é o resultado da comparação de um arquivo com a referência.
type FileReport struct {
	Name   string
	Result diff.Result
}

// Options controla a saída.
type Options struct {
	Format Format
	// Reveal mostra os valores em Changed. Sem ele, ficam mascarados.
	Reveal bool
}

// Write escreve os relatórios em w.
func Write(w io.Writer, reference string, reports []FileReport, opts Options) error {
	switch opts.Format {
	case FormatTable:
		return writeTable(w, reference, reports, opts)
	case FormatJSON:
		return writeJSON(w, reference, reports, opts)
	default:
		return fmt.Errorf("formato desconhecido %q", opts.Format)
	}
}

// errWriter guarda o primeiro erro de escrita e ignora as escritas seguintes,
// para o chamador checar o erro uma única vez no final.
type errWriter struct {
	w   io.Writer
	err error
}

func (e *errWriter) printf(format string, args ...any) {
	if e.err != nil {
		return
	}
	_, e.err = fmt.Fprintf(e.w, format, args...)
}

func writeTable(w io.Writer, reference string, reports []FileReport, opts Options) error {
	out := &errWriter{w: w}
	out.printf("Referência: %s\n", reference)

	for _, r := range reports {
		out.printf("\n%s\n", r.Name)
		res := r.Result
		if !res.HasDifferences() {
			out.printf("  sem diferenças\n")
			continue
		}
		if len(res.Missing) > 0 {
			out.printf("  ausentes (%d):\n", len(res.Missing))
			for _, k := range res.Missing {
				out.printf("    - %s\n", k)
			}
		}
		if len(res.Extra) > 0 {
			out.printf("  extras (%d):\n", len(res.Extra))
			for _, k := range res.Extra {
				out.printf("    + %s\n", k)
			}
		}
		if len(res.Changed) > 0 {
			out.printf("  valores diferentes (%d):\n", len(res.Changed))
			for _, c := range res.Changed {
				ref, other := mask, mask
				if opts.Reveal {
					ref, other = c.Ref, c.Other
				}
				out.printf("    ~ %s: %s -> %s\n", c.Key, ref, other)
			}
		}
	}
	return out.err
}

type jsonOutput struct {
	Reference string     `json:"reference"`
	Files     []jsonFile `json:"files"`
}

type jsonFile struct {
	File    string       `json:"file"`
	Missing []string     `json:"missing"`
	Extra   []string     `json:"extra"`
	Changed []jsonChange `json:"changed"`
}

type jsonChange struct {
	Key   string  `json:"key"`
	Ref   *string `json:"ref,omitempty"`
	Other *string `json:"other,omitempty"`
}

func writeJSON(w io.Writer, reference string, reports []FileReport, opts Options) error {
	out := jsonOutput{Reference: reference, Files: make([]jsonFile, 0, len(reports))}
	for _, r := range reports {
		f := jsonFile{
			File:    r.Name,
			Missing: nonNil(r.Result.Missing),
			Extra:   nonNil(r.Result.Extra),
			Changed: make([]jsonChange, 0, len(r.Result.Changed)),
		}
		for _, c := range r.Result.Changed {
			jc := jsonChange{Key: c.Key}
			if opts.Reveal {
				ref, other := c.Ref, c.Other
				jc.Ref, jc.Other = &ref, &other
			}
			f.Changed = append(f.Changed, jc)
		}
		out.Files = append(out.Files, f)
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
