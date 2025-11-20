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
