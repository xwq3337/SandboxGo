# 使用官方Go镜像作为基础
FROM golang:1.24-alpine

# 设置环境变量
ENV GO111MODULE=on \
    GOPROXY=https://goproxy.cn,direct \
    CGO_ENABLED=0 \
    GOOS=linux

# 设置工作目录
WORKDIR /app

# 仅复制依赖文件
COPY go.mod go.sum ./

# 下载依赖（但不构建应用）
RUN go mod download

# 设置默认命令（可被运行时覆盖）
CMD ["go", "run", "main.go"]