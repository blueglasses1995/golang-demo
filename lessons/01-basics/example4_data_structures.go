package main

import "fmt"

func main() {
	// 配列（固定長）
	var arr [5]int
	arr[0] = 10
	arr[1] = 20
	fmt.Println("配列:", arr)

	// 配列の初期化
	numbers := [5]int{1, 2, 3, 4, 5}
	fmt.Println("初期化された配列:", numbers)

	// スライス（可変長）
	slice := []int{10, 20, 30}
	fmt.Println("スライス:", slice)

	// スライスへの追加
	slice = append(slice, 40, 50)
	fmt.Println("追加後:", slice)
	fmt.Printf("長さ: %d, 容量: %d\n", len(slice), cap(slice))

	// スライスの部分取得
	subSlice := slice[1:4] // インデックス1から3まで
	fmt.Println("部分スライス:", subSlice)

	// makeを使ったスライス作成
	dynamicSlice := make([]int, 5, 10) // 長さ5、容量10
	fmt.Printf("動的スライス: %v, 長さ: %d, 容量: %d\n",
		dynamicSlice, len(dynamicSlice), cap(dynamicSlice))

	// マップ（キー・バリューペア）
	ages := make(map[string]int)
	ages["太郎"] = 25
	ages["花子"] = 23
	fmt.Println("マップ:", ages)

	// マップの初期化
	scores := map[string]int{
		"数学": 90,
		"英語": 85,
		"国語": 88,
	}

	// マップの値取得
	mathScore := scores["数学"]
	fmt.Printf("数学の点数: %d\n", mathScore)

	// 存在チェック
	physicsScore, exists := scores["物理"]
	if exists {
		fmt.Printf("物理の点数: %d\n", physicsScore)
	} else {
		fmt.Println("物理の点数は登録されていません")
	}

	// マップの反復処理
	fmt.Println("全科目の点数:")
	for subject, score := range scores {
		fmt.Printf("%s: %d点\n", subject, score)
	}

	// マップの要素削除
	delete(scores, "英語")
	fmt.Println("削除後のマップ:", scores)
}
