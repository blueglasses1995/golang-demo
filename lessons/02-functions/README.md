# レッスン2: Golang関数

## 概要
Goの関数について学びます。関数定義、複数の戻り値、名前付き戻り値、可変長引数、クロージャ、高階関数など、Goの関数の特徴的な機能を理解します。

## メリット

### 1. 複数戻り値のサポート
- エラーハンドリングが自然に表現できる
- タプルやラッパー型が不要
- 関数の意図が明確になる

```go
result, err := doSomething()
if err != nil {
    // エラー処理
}
```

### 2. 名前付き戻り値
- 戻り値の意味が明確
- ドキュメンテーションが改善される
- 空のreturnで自動返却可能

### 3. ファーストクラス関数
- 関数を変数に代入可能
- 関数を引数として渡せる
- 高階関数の実装が容易

### 4. クロージャ
- 状態を保持できる
- カプセル化が可能
- コールバックパターンの実装に有用

## デメリット

### 1. デフォルト引数がない
- 関数のオーバーロードが不可
- オプショナルパラメータの実装に工夫が必要
- 複数のラッパー関数が必要になることがある

### 2. 名前付き引数がない
- 引数が多い場合、順序を覚える必要がある
- 構造体を使った回避策が必要
- 可読性が低下することがある

### 3. ジェネリクス関数の制限
- Go 1.18以前はinterface{}に頼る必要があった
- 型アサーションが必要
- コードの重複が発生しやすい

### 4. 例外機構がない
- エラーを明示的に返す必要がある
- エラーチェックのコードが冗長
- panicは例外的な状況でのみ使用

## 技術的原理

### 関数のメモリレイアウト

#### スタックフレーム
関数が呼び出されると、スタックフレームが作成されます：

```
+------------------+
| 戻りアドレス      |
+------------------+
| 引数             |
+------------------+
| ローカル変数      |
+------------------+
| 戻り値           |
+------------------+
```

Goは**呼び出し規約（calling convention）**として、引数と戻り値をスタック経由で渡します。

#### 値渡しとポインタ渡し
Goは**値渡し**のみをサポートします：

```go
func modifyValue(x int) {
    x = 100  // コピーを変更（元の値は変わらない）
}

func modifyPointer(x *int) {
    *x = 100  // ポインタ経由で元の値を変更
}
```

大きな構造体を渡す場合は、ポインタを使用してコピーコストを削減します。

### 複数戻り値の実装

複数戻り値は、コンパイラによって複数のスタックスロットに配置されます：

```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

内部的には、2つの戻り値がスタック上に配置されます。

### クロージャの実装

クロージャは、関数と環境（キャプチャした変数）を組み合わせたものです：

```go
func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}
```

`count`変数はヒープに割り当てられ、返された関数から参照されます。これにより、関数呼び出し後も状態が保持されます。

### defer文の実装

`defer`は、関数の終了時に実行される遅延実行を提供します：

```go
func example() {
    defer fmt.Println("最後に実行")
    fmt.Println("最初に実行")
}
```

内部的には、deferされた関数呼び出しはスタック（defer chain）に積まれ、LIFO（後入れ先出し）順で実行されます。

## ユースケース

### 1. エラーハンドリング
複数戻り値を使った明示的なエラー処理：

```go
data, err := readFile("config.json")
if err != nil {
    log.Fatal(err)
}
```

### 2. リソース管理
deferを使った確実なリソース解放：

```go
file, err := os.Open("data.txt")
if err != nil {
    return err
}
defer file.Close()  // 関数終了時に必ず実行
```

### 3. コールバックパターン
関数を引数として渡す：

```go
http.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
    // リクエストハンドラ
})
```

### 4. 関数オプションパターン
可変長引数を使った設定：

```go
server := NewServer(
    WithPort(8080),
    WithTimeout(30*time.Second),
    WithLogger(logger),
)
```

## 実装例

### 例1: 基本的な関数定義

```go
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
    return  // 空のreturnで名前付き変数を返す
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
```

### 例2: 可変長引数

```go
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
```

### 例3: クロージャと高階関数

```go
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
```

### 例4: defer、panic、recover

```go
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
```

### 例5: 関数オプションパターン

```go
package main

import (
    "fmt"
    "time"
)

// サーバー設定
type ServerConfig struct {
    Host    string
    Port    int
    Timeout time.Duration
    MaxConn int
}

// オプション関数型
type ServerOption func(*ServerConfig)

// オプション関数群
func WithHost(host string) ServerOption {
    return func(c *ServerConfig) {
        c.Host = host
    }
}

func WithPort(port int) ServerOption {
    return func(c *ServerConfig) {
        c.Port = port
    }
}

func WithTimeout(timeout time.Duration) ServerOption {
    return func(c *ServerConfig) {
        c.Timeout = timeout
    }
}

func WithMaxConnections(max int) ServerOption {
    return func(c *ServerConfig) {
        c.MaxConn = max
    }
}

// サーバー作成関数
func NewServer(options ...ServerOption) *ServerConfig {
    // デフォルト設定
    config := &ServerConfig{
        Host:    "localhost",
        Port:    8080,
        Timeout: 30 * time.Second,
        MaxConn: 100,
    }

    // オプションを適用
    for _, option := range options {
        option(config)
    }

    return config
}

func main() {
    // デフォルト設定でサーバー作成
    server1 := NewServer()
    fmt.Printf("サーバー1: %+v\n", server1)

    // カスタム設定でサーバー作成
    server2 := NewServer(
        WithHost("0.0.0.0"),
        WithPort(9000),
        WithTimeout(60*time.Second),
    )
    fmt.Printf("サーバー2: %+v\n", server2)

    // 一部の設定のみ変更
    server3 := NewServer(
        WithPort(3000),
    )
    fmt.Printf("サーバー3: %+v\n", server3)
}
```

## 実行方法

```bash
# 各例を実行
go run example1_basics.go
go run example2_variadic.go
go run example3_closures.go
go run example4_defer.go
go run example5_options.go
```

## 練習問題

### 問題1: フィボナッチ数列
n番目のフィボナッチ数を返す再帰関数と、メモ化を使った最適化版を実装してください。

### 問題2: Map関数
スライスの各要素に関数を適用する汎用的なMap関数を実装してください。

### 問題3: Reduce関数
スライスの要素を集約するReduce関数を実装してください。

### 問題4: リトライ機構
関数の実行を指定回数リトライする高階関数を実装してください。

### 問題5: チェーン可能な計算機
メソッドチェーンで計算できる計算機を実装してください。
例: `calculator.Add(5).Multiply(2).Subtract(3).Result()` → 7

## 次のステップ

関数について理解したら、[レッスン3: 構造体とメソッド](../03-structs-methods/README.md)に進んで、Goの型システムとオブジェクト指向的な設計を学びましょう。

## 参考リソース

- [Effective Go - Functions](https://go.dev/doc/effective_go#functions)
- [Go by Example: Functions](https://gobyexample.com/functions)
- [Go Blog: Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
