package main

import (
	"errors"
	"fmt"
	"strconv"
)

// カスタムエラー型
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

// 標準的なエラー処理
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// カスタムエラーを返す
func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{
			Field:   "age",
			Message: "age must be positive",
		}
	}
	if age > 150 {
		return &ValidationError{
			Field:   "age",
			Message: "age seems unrealistic",
		}
	}
	return nil
}

// エラーラッピング
func processUser(ageStr string) error {
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		return fmt.Errorf("failed to parse age: %w", err)
	}

	if err := validateAge(age); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	fmt.Printf("User age: %d\n", age)
	return nil
}

// 複数のエラーチェック
func multipleOperations() error {
	result1, err := divide(10, 2)
	if err != nil {
		return fmt.Errorf("first operation failed: %w", err)
	}
	fmt.Printf("Result 1: %.2f\n", result1)

	result2, err := divide(20, 0)
	if err != nil {
		return fmt.Errorf("second operation failed: %w", err)
	}
	fmt.Printf("Result 2: %.2f\n", result2)

	return nil
}

func main() {
	fmt.Println("=== 基本的なエラー処理 ===")
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Result: %.2f\n", result)
	}

	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n=== カスタムエラー ===")
	if err := validateAge(25); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Age is valid")
	}

	if err := validateAge(-5); err != nil {
		fmt.Println("Error:", err)
		// 型アサーションでカスタムエラーを取得
		if ve, ok := err.(*ValidationError); ok {
			fmt.Printf("Field: %s, Message: %s\n", ve.Field, ve.Message)
		}
	}

	fmt.Println("\n=== エラーラッピング ===")
	if err := processUser("25"); err != nil {
		fmt.Println("Error:", err)
	}

	if err := processUser("invalid"); err != nil {
		fmt.Println("Error:", err)
		// errors.Unwrapで元のエラーを取得
		if unwrapped := errors.Unwrap(err); unwrapped != nil {
			fmt.Println("Unwrapped:", unwrapped)
		}
	}

	fmt.Println("\n=== 複数の操作 ===")
	if err := multipleOperations(); err != nil {
		fmt.Println("Error:", err)
	}
}
