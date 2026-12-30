# ---------- Etapa 1: compilar ----------
FROM golang:1.27.1 AS builder
WORKDIR /src

# Primero solo los archivos de dependencias (por el caché, ver abajo)
COPY go.mod go.sum ./
RUN go mod download

# Luego el resto del código
COPY . .
RUN CGO_ENABLED=0 go build -o /app .

# ---------- Etapa 2: ejecutar ----------
FROM alpine:3
COPY --from=builder /app /app
EXPOSE 8181
ENTRYPOINT ["/app"]
