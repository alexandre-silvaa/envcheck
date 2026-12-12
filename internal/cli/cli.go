// Package cli define os comandos do envcheck.
package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/alexandre-silvaa/envcheck/internal/diff"
	"github.com/alexandre-silvaa/envcheck/internal/envfile"
	"github.com/alexandre-silvaa/envcheck/internal/report"
)

// Version é preenchida no build (-ldflags "-X .../internal/cli.Version=v0.1.0").
var Version = "dev"

// ExitError pede que o programa termine com um código específico, sem
// mensagem adicional (o relatório já foi impresso).
type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("encerrado com código %d", e.Code)
}

type options struct {
	ignore []string
	format string
	strict bool
	values bool
	reveal bool
}

func (o options) validate() error {
	switch report.Format(o.format) {
	case report.FormatTable, report.FormatJSON:
	default:
		return fmt.Errorf("formato inválido %q (use table ou json)", o.format)
	}
	if o.reveal && !o.values {
		return errors.New("--reveal exige --values")
	}
	return nil
}

func addFlags(cmd *cobra.Command, o *options) {
	f := cmd.Flags()
	f.StringSliceVar(&o.ignore, "ignore", nil, "chaves a ignorar (separadas por vírgula)")
	f.StringVar(&o.format, "format", string(report.FormatTable), "formato de saída: table ou json")
	f.BoolVar(&o.strict, "strict", false, "sai com código 1 se houver diferenças (para CI)")
	f.BoolVar(&o.values, "values", false, "também compara os valores (mascarados na saída)")
	f.BoolVar(&o.reveal, "reveal", false, "mostra os valores na saída (exige --values)")
}

// New cria o comando raiz. stdout recebe o relatório; stderr, os avisos.
func New(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "envcheck",
		Short:         "Compara chaves entre arquivos .env",
		Long:          "Compara arquivos .env e aponta chaves ausentes e extras.\nPor padrão nenhum valor é lido para a saída: só as chaves aparecem.",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(stdout)
	root.SetErr(stderr)

	var cmpOpts options
	compare := &cobra.Command{
		Use:   "compare <referência> <arquivo>...",
		Short: "Compara um ou mais arquivos com uma referência",
		Example: "  envcheck compare .env.example .env.prod .env.staging\n" +
			"  envcheck compare --strict --ignore DEBUG .env.example .env.prod",
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execute(stdout, stderr, args[0], args[1:], cmpOpts)
		},
	}
	addFlags(compare, &cmpOpts)

	var chkOpts options
	check := &cobra.Command{
		Use:   "check [exemplo] [env]",
		Short: "Compara .env.example com .env (ou os arquivos informados)",
		Args:  cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			example, env := ".env.example", ".env"
			if len(args) > 0 {
				example = args[0]
			}
			if len(args) > 1 {
				env = args[1]
			}
			return execute(stdout, stderr, example, []string{env}, chkOpts)
		},
	}
	addFlags(check, &chkOpts)

	root.AddCommand(compare, check)
	return root
}

func execute(stdout, stderr io.Writer, refPath string, paths []string, o options) error {
	if err := o.validate(); err != nil {
		return err
	}

	ref, err := envfile.ParseFile(refPath)
	if err != nil {
		return err
	}
	warnDuplicates(stderr, refPath, ref.Duplicates)

	var reports []report.FileReport
	hasDiff := false
	for _, p := range paths {
		file, err := envfile.ParseFile(p)
		if err != nil {
			return err
		}
		warnDuplicates(stderr, p, file.Duplicates)

		res := diff.Compare(ref, file, diff.Options{Ignore: o.ignore, CompareValues: o.values})
		hasDiff = hasDiff || res.HasDifferences()
		reports = append(reports, report.FileReport{Name: p, Result: res})
	}

	err = report.Write(stdout, refPath, reports, report.Options{
		Format: report.Format(o.format),
		Reveal: o.reveal,
	})
	if err != nil {
		return err
	}

	if hasDiff && o.strict {
		return &ExitError{Code: 1}
	}
	return nil
}

func warnDuplicates(w io.Writer, path string, keys []string) {
	for _, k := range keys {
		// Aviso em stderr é best-effort: falhar ao escrevê-lo não deve abortar a comparação.
		_, _ = fmt.Fprintf(w, "aviso: %s: chave duplicada %s (vale a última)\n", path, k)
	}
}
