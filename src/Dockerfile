# syntax=docker/dockerfile:1

# ---------- Stage 1: build ----------
# Compila o binário Go num ambiente com o toolchain completo (D-009).
FROM golang:1.26.5-alpine AS build

WORKDIR /src

# Baixa as dependências primeiro para aproveitar o cache de camadas do Docker:
# só reexecuta quando go.mod/go.sum mudam.
COPY go.mod go.sum ./
RUN go mod download

# Copia o restante do código e compila.
COPY . .

# CGO desabilitado: binário estático, portável para a imagem final enxuta.
# -ldflags "-s -w" remove tabelas de símbolos/debug, reduzindo o tamanho.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" \
    -o /out/server ./cmd/server

# ---------- Stage 2: runtime ----------
# Imagem final mínima baseada em Alpine, contendo apenas o binário (D-009).
FROM alpine:3.20 AS runtime

# Certificados de CA (boa prática caso o serviço passe a fazer chamadas TLS).
RUN apk add --no-cache ca-certificates

# Executa como usuário não-root por segurança.
RUN adduser -D -u 10001 appuser
USER appuser

WORKDIR /app
COPY --from=build /out/server /app/server

# Porta padrão do serviço (D-015); configurável em runtime via env PORT.
ENV PORT=8080
EXPOSE 8080

ENTRYPOINT ["/app/server"]
