FROM golang:1.22 AS builder

WORKDIR /app

COPY main.go .

RUN go mod init loadtester && \
    go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o load-tester main.go

FROM scratch

COPY --from=builder /app/load-tester /load-tester

ENTRYPOINT ["/load-tester"]