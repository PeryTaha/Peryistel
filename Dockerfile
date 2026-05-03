# ── Build aşaması ──
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Bağımlılıkları kopyala ve indir
COPY go.mod go.sum ./
RUN go mod download

# Kaynak kodları kopyala
COPY *.go ./

# Binary derle
RUN CGO_ENABLED=0 GOOS=linux go build -o peryistel .

# ── Çalışma aşaması ──
FROM alpine:latest

WORKDIR /app

# SSL sertifikaları (MSSQL bağlantısı için)
RUN apk --no-cache add ca-certificates

# Binary ve statik dosyaları kopyala
COPY --from=builder /app/peryistel .
COPY static/ ./static/

# Port
EXPOSE 8080

# Çalıştır
CMD ["./peryistel"]
