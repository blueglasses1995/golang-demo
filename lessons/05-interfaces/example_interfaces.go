package main

import (
	"fmt"
	"math"
)

// Shapeインターフェース
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Stringerインターフェース（標準ライブラリ）
type Stringer interface {
	String() string
}

// Circle型
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c Circle) String() string {
	return fmt.Sprintf("Circle(radius=%.2f)", c.Radius)
}

// Rectangle型
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) String() string {
	return fmt.Sprintf("Rectangle(%.2f×%.2f)", r.Width, r.Height)
}

// 汎用関数
func PrintShapeInfo(s Shape) {
	fmt.Printf("図形: %v\n", s)
	fmt.Printf("面積: %.2f\n", s.Area())
	fmt.Printf("周囲: %.2f\n", s.Perimeter())
}

// 空インターフェース
func PrintAnything(v interface{}) {
	fmt.Printf("値: %v, 型: %T\n", v, v)
}

// 型アサーション
func DescribeValue(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Printf("整数: %d\n", v)
	case string:
		fmt.Printf("文字列: %s\n", v)
	case Circle:
		fmt.Printf("円: 半径=%.2f\n", v.Radius)
	case Rectangle:
		fmt.Printf("長方形: %.2f×%.2f\n", v.Width, v.Height)
	default:
		fmt.Printf("未知の型: %T\n", v)
	}
}

func main() {
	// インターフェースの使用
	circle := Circle{Radius: 5}
	rectangle := Rectangle{Width: 10, Height: 5}

	fmt.Println("=== Shape Interface ===")
	PrintShapeInfo(circle)
	fmt.Println()
	PrintShapeInfo(rectangle)

	// 空インターフェース
	fmt.Println("\n=== Empty Interface ===")
	PrintAnything(42)
	PrintAnything("Hello")
	PrintAnything(circle)
	PrintAnything(true)

	// 型スイッチ
	fmt.Println("\n=== Type Switch ===")
	DescribeValue(100)
	DescribeValue("Golang")
	DescribeValue(circle)
	DescribeValue(rectangle)
	DescribeValue(3.14)

	// 型アサーション
	fmt.Println("\n=== Type Assertion ===")
	var s Shape = circle
	if c, ok := s.(Circle); ok {
		fmt.Printf("これは円です: 半径=%.2f\n", c.Radius)
	}
}
