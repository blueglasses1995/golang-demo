package main

import "fmt"

// deferの基本
func deferExample() {
	defer fmt.Println("3: 最後に実行")
	defer fmt.Println("2: 2番目に実行")
	fmt.Println("1: 最初に実行")
}

// deferの実用例 - リソース管理
func processFile() error {
	fmt.Println("ファイルを開く")
	// file, err := os.Open("data.txt")
	// if err != nil {
	//     return err
	// }
	// defer file.Close()  // 確実にクローズ

	fmt.Println("ファイルを処理")
	return nil
}

// deferとループ
func deferInLoop() {
	for i := 0; i < 3; i++ {
		defer fmt.Printf("defer %d\n", i)
	}
	fmt.Println("ループ終了")
}

// panic と recover
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("パニックが発生: %v", r)
		}
	}()

	if b == 0 {
		panic("ゼロ除算")
	}
	result = a / b
	return result, nil
}

func main() {
	fmt.Println("=== deferの基本 ===")
	deferExample()

	fmt.Println("\n=== ファイル処理 ===")
	if err := processFile(); err != nil {
		fmt.Println("エラー:", err)
	}

	fmt.Println("\n=== deferとループ ===")
	deferInLoop()

	fmt.Println("\n=== panic と recover ===")
	result, err := safeDivide(10, 2)
	if err != nil {
		fmt.Println("エラー:", err)
	} else {
		fmt.Printf("結果: %d\n", result)
	}

	result, err = safeDivide(10, 0)
	if err != nil {
		fmt.Println("エラー:", err)
	} else {
		fmt.Printf("結果: %d\n", result)
	}
}
