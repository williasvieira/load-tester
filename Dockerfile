# ---- Build ----
FROM golang:1.22-alpine AS builder
WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/loadtester .

# ---- Runtime ----
FROM alpine:3.20
# Certificados CA para permitir testes em URLs https.
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/loadtester /usr/local/bin/loadtester

ENTRYPOINT ["loadtester"]
