FROM golang:1.27-alpine AS builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ ./internal/
RUN go build -o /bin/store .

FROM alpine:3.23
COPY --from=builder /bin/store /usr/local/bin/store
WORKDIR /data
EXPOSE 8081
CMD ["/usr/local/bin/store"]
