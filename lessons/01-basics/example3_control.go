package main

import "fmt"

func main() {
	// if文
	age := 20
	if age >= 20 {
		fmt.Println("成人です")
	} else if age >= 13 {
		fmt.Println("未成年です")
	} else {
		fmt.Println("子供です")
	}

	// if文での短い文（ステートメント）
	if num := 10; num%2 == 0 {
		fmt.Printf("%dは偶数です\n", num)
	}

	// forループ - 伝統的形式
	fmt.Println("1から5までカウント:")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// forループ - while風
	count := 0
	for count < 3 {
		fmt.Printf("カウント: %d\n", count)
		count++
	}

	// forループ - 無限ループwith break
	sum := 0
	for {
		sum++
		if sum > 5 {
			break
		}
	}
	fmt.Printf("合計: %d\n", sum)

	// range（配列やスライス）
	numbers := []int{10, 20, 30, 40, 50}
	for index, value := range numbers {
		fmt.Printf("インデックス: %d, 値: %d\n", index, value)
	}

	// インデックス不要の場合
	fmt.Println("値のみ:")
	for _, value := range numbers {
		fmt.Printf("値: %d\n", value)
	}

	// switch文
	day := 3
	switch day {
	case 1:
		fmt.Println("月曜日")
	case 2:
		fmt.Println("火曜日")
	case 3:
		fmt.Println("水曜日")
	case 4, 5: // 複数の条件
		fmt.Println("木曜日または金曜日")
	default:
		fmt.Println("週末")
	}

	// 式なしswitch
	score := 85
	switch {
	case score >= 90:
		fmt.Println("優秀")
	case score >= 70:
		fmt.Println("良好")
	case score >= 60:
		fmt.Println("合格")
	default:
		fmt.Println("不合格")
	}
}
