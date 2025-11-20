package main

import "fmt"

// クロージャ - カウンター
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// 高階関数 - 関数を引数として受け取る
func applyOperation(a, b int, operation func(int, int) int) int {
	return operation(a, b)
}

// 高階関数 - 関数を返す
func makeMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

// フィルター関数
func filter(numbers []int, predicate func(int) bool) []int {
	result := []int{}
	for _, num := range numbers {
		if predicate(num) {
			result = append(result, num)
		}
	}
	return result
}

func main() {
	// クロージャの使用
	c1 := counter()
	fmt.Println("カウント:", c1()) // 1
	fmt.Println("カウント:", c1()) // 2
	fmt.Println("カウント:", c1()) // 3

	c2 := counter() // 新しいカウンター
	fmt.Println("新カウント:", c2()) // 1

	// 高階関数の使用
	add := func(a, b int) int { return a + b }
	multiply := func(a, b int) int { return a * b }

	fmt.Println("加算:", applyOperation(10, 5, add))
	fmt.Println("乗算:", applyOperation(10, 5, multiply))

	// 関数を返す
	double := makeMultiplier(2)
	triple := makeMultiplier(3)

	fmt.Println("2倍:", double(10)) // 20
	fmt.Println("3倍:", triple(10)) // 30

	// フィルター
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	evens := filter(numbers, func(n int) bool {
		return n%2 == 0
	})
	fmt.Println("偶数:", evens)

	greaterThanFive := filter(numbers, func(n int) bool {
		return n > 5
	})
	fmt.Println("5より大:", greaterThanFive)
}
