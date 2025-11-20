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
