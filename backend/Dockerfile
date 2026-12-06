FROM golang:1.27.4-alpine AS builder
WORKDIR /app

# install go dependencies
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# compile main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/server ./cmd/api

FROM scratch
COPY --from=builder /app/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]