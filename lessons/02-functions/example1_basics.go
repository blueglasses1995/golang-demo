package main

import "fmt"

// 引数なし、戻り値なし
func sayHello() {
	fmt.Println("Hello!")
}

// 引数あり、戻り値あり
func add(a int, b int) int {
	return a + b
}

// 同じ型の引数を短縮表記
func multiply(a, b, c int) int {
	return a * b * c
}

// 複数の戻り値
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("ゼロ除算エラー")
	}
	return a / b, nil
}

// 名前付き戻り値
func calculate(a, b int) (sum int, product int) {
	sum = a + b
	product = a * b
	return // 空のreturnで名前付き変数を返す
}

func main() {
	sayHello()

	result := add(10, 20)
	fmt.Printf("10 + 20 = %d\n", result)

	product := multiply(2, 3, 4)
	fmt.Printf("2 * 3 * 4 = %d\n", product)

	quotient, err := divide(10, 2)
	if err != nil {
		fmt.Println("エラー:", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", quotient)
	}

	sum, prod := calculate(5, 3)
	fmt.Printf("5 + 3 = %d, 5 * 3 = %d\n", sum, prod)
}
