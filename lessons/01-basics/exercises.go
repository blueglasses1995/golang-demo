package main

import (
	"fmt"
	"strings"
)

// 問題1: FizzBuzz
func fizzbuzz() {
	fmt.Println("=== FizzBuzz ===")
	for i := 1; i <= 100; i++ {
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
}

// 問題2: 平均値計算
func calculateAverage(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}

	sum := 0.0
	for _, num := range numbers {
		sum += num
	}
	return sum / float64(len(numbers))
}

// 問題3: 単語カウント
func wordCount(text string) map[string]int {
	words := strings.Fields(text) // 空白で分割
	counts := make(map[string]int)

	for _, word := range words {
		// 小文字に変換して正規化
		word = strings.ToLower(word)
		counts[word]++
	}

	return counts
}

// 問題4: 素数判定
func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n <= 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}

	// 6k ± 1 の最適化
	for i := 5; i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}

func main() {
	// 問題1: FizzBuzzの実行（最初の15行のみ表示）
	fmt.Println("=== 問題1: FizzBuzz（1-15）===")
	for i := 1; i <= 15; i++ {
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}

	// 問題2: 平均値計算
	fmt.Println("\n=== 問題2: 平均値計算 ===")
	numbers := []float64{10, 20, 30, 40, 50}
	average := calculateAverage(numbers)
	fmt.Printf("数値: %v\n", numbers)
	fmt.Printf("平均値: %.2f\n", average)

	// 問題3: 単語カウント
	fmt.Println("\n=== 問題3: 単語カウント ===")
	text := "Go is a great language Go is simple and Go is fast"
	counts := wordCount(text)
	fmt.Printf("テキスト: %s\n", text)
	fmt.Println("単語の出現回数:")
	for word, count := range counts {
		fmt.Printf("  %s: %d回\n", word, count)
	}

	// 問題4: 素数判定
	fmt.Println("\n=== 問題4: 素数判定 ===")
	testNumbers := []int{2, 3, 4, 17, 20, 29, 97, 100}
	for _, num := range testNumbers {
		if isPrime(num) {
			fmt.Printf("%d は素数です\n", num)
		} else {
			fmt.Printf("%d は素数ではありません\n", num)
		}
	}
}
