FROM golang:1.26-alpine AS builder
ENV GOPROXY=https://goproxy.cn,direct
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY main.go .
RUN GOOS=linux GOARCH=amd64 go build -o my-demo main.go

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/my-demo .
EXPOSE 8080
CMD ["./my-demo"]
