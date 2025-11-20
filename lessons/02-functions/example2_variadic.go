package main

import "fmt"

// 可変長引数
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 通常の引数と可変長引数の組み合わせ
func printWithPrefix(prefix string, values ...interface{}) {
	fmt.Print(prefix)
	for _, value := range values {
		fmt.Print(" ", value)
	}
	fmt.Println()
}

func main() {
	// 可変長引数の呼び出し
	fmt.Println("合計:", sum(1, 2, 3, 4, 5))
	fmt.Println("合計:", sum(10, 20))
	fmt.Println("合計:", sum())

	// スライスを展開して渡す
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println("合計:", sum(numbers...))

	// 異なる型の値を渡す
	printWithPrefix("データ:", 1, "hello", 3.14, true)
	printWithPrefix("結果:")
}
