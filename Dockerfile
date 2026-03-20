# 构建阶段
FROM golang:1.24-alpine AS builder

WORKDIR /app

# 安装必要的包
RUN apk add --no-cache gcc musl-dev

# 复制所有源代码
COPY . .

# 在容器内生成go.sum并下载依赖（确保使用本地没有go.sum）
RUN go mod tidy

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server

# 运行阶段
FROM alpine:latest

WORKDIR /app

# 安装必要的包
RUN apk --no-cache add ca-certificates tzdata

# 设置时区
ENV TZ=Asia/Shanghai
RUN ln -snf /usr/share/zoneinfo/$TZ /etc/localtime && echo $TZ > /etc/timezone

# 从构建阶段复制二进制文件
COPY --from=builder /app/server .
COPY --from=builder /app/config/config.yaml ./config/

# 创建日志目录
RUN mkdir -p logs

# 暴露端口
EXPOSE 8080

# 启动应用
CMD ["./server", "-config", "config/config.yaml"]