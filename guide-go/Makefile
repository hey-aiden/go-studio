.PHONY: build run test clean

APP_NAME = guide-go
BUILD_DIR = build

build:
    # 静态编译 
    # -s 去除CGO依赖，减少依赖包大小
    # -w 去除调试信息
    # -trimpath 去除路径中的临时目录
    # -o 输出文件名
    # . 当前目录
	CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o $(BUILD_DIR)/$(APP_NAME) .

run:
	go run .

test:
	go test ./...

clean:
	rm -rf $(BUILD_DIR)