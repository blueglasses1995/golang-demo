# レッスン3: 構造体とメソッド

## 概要
Goの構造体（struct）とメソッドについて学びます。カスタム型の定義、フィールドの管理、メソッドの実装、値レシーバとポインタレシーバの違いなど、Goにおけるオブジェクト指向プログラミングの基礎を理解します。

## メリット

### 1. シンプルな型定義
- クラスの代わりに構造体を使用
- 継承がないため、複雑な階層構造が生まれない
- コンポジション（埋め込み）による柔軟な設計

### 2. 値型とポインタ型の明確な区別
- メモリレイアウトが明確
- コピーか参照かを明示的に選択可能
- パフォーマンス最適化が容易

### 3. メソッドの柔軟性
- 任意の型にメソッドを定義可能
- レシーバの型を明示的に指定
- 関数とメソッドの使い分けが明確

### 4. 埋め込みによる再利用
- インターフェースの自動実装
- コードの再利用が簡単
- 柔軟なコンポジション

## デメリット

### 1. 継承がない
- クラス階層が作れない
- オーバーライドがない
- 既存のコードパターンの移植が難しい場合がある

### 2. コンストラクタがない
- NewXxx関数を手動で作成する必要がある
- 初期化の強制が困難
- 規約に依存する部分がある

### 3. private/publicの制御が限定的
- パッケージレベルでのみ制御可能
- 同じパッケージ内からはすべてアクセス可能
- 細かいアクセス制御ができない

### 4. メソッドとフィールドの名前空間が分離
- メソッド名とフィールド名が衝突することがある
- 命名に注意が必要

## 技術的原理

### 構造体のメモリレイアウト

構造体のフィールドは、メモリ上に連続して配置されます：

```go
type Person struct {
    Name string  // 16バイト（string header）
    Age  int     // 8バイト
}
```

メモリ配置：
```
+------------------+
| Name (ptr)  8B   |
| Name (len)  8B   |
+------------------+
| Age         8B   |
+------------------+
```

#### メモリアライメント
Goコンパイラは、効率的なメモリアクセスのためにフィールドを**アライメント**します：

```go
type Example struct {
    a bool   // 1バイト
    b int64  // 8バイト
    c bool   // 1バイト
}
// 実際のサイズ: 24バイト（パディング込み）

type Optimized struct {
    b int64  // 8バイト
    a bool   // 1バイト
    c bool   // 1バイト
}
// 実際のサイズ: 16バイト
```

### 値レシーバ vs ポインタレシーバ

#### 値レシーバ
```go
func (p Person) GetName() string {
    return p.Name
}
```
- 構造体のコピーが作成される
- 元の構造体は変更されない
- 小さな構造体に適している

#### ポインタレシーバ
```go
func (p *Person) SetName(name string) {
    p.Name = name
}
```
- ポインタ経由でアクセス
- 元の構造体を変更可能
- 大きな構造体のコピーを避けられる

### メソッドセット

型のメソッドセットは、その型が実装するメソッドの集合です：

- `T`型: 値レシーバのメソッドのみ
- `*T`型: 値レシーバとポインタレシーバのメソッド両方

```go
type MyType struct{}

func (m MyType) ValueMethod() {}
func (m *MyType) PointerMethod() {}

var t MyType
t.ValueMethod()    // OK
t.PointerMethod()  // OK（Goが自動的に&tに変換）

var p *MyType
p.ValueMethod()    // OK（Goが自動的に*pに変換）
p.PointerMethod()  // OK
```

### 埋め込み（Embedding）

Goでは、フィールド名を省略して型を埋め込むことができます：

```go
type Engine struct {
    Power int
}

func (e Engine) Start() {
    fmt.Println("Engine started")
}

type Car struct {
    Engine  // 埋め込み
    Model string
}

car := Car{Engine: Engine{Power: 200}, Model: "Sedan"}
car.Start()  // Engine.Start()が自動的に呼ばれる
```

