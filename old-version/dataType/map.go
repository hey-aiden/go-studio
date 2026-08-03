package dataType

import "fmt"

/*
*
Map(集合)：Map 是一种无序的键值对的集合，Map 是引用类型，如果将一个 Map 传递给一个函数或赋值给另一个变量，它们都指向同一个底层数据结构

使用内建函数 make 或使用 map 关键字来定义 Map:
map_variable := make(map[KeyType]ValueType, initialCapacity)

delete()：用于删除集合的元素, 参数为 map 和其对应的 key
*/
func UseMap() {
	fmt.Println("go map 集合")

	// 创建一个初始容量为10的 Map
	mapStr := make(map[string]string, 10)
	fmt.Printf("mapStr: %x\n", mapStr)

	// 使用字面量创建 Map
	mapStrInit := map[string]string{
		"apple":  "1",
		"huawei": "1",
		"xiaomi": "1",
	}
	fmt.Printf("mapStrInit: %x\n", mapStrInit)

	// 删除键值对
	delete(mapStrInit, "xiaomi")

	for k, v := range mapStrInit {
		fmt.Printf("key = %s, value = %s\n", k, v)
	}
}
