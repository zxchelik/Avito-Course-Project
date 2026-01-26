FROM golang:1.24 as builder

WORKDIR /app
COPY . .
RUN go mod init myapp && go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/myapp .
CMD ["./myapp"]
