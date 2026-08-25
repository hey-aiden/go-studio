.PHONY: run build fmt tidy

# 启动开发服务器（默认监听 :8080）
run:
	go run .

# 编译二进制文件
build:
	go build -o bin/go-gin .

# 格式化代码
fmt:
	go fmt ./...

# 整理依赖
tidy:
	go mod tidy
