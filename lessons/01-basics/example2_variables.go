package main

import "fmt"

func main() {
	// 変数宣言の様々な方法
	var name string = "太郎" // 明示的型宣言
	var age = 25              // 型推論
	height := 175.5           // 短縮宣言（最も一般的）

	// 複数変数の同時宣言
	var x, y int = 1, 2
	a, b, c := 10, 20, 30

	// 定数
	const pi = 3.14159
	const (
		StatusOK       = 200
		StatusNotFound = 404
	)

	// 基本データ型
	var (
		isActive bool    = true
		count    int     = 42
		price    float64 = 99.99
		message  string  = "Hello"
		data     byte    = 255
		unicode  rune    = '日'
	)

	fmt.Printf("名前: %s, 年齢: %d, 身長: %.1fcm\n", name, age, height)
	fmt.Printf("座標: (%d, %d), 値: %d, %d, %d\n", x, y, a, b, c)
	fmt.Printf("アクティブ: %t, カウント: %d, 価格: %.2f円\n",
		isActive, count, price)
	fmt.Printf("メッセージ: %s, バイト: %d, 文字: %c\n",
		message, data, unicode)
	fmt.Printf("円周率: %f, ステータス: %d, %d\n", pi, StatusOK, StatusNotFound)
}
