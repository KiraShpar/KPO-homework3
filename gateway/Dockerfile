FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY api/ ./api/
COPY main.go ./
COPY internal/ ./internal/
RUN go build -o /bin/gateway .

FROM alpine:3.23
COPY --from=builder /bin/gateway /usr/local/bin/gateway
WORKDIR /data
EXPOSE 8080
CMD ["/usr/local/bin/gateway"]