内部的には、Goコンパイラが自動的に委譲メソッドを生成します。

## ユースケース

### 1. データモデル
```go
type User struct {
    ID        int
    Username  string
    Email     string
    CreatedAt time.Time
}
```

### 2. ビジネスロジック
```go
type Account struct {
    Balance float64
}

func (a *Account) Deposit(amount float64) {
    a.Balance += amount
}
```

### 3. 設定管理
```go
type Config struct {
    Host string
    Port int
    TLS  bool
}
```

### 4. インターフェース実装
```go
type FileLogger struct {
    file *os.File
}

func (f *FileLogger) Log(message string) {
    fmt.Fprintln(f.file, message)
}
```

## 実装例

### 例1: 基本的な構造体とメソッド

```go
package main

import (
	"fmt"
	"time"
)

// Person構造体の定義
type Person struct {
	FirstName string
	LastName  string
	Age       int
	BirthDate time.Time
}

// コンストラクタ関数
func NewPerson(firstName, lastName string, age int) *Person {
	return &Person{
		FirstName: firstName,
		LastName:  lastName,
		Age:       age,
		BirthDate: time.Now().AddDate(-age, 0, 0),
	}
}

// 値レシーバのメソッド - 構造体を変更しない
func (p Person) FullName() string {
	return p.FirstName + " " + p.LastName
}

// 値レシーバのメソッド
func (p Person) IsAdult() bool {
	return p.Age >= 18
}

// ポインタレシーバのメソッド - 構造体を変更する
func (p *Person) HaveBirthday() {
	p.Age++
}

// ポインタレシーバのメソッド
func (p *Person) UpdateName(firstName, lastName string) {
	p.FirstName = firstName
	p.LastName = lastName
}

// Stringerインターフェースの実装
func (p Person) String() string {
	return fmt.Sprintf("%s (age: %d)", p.FullName(), p.Age)
}

func main() {
	// 構造体の作成方法1: リテラル
	person1 := Person{
		FirstName: "太郎",
		LastName:  "山田",
		Age:       25,
	}
	fmt.Println("Person1:", person1.FullName())

	// 構造体の作成方法2: コンストラクタ
	person2 := NewPerson("花子", "佐藤", 30)
	fmt.Println("Person2:", person2)

	// メソッド呼び出し
	fmt.Printf("%s は成人ですか？ %t\n", person2.FullName(), person2.IsAdult())

	// 構造体の変更
	person2.HaveBirthday()
	fmt.Printf("誕生日後: %s\n", person2)

	// 名前の更新
	person2.UpdateName("花", "田中")
	fmt.Printf("名前変更後: %s\n", person2)
}
```

### 例2: 埋め込みとコンポジション

```go
package main

import "fmt"

// 基本となる構造体
type Address struct {
	Street  string
	City    string
	ZipCode string
}

func (a Address) FullAddress() string {
	return fmt.Sprintf("%s, %s %s", a.Street, a.City, a.ZipCode)
}

// Personは独立した構造体
type Person struct {
	Name    string
	Address Address // 明示的なフィールド
}

// Employeeは埋め込みを使用
type Employee struct {
	Name     string
	Address          // 埋め込み（フィールド名なし）
	EmployeeID string
	Department string
}

// Studentも埋め込みを使用
type Student struct {
	Name    string
	Address         // 埋め込み
	StudentID string
	Grade     int
}

func main() {
	// Personの使用（明示的フィールド）
	person := Person{
		Name: "太郎",
		Address: Address{
			Street:  "1-2-3 渋谷",
			City:    "東京",
			ZipCode: "150-0000",
		},
	}
	fmt.Println("Person:", person.Name)
	fmt.Println("住所:", person.Address.FullAddress())

	// Employeeの使用（埋め込み）
	employee := Employee{
		Name: "花子",
		Address: Address{
			Street:  "4-5-6 新宿",
			City:    "東京",
			ZipCode: "160-0000",
		},
		EmployeeID: "E001",
		Department: "営業",
	}
	fmt.Println("\nEmployee:", employee.Name)
	// 埋め込みのため、直接FullAddress()を呼べる
	fmt.Println("住所:", employee.FullAddress())
	fmt.Println("社員ID:", employee.EmployeeID)
	fmt.Println("部署:", employee.Department)

	// Addressのフィールドに直接アクセス可能
	fmt.Println("市:", employee.City)

	// Studentの使用
	student := Student{
		Name: "次郎",
		Address: Address{
			Street:  "7-8-9 池袋",
			City:    "東京",
			ZipCode: "170-0000",
		},
		StudentID: "S001",
		Grade:     3,
	}
	fmt.Println("\nStudent:", student.Name)
	fmt.Println("住所:", student.FullAddress())
	fmt.Println("学年:", student.Grade)
}
```

