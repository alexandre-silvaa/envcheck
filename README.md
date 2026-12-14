# envcheck

Compara arquivos `.env` e aponta **chaves ausentes e extras** entre ambientes.
Feito para pegar, no CI, o clássico "esqueci de adicionar a variável em produção".

**Por padrão, nenhum valor aparece na saída.** O `envcheck` trabalha com chaves:
é seguro rodar em logs de CI. Comparar valores é opt-in (`--values`), e mostrá-los
é outro opt-in (`--reveal`).

## Instalação

```sh
go install github.com/alexandre-silvaa/envcheck/cmd/envcheck@latest
```

Ou baixe o binário da página de [releases](https://github.com/alexandre-silvaa/envcheck/releases).

### Docker (sem instalar Go)

```sh
docker build -t envcheck https://github.com/alexandre-silvaa/envcheck.git
docker run --rm -v "$PWD:/work" envcheck compare .env.example .env.prod
```

A imagem final tem cerca de 11 MB (só o binário estático). O diretório atual é
montado em `/work`, então os caminhos são relativos à pasta do projeto.
No Git Bash do Windows, prefixe o `docker run` com `MSYS_NO_PATHCONV=1`.

## Uso

```sh
# Um ou mais arquivos contra uma referência
envcheck compare .env.example .env.prod .env.staging

# Atalho: .env.example contra .env
envcheck check
```

Exemplo de saída:

```
Referência: .env.example

.env.prod
  ausentes (1):
    - DATABASE_URL
  extras (1):
    + LEGACY_FLAG
```

### Flags

| Flag | Efeito |
|---|---|
| `--ignore A,B` | ignora chaves na comparação |
| `--format table\|json` | formato de saída (padrão: `table`) |
| `--strict` | sai com código 1 se houver diferenças |
| `--values` | também compara valores (mascarados como `***`) |
| `--reveal` | mostra os valores na saída (exige `--values`) |

### Códigos de saída

| Código | Significado |
|---|---|
| 0 | sem diferenças, ou diferenças sem `--strict` |
| 1 | diferenças encontradas com `--strict` |
| 2 | erro de uso ou de leitura (arquivo inexistente, aspa não fechada...) |

Chaves duplicadas no mesmo arquivo geram um aviso no `stderr` (vale a última),
sem atrapalhar a saída em `stdout`.

## Uso no CI (GitHub Actions)

```yaml
- name: Verifica variáveis de ambiente
  run: |
    go install github.com/alexandre-silvaa/envcheck/cmd/envcheck@latest
    envcheck compare --strict .env.example .env.ci
```

Para consumir o resultado em scripts:

```sh
envcheck compare --format json .env.example .env.prod | jq '.files[].missing'
```

## Desenvolvimento

```
cmd/envcheck/        ponto de entrada
internal/envfile/    parser de .env (aspas, multilinha, export, duplicatas)
internal/diff/       comparação (lógica pura)
internal/report/     saída em tabela e JSON
internal/cli/        comandos (cobra)
```

```sh
go test ./... -race -cover
go vet ./...
golangci-lint run
```

### Decisões de projeto

- **Parser próprio** em vez de `godotenv`: a biblioteca devolve um mapa e perde
  as chaves duplicadas, que queremos avisar.
- **Segurança estrutural:** `diff.Result` só carrega valores quando
  `CompareValues` está ligado, e `report` os mascara a menos que `Reveal` esteja
  ligado. Testes com valores-sentinela garantem que nada vaza por padrão.

## Code signing policy

Free code signing provided by [SignPath.io](https://signpath.io), certificate by [SignPath Foundation](https://signpath.org).

> **Status:** an application to the SignPath Foundation is pending. Until it is
> approved, the Windows binaries in the releases are **not signed**. Verify them
> with the published `checksums.txt`.

- **Authors, reviewers and approvers:** [@alexandre-silvaa](https://github.com/alexandre-silvaa)
- Release binaries are built from source by GitHub Actions
  ([workflow](.github/workflows/release.yml)); once signing is enabled, every
  release will require manual approval before it is signed.

**Privacy policy:** This program will not transfer any information to other
networked systems unless specifically requested by the user or the person
installing or operating it.

## Licença

MIT
