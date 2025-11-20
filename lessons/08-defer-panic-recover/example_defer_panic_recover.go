package main

import (
	"fmt"
	"os"
)

// defer の基本
func deferBasic() {
	defer fmt.Println("defer 3")
	defer fmt.Println("defer 2")
	defer fmt.Println("defer 1")
	fmt.Println("normal execution")
}

// defer でリソース管理
func readFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close() // 確実にクローズ

	// ファイル操作
	fmt.Println("File opened successfully")
	return nil
}

// panic の例
func panicExample() {
	defer fmt.Println("defer in panicExample")
	panic("something went wrong")
	fmt.Println("this won't be executed")
}

// recover の例
func recoverExample() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	fmt.Println("About to panic")
	panic("intentional panic")
	fmt.Println("After panic")
}

// 安全な除算
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic occurred: %v", r)
		}
	}()

	result = a / b
	return result, nil
}

func main() {
	fmt.Println("=== defer の基本 ===")
	deferBasic()

	fmt.Println("\n=== defer でリソース管理 ===")
	if err := readFile("test.txt"); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n=== recover の例 ===")
	recoverExample()
	fmt.Println("Program continues after recovery")

	fmt.Println("\n=== 安全な除算 ===")
	result, err := safeDivide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	result, err = safeDivide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	// panic の例（コメントアウト）
	// fmt.Println("\n=== panic の例 ===")
	// panicExample()
	// fmt.Println("This won't be printed")
}