### 例3: インターフェースとポリモーフィズム

```go
package main

import (
	"fmt"
	"math"
)

// Shapeインターフェース
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle構造体
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Rectangle構造体
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Triangle構造体
type Triangle struct {
	Base   float64
	Height float64
	Side1  float64
	Side2  float64
}

func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

func (t Triangle) Perimeter() float64 {
	return t.Base + t.Side1 + t.Side2
}

// Shapeインターフェースを使った汎用関数
func PrintShapeInfo(s Shape) {
	fmt.Printf("面積: %.2f\n", s.Area())
	fmt.Printf("周囲: %.2f\n", s.Perimeter())
}

func main() {
	circle := Circle{Radius: 5}
	rectangle := Rectangle{Width: 10, Height: 5}
	triangle := Triangle{Base: 6, Height: 4, Side1: 5, Side2: 5}

	fmt.Println("=== Circle ===")
	PrintShapeInfo(circle)

	fmt.Println("\n=== Rectangle ===")
	PrintShapeInfo(rectangle)

	fmt.Println("\n=== Triangle ===")
	PrintShapeInfo(triangle)

	// スライスにまとめて処理
	shapes := []Shape{circle, rectangle, triangle}
	totalArea := 0.0

	for _, shape := range shapes {
		totalArea += shape.Area()
	}
	fmt.Printf("\n全ての図形の合計面積: %.2f\n", totalArea)
}
```

## 実行方法

```bash
go run example1_basics.go
go run example2_embedding.go
go run example3_interfaces.go
```

## 練習問題

### 問題1: 銀行口座
銀行口座を表すAccount構造体を作成し、以下のメソッドを実装してください：
- Deposit(amount float64): 入金
- Withdraw(amount float64) error: 出金（残高不足の場合はエラー）
- Balance() float64: 残高確認
- Transfer(to *Account, amount float64) error: 送金

### 問題2: 図書管理システム
Book構造体とLibrary構造体を作成し、以下の機能を実装してください：
- 本の追加
- 本の検索（タイトルまたは著者）
- 本の貸出と返却

### 問題3: ショッピングカート
ShoppingCart構造体とProduct構造体を作成し、以下の機能を実装してください：
- 商品の追加
- 商品の削除
- 合計金額の計算
- 割引適用

### 問題4: タイマー
Timer構造体を作成し、以下のメソッドを実装してください：
- Start(): タイマー開始
- Stop(): タイマー停止
- Reset(): タイマーリセット
- Elapsed() time.Duration: 経過時間取得

## 次のステップ

構造体とメソッドを理解したら、[レッスン4: ポインタ](../04-pointers/README.md)に進んで、ポインタの詳細と効率的なメモリ管理を学びましょう。

## 参考リソース

- [Effective Go - Data](https://go.dev/doc/effective_go#data)
- [Go by Example: Structs](https://gobyexample.com/structs)
- [Go by Example: Methods](https://gobyexample.com/methods)
