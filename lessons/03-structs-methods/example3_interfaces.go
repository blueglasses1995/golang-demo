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

// Circle構造体
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Rectangle構造体
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Triangle構造体
type Triangle struct {
	Base   float64
	Height float64
	Side1  float64
	Side2  float64
}

func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

func (t Triangle) Perimeter() float64 {
	return t.Base + t.Side1 + t.Side2
}

// Shapeインターフェースを使った汎用関数
func PrintShapeInfo(s Shape) {
	fmt.Printf("面積: %.2f\n", s.Area())
	fmt.Printf("周囲: %.2f\n", s.Perimeter())
}

func main() {
	circle := Circle{Radius: 5}
	rectangle := Rectangle{Width: 10, Height: 5}
	triangle := Triangle{Base: 6, Height: 4, Side1: 5, Side2: 5}

	fmt.Println("=== Circle ===")
	PrintShapeInfo(circle)

	fmt.Println("\n=== Rectangle ===")
	PrintShapeInfo(rectangle)

	fmt.Println("\n=== Triangle ===")
	PrintShapeInfo(triangle)

	// スライスにまとめて処理
	shapes := []Shape{circle, rectangle, triangle}
	totalArea := 0.0

	for _, shape := range shapes {
		totalArea += shape.Area()
	}
	fmt.Printf("\n全ての図形の合計面積: %.2f\n", totalArea)
}
