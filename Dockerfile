# 使用Go构建镜像
FROM golang:1.21 as builder

WORKDIR /app

# 安装依赖
RUN go mod init dingding_notifier
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /dingding_notifier .

# 最终镜像
FROM alpine:3.18

# 安装OpenSSL（用于签名）
RUN apk add --no-cache openssl

# 复制可执行文件
COPY --from=builder /dingding_notifier /dingding_notifier

# 设置入口点
ENTRYPOINT ["/dingding_notifier"]