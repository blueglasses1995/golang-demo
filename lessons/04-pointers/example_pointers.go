package main

import "fmt"

// 値渡し - 元の値は変更されない
func modifyValue(x int) {
	x = 100
	fmt.Println("関数内（値）:", x)
}

// ポインタ渡し - 元の値が変更される
func modifyPointer(x *int) {
	*x = 100
	fmt.Println("関数内（ポインタ）:", *x)
}

// スワップ関数
func swap(a, b *int) {
	*a, *b = *b, *a
}

// 構造体とポインタ
type Person struct {
	Name string
	Age  int
}

func updatePerson(p *Person, name string, age int) {
	p.Name = name
	p.Age = age
}

func main() {
	// 基本的なポインタ
	x := 42
	p := &x // xのアドレスを取得

	fmt.Println("変数x:", x)
	fmt.Println("ポインタp:", p)
	fmt.Println("*p（デリファレンス）:", *p)

	// ポインタ経由で値を変更
	*p = 100
	fmt.Println("変更後のx:", x)

	// 値渡し vs ポインタ渡し
	fmt.Println("\n=== 値渡し ===")
	val := 10
	modifyValue(val)
	fmt.Println("関数外:", val) // 変更されない

	fmt.Println("\n=== ポインタ渡し ===")
	val2 := 10
	modifyPointer(&val2)
	fmt.Println("関数外:", val2) // 変更される

	// スワップ
	fmt.Println("\n=== スワップ ===")
	a, b := 5, 10
	fmt.Printf("スワップ前: a=%d, b=%d\n", a, b)
	swap(&a, &b)
	fmt.Printf("スワップ後: a=%d, b=%d\n", a, b)

	// 構造体のポインタ
	fmt.Println("\n=== 構造体のポインタ ===")
	person := &Person{Name: "太郎", Age: 25}
	fmt.Printf("初期値: %+v\n", person)
	updatePerson(person, "花子", 30)
	fmt.Printf("更新後: %+v\n", person)

	// nilポインタ
	fmt.Println("\n=== nilポインタ ===")
	var ptr *int
	fmt.Println("nilポインタ:", ptr)
	if ptr == nil {
		fmt.Println("ポインタはnilです")
	}

	// newを使った割り当て
	ptr = new(int)
	*ptr = 42
	fmt.Println("new後:", *ptr)
}
