FROM golang:1.27 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/alexandre-silvaa/envcheck/internal/cli.Version=${VERSION}" \
    -o /out/envcheck ./cmd/envcheck

# Imagem final mínima: só o binário estático.
# Roda como root de propósito: precisa ler arquivos montados de qualquer dono
# (ex.: o usuário do runner do CI). A ferramenta só lê, nunca escreve.
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/envcheck /usr/local/bin/envcheck
WORKDIR /work
ENTRYPOINT ["envcheck"]
