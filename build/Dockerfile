FROM golang:1.27-alpine AS builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ ./internal/
RUN go build -o /bin/build .

FROM alpine:3.23
COPY --from=builder /bin/build /usr/local/bin/build
WORKDIR /data
EXPOSE 8082
CMD ["/usr/local/bin/build"]
