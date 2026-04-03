FROM golang:1.19-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /service ./main.go

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /

COPY --from=builder /service /service

EXPOSE 8000
USER nonroot:nonroot
ENTRYPOINT ["/service"]