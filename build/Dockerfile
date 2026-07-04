# Stage 1: Build binary
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install certificates and build dependencies
RUN apk add --no-cache ca-certificates git

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/server ./cmd/server

# Stage 2: Distroless production container
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/server /server
COPY --from=builder /app/frontend /frontend

USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/server"]
