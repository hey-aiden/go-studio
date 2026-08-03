package filehandle

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func FileHandle() {
	fmt.Println("文件操作")
	file, err := os.Create("test.txt") // os.Create 创建文件（已存在则清空）
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close() // defer 确保函数结束时关闭文件

	// 写入内容验证创建成功
	file.WriteString("文件创建成功\n")
	log.Println("文件创建成功")
}

// 文件读取
func ReadFile() {
	file, err := os.Open("test.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// 逐行扫描
	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text() // 取当前行内容
		fmt.Printf("第 %d 行: %s\n", lineNum, line)
	}

	// 检查扫描过程中是否出错
	if err := scanner.Err(); err != nil {

		log.Fatal("读取错误:", err)
	}

}
