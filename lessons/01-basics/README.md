# レッスン1: Golang基本文法

## 概要
Golangの基本的な文法要素を学びます。変数宣言、データ型、制御構造（if、for、switch）について理解し、Goプログラムの基礎を固めます。

## メリット

### 1. シンプルで明確な文法
- キーワードが25個のみで、学習コストが低い
- 一つのことをする方法が明確（"There's one way to do it"）
- コードの可読性が高く、チーム開発に適している

### 2. 型安全性
- 静的型付けによりコンパイル時にエラーを検出
- 型推論により冗長性を削減しつつ安全性を確保
- ランタイムエラーが減少

### 3. 高速なコンパイル
- コンパイル速度が非常に速い（大規模プロジェクトでも数秒）
- 開発のフィードバックサイクルが短縮
- ビルドプロセスが簡単

### 4. 統一されたフォーマット
- `gofmt`による自動コードフォーマット
- スタイル論争が不要
- コードレビューが効率的

## デメリット

### 1. ジェネリクスの制限
- Go 1.18以前はジェネリクスが未サポート（現在は改善）
- 型アサーションやinterface{}の多用が必要な場合がある
- コードの重複が発生することがある

### 2. 表現力の制限
- 三項演算子、while文、do-while文などがない
- 関数型プログラミングの機能が限定的
- mapやfilterなどの高階関数が標準にない

### 3. エラーハンドリングの冗長性
- `if err != nil`が頻出する
- 例外機構がなく、明示的なエラーチェックが必要
- コードが縦に長くなりがち

### 4. 依存性注入の複雑さ
- 継承がないため、オブジェクト指向パターンの実装が異なる
- インターフェースベースの設計が必要

## 技術的原理

### 変数とメモリ管理

#### スタック割り当て vs ヒープ割り当て
Goコンパイラは**エスケープ解析**を実行し、変数をスタックまたはヒープに割り当てます：

- **スタック割り当て**: 関数内でのみ使用される変数（高速、自動解放）
- **ヒープ割り当て**: 関数外に渡される変数、大きな変数（GCによる管理）

```go
func stackAlloc() {
    x := 42  // スタックに割り当て
    fmt.Println(x)
}

func heapAlloc() *int {
    x := 42  // ヒープに割り当て（エスケープ）
    return &x
}
```

#### ゼロ値の概念
Goでは、すべての変数は自動的に**ゼロ値**で初期化されます：
- 数値型: `0`
- 文字列: `""`（空文字列）
- ブール: `false`
- ポインタ、スライス、マップ、チャネル、関数、インターフェース: `nil`

これにより、未初期化変数による予期しない動作を防ぎます。

### 型システム

#### 静的型付けと型推論
```go
var x int = 10       // 明示的型宣言
var y = 20           // 型推論（int）
z := 30              // 短縮宣言（型推論）
```

コンパイラは`:=`演算子を使用した宣言で、右辺の値から型を推論します。

#### 型の厳格性
Goは暗黙的な型変換を行いません：
```go
var i int = 10
var f float64 = i    // エラー！
var f float64 = float64(i)  // OK（明示的変換）
```

### 制御構造の実装

#### forループの多様性
Goには`for`ループしかありませんが、複数の形式をサポート：

```go
// 伝統的なforループ
for i := 0; i < 10; i++ {
    // ループカウンタ使用
}

// whileループ風
for condition {
    // 条件のみ
}

// 無限ループ
for {
    // 無限ループ
}

// rangeループ
for index, value := range collection {
    // コレクションの反復
}
```

内部的には、すべて同じ`for`構文を使用しており、シンプルな実装となっています。

#### switchの特徴
Goの`switch`は他言語と異なり：
- デフォルトで`break`（フォールスルーしない）
- 式なしの`switch`が可能（if-else-ifチェーンの代替）
- 型スイッチをサポート

```go
// 式なしswitch
switch {
case x < 0:
    return "negative"
case x == 0:
    return "zero"
default:
    return "positive"
}
```

## ユースケース

### 1. CLIツール開発
シンプルな文法と単一バイナリ配布により、コマンドラインツールに最適：
- Docker、Kubernetes、Terraform などの実例
- クロスプラットフォーム対応が容易
- 依存関係なしで配布可能

### 2. システムプログラミング
高速実行とメモリ効率の良さから、システムレベルのプログラミングに適合：
- ネットワークプロキシ
- ログ集約システム
- モニタリングエージェント

### 3. マイクロサービス
軽量な実行ファイルと高速な起動時間：
- RESTful API
- gRPCサービス
- コンテナ化されたアプリケーション

### 4. データ処理パイプライン
並行処理のサポートにより、データ処理に効率的：
- ETLパイプライン
- ログ処理
- リアルタイムデータ分析

## 実装例

### 例1: Hello World（基本構造）

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

**説明:**
- `package main`: 実行可能プログラムのエントリポイント
- `import "fmt"`: 標準ライブラリのインポート
- `func main()`: プログラムの開始点

### 例2: 変数宣言とデータ型

```go
package main

import "fmt"

func main() {
    // 変数宣言の様々な方法
    var name string = "太郎"           // 明示的型宣言
    var age = 25                        // 型推論
    height := 175.5                     // 短縮宣言（最も一般的）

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
        isActive   bool       = true
        count      int        = 42
        price      float64    = 99.99
        message    string     = "Hello"
        data       byte       = 255
        unicode    rune       = '日'
    )

    fmt.Printf("名前: %s, 年齢: %d, 身長: %.1fcm\n", name, age, height)
    fmt.Printf("座標: (%d, %d), 値: %d, %d, %d\n", x, y, a, b, c)
    fmt.Printf("アクティブ: %t, カウント: %d, 価格: %.2f円\n",
        isActive, count, price)
    fmt.Printf("メッセージ: %s, バイト: %d, 文字: %c\n",
        message, data, unicode)
}
```

### 例3: 制御構造（if、for、switch）

```go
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
    case 4, 5:  // 複数の条件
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
```

### 例4: データ構造（配列、スライス、マップ）

```go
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
    subSlice := slice[1:4]  // インデックス1から3まで
    fmt.Println("部分スライス:", subSlice)

    // makeを使ったスライス作成
    dynamicSlice := make([]int, 5, 10)  // 長さ5、容量10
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
```

## 実行方法

各実装例を実行するには：

```bash
# ファイルを直接実行
go run example1.go

# コンパイルして実行
go build example1.go
./example1

# フォーマット確認
gofmt -w example1.go
```

## 練習問題

### 問題1: FizzBuzz
1から100までの数字を出力するプログラムを作成してください。ただし：
- 3の倍数の場合は"Fizz"
- 5の倍数の場合は"Buzz"
- 15の倍数の場合は"FizzBuzz"
を出力してください。

### 問題2: 平均値計算
スライスに格納された数値の平均値を計算するプログラムを作成してください。

### 問題3: 単語カウント
文字列内の各単語の出現回数をマップで集計するプログラムを作成してください。

### 問題4: 素数判定
与えられた数が素数かどうかを判定する関数を作成してください。

## 次のステップ

基本文法を理解したら、[レッスン2: 関数](../02-functions/README.md)に進んで、Goの関数の特徴を学びましょう。

## 参考リソース

- [A Tour of Go](https://go.dev/tour/) - 公式インタラクティブチュートリアル
- [Effective Go](https://go.dev/doc/effective_go) - Go言語のベストプラクティス
- [Go by Example](https://gobyexample.com/) - 実例で学ぶGo
