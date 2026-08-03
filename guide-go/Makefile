.PHONY: build run test clean fix

APP_NAME = guide-go
BUILD_DIR = build

# 静态编译参数说明：
#   -s        去除符号表，减小体积
#   -w        去除 DWARF 调试信息
#   -trimpath 去掉编译时的本地文件路径，保持构建可复现
#   -o        指定输出文件名
build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o $(BUILD_DIR)/$(APP_NAME) .

run:
	go run .

test:
	go test ./...

clean:
	rm -rf $(BUILD_DIR)

# 代码格式化 + import 整理
fix:
	goimports -w .
	gofmt -w .
	go mod tidy