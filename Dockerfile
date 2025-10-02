FROM golang:1.24-alpine

WORKDIR /app

# Устанавливаем git и ca-certificates
RUN apk add --no-cache git ca-certificates

# Копируем только манифесты
COPY go.mod go.sum ./

# Скачиваем зависимости
ENV GOPROXY=direct
RUN go mod download

# Копируем весь проект
COPY . .

# Сборка
RUN go build -o app ./cmd/server

EXPOSE 8080

CMD ["./app"]
