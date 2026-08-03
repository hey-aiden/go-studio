package dataType

import "fmt"

/*
接口类型: 用于定义行为的集合，它通过描述类型必须实现的方法，规定了类型的行为契约
把所有的具有共性的方法定义在一起，任何其他类型只要实现了这些方法就是实现了这个接口。

隐式实现：
· Go 中没有关键字显式声明某个类型实现了某个接口
· 只要某个类型实现了接口中的所有方法，那么这个类型就隐式地实现了这个接口

接口类型变量：
· 接口变量可以存储实现该接口的任意值
· 接口变量实际上包含了两个部分：动态类型(可以存储实现该接口的任意值) 和 动态值(存储具体的值)

零值接口：接口的零值是nil，一个未初始化的接口变量，其值为nil，且不包含任何动态类型或值；

空接口：定义为 interface{}，可以表示任何类型

接口的常见用法：
1. 多态：不同类型实现同一接口，实现多态行为；
2. 解耦：通过接口定义依赖关系，降低模块之间耦合；
3. 泛化：使用空接口 interface{} 表示任意类型。

// 定义接口
type interface_name interface {
	method_name1 [return_type]
	method_name2 [return_type]
	method_name3 [return_type]
	...
	method_namen [return_type]
 }

*/

// ==================== 示例1：基础接口实现 ====================

// Shape 接口定义了形状必须实现的方法
type Shape interface {
	Area() float64      // 计算面积
	Perimeter() float64 // 计算周长
}

// Rectangle 矩形结构体
type Rectangle struct {
	Width  float64
	Height float64
}

// Rectangle 实现了 Shape 接口的所有方法 - Area() 和 Perimeter()（隐式实现）
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Circle 圆形结构体
type Circle struct {
	Radius float64
}

// Circle 实现了 Shape 接口的所有方法 - Area() 和 Perimeter()（隐式实现）
func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * 3.14159 * c.Radius
}

// ==================== 示例2：多态 ====================

// PrintShapeInfo 接收任何实现了 Shape 接口的类型（多态）
func PrintShapeInfo(s Shape) {
	fmt.Printf("面积: %.2f\n", s.Area())
	fmt.Printf("周长: %.2f\n", s.Perimeter())
}

// ==================== 示例3：空接口 ====================

// PrintAny 接收任意类型的值
func PrintAny(v interface{}) {
	fmt.Printf("值: %v, 类型: %T\n", v, v)
}

// ==================== 示例4：类型断言 ====================

// GetCircleRadius 通过类型断言获取圆形半径
func GetShapeInfo(s Shape) string {
	// 类型断言：判断 s 是否为 Circle 类型
	if c, ok := s.(Circle); ok {
		return fmt.Sprintf("这是一个圆形，半径: %.2f", c.Radius)
	}
	// 类型断言：判断 s 是否为 Rectangle 类型
	if r, ok := s.(Rectangle); ok {
		return fmt.Sprintf("这是一个矩形，宽: %.2f, 高: %.2f", r.Width, r.Height)
	}
	return "未知形状"
}

// ==================== 示例5：类型开关（type switch） ====================

func DescribeShape(s Shape) string {
	switch v := s.(type) {
	case Circle:
		return fmt.Sprintf("圆形[半径=%.2f]", v.Radius)
	case Rectangle:
		return fmt.Sprintf("矩形[宽=%.2f, 高=%.2f]", v.Width, v.Height)
	default:
		return fmt.Sprintf("未知形状[类型=%T]", v)
	}
}

// ==================== 主函数 ====================

func UseInterface() {
	fmt.Println("========== Go 接口示例 ==========\n")

	// 1. 基础接口使用
	fmt.Println("--- 1. 基础接口使用 ---")
	rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 3}

	fmt.Printf("矩形面积: %.2f\n", rect.Area())
	fmt.Printf("圆形面积: %.2f\n", circle.Area())

	// 2. 多态：接口变量可以存储任何实现了接口的类型
	fmt.Println("\n--- 2. 多态 ---")
	var s Shape // 接口类型变量

	s = rect
	fmt.Printf("矩形周长: %.2f\n", s.Perimeter())

	s = circle
	fmt.Printf("圆形周长: %.2f\n", s.Perimeter())

	// 3. 多态函数
	fmt.Println("\n--- 3. 多态函数 ---")
	fmt.Println("矩形信息:")
	PrintShapeInfo(rect)
	fmt.Println("圆形信息:")
	PrintShapeInfo(circle)

	// 4. 空接口
	fmt.Println("\n--- 4. 空接口 ---")
	PrintAny(42)
	PrintAny("hello")
	PrintAny(3.14)
	PrintAny([]int{1, 2, 3})

	// 5. 类型断言
	fmt.Println("\n--- 5. 类型断言 ---")
	fmt.Println(GetShapeInfo(rect))
	fmt.Println(GetShapeInfo(circle))

	// 6. 类型开关
	fmt.Println("\n--- 6. 类型开关 ---")
	shapes := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 5},
	}
	for _, shape := range shapes {
		fmt.Println(DescribeShape(shape))
	}

	// 7. 接口零值
	fmt.Println("\n--- 7. 接口零值 ---")
	var nilShape Shape
	if nilShape == nil {
		fmt.Println("接口零值是 nil")
	}

	// 8. 空接口类型
	fmt.Println("\n--- 8. 空接口类型 ---")
	emptyInterface(42)
	emptyInterface("hello")
	emptyInterface(3.14)
	emptyInterface([]int{1, 2, 3})
}

// 空接口类型
func emptyInterface(v interface{}) {

	switch v := v.(type) {
	case int:
		fmt.Printf("int: %d\n", v)
	case string:
		fmt.Printf("string: %s\n", v)
	case bool:
		fmt.Printf("bool: %t\n", v)
	case float64:
		fmt.Printf("float64: %f\n", v)
	}
}
