# Etapa 1: builder — compila el binario
FROM golang:1.23-alpine AS builder

RUN apk --no-cache add ca-certificates git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0: binario estático, sin dependencias del sistema
# -ldflags "-s -w": elimina símbolos de debug → imagen más pequeña
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server

# Etapa 2: runtime — imagen mínima sin toolchain de Go (~15MB)
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

# Usuario sin privilegios — nunca correr como root en producción
RUN adduser -D -s /bin/sh appuser
USER appuser

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
