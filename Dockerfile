# 使用Go构建镜像
FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/golang:1.21-alpine as builder

WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建可执行文件
RUN CGO_ENABLED=0 GOOS=linux go build -o /dingding_notifier .

# 最终镜像
FROM swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/library/alpine:3.18

# 安装curl和openssl（用于签名和发送请求）
RUN apk add --no-cache curl openssl

# 复制可执行文件
COPY --from=builder /dingding_notifier /dingding_notifier

# 确保可执行文件有执行权限
RUN chmod +x /dingding_notifier

# 设置入口点
ENTRYPOINT ["/dingding_notifier"]