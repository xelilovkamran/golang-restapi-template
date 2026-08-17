FROM golang:1.25-alpine AS builder
LABEL authors="Khalilov Kamran"

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /app/bin/server ./server
COPY --from=builder /app/configs ./configs

ENV GO_ENV=production
ENV GIN_MODE=release

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["./server"]
