# 构建开发环境镜像
build-dev:
	@docker build -t sandbox-dev .

# 运行开发环境（自动编译并运行）
run:
	@docker run -it --rm \
		-v $(PWD):/app \
		-w /app \
		sandbox-dev

# 仅编译不运行
build:
	@docker run -it --rm \
		-v $(PWD):/app \
		-w /app \
		sandbox-dev \
		go build -o sandbox-bin

# 清理编译结果
clean:
	rm -f sandbox-bin