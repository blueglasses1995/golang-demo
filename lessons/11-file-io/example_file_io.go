package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

// ファイルへの書き込み
func writeFile(filename string, content string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(content)
	return err
}

// ファイルの読み込み（全体）
func readFile(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ファイルの読み込み（行ごと）
func readFileByLine(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 1
	for scanner.Scan() {
		fmt.Printf("%d: %s\n", lineNum, scanner.Text())
		lineNum++
	}

	return scanner.Err()
}

// ファイルのコピー
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

func main() {
	filename := "test.txt"

	fmt.Println("=== ファイルへの書き込み ===")
	content := "Hello, Go!\nThis is a test file.\n行3\n"
	if err := writeFile(filename, content); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("File written successfully")

	fmt.Println("\n=== ファイルの読み込み（全体） ===")
	data, err := readFile(filename)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(data)

	fmt.Println("=== ファイルの読み込み（行ごと） ===")
	if err := readFileByLine(filename); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("\n=== ファイルのコピー ===")
	if err := copyFile(filename, "test_copy.txt"); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("File copied successfully")

	// クリーンアップ
	os.Remove(filename)
	os.Remove("test_copy.txt")
}
