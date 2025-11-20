package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3" // SQLiteドライバー
)

// User構造体
type User struct {
	ID    int
	Name  string
	Email string
}

// データベース接続の初期化
func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./test.db")
	if err != nil {
		return nil, err
	}

	// テーブル作成
	createTableSQL := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return nil, err
	}

	return db, nil
}

// ユーザーの作成
func createUser(db *sql.DB, name, email string) (int64, error) {
	result, err := db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", name, email)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

// ユーザーの取得
func getUser(db *sql.DB, id int) (*User, error) {
	user := &User{}
	err := db.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id).
		Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// 全ユーザーの取得
func getAllUsers(db *sql.DB) ([]User, error) {
	rows, err := db.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// ユーザーの更新
func updateUser(db *sql.DB, id int, name, email string) error {
	_, err := db.Exec("UPDATE users SET name = ?, email = ? WHERE id = ?", name, email, id)
	return err
}

// ユーザーの削除
func deleteUser(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

func main() {
	// データベース接続
	db, err := initDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Println("=== ユーザーの作成 ===")
	id1, err := createUser(db, "太郎", "taro@example.com")
	if err != nil {
		log.Println("Error:", err)
	} else {
		fmt.Printf("Created user with ID: %d\n", id1)
	}

	id2, _ := createUser(db, "花子", "hanako@example.com")
	fmt.Printf("Created user with ID: %d\n", id2)

	fmt.Println("\n=== ユーザーの取得 ===")
	user, err := getUser(db, int(id1))
	if err != nil {
		log.Println("Error:", err)
	} else {
		fmt.Printf("User: ID=%d, Name=%s, Email=%s\n", user.ID, user.Name, user.Email)
	}

	fmt.Println("\n=== 全ユーザーの取得 ===")
	users, err := getAllUsers(db)
	if err != nil {
		log.Println("Error:", err)
	} else {
		for _, u := range users {
			fmt.Printf("User: ID=%d, Name=%s, Email=%s\n", u.ID, u.Name, u.Email)
		}
	}

	fmt.Println("\n=== ユーザーの更新 ===")
	if err := updateUser(db, int(id1), "山田太郎", "yamada@example.com"); err != nil {
		log.Println("Error:", err)
	} else {
		fmt.Println("User updated successfully")
	}

	fmt.Println("\n=== ユーザーの削除 ===")
	if err := deleteUser(db, int(id2)); err != nil {
		log.Println("Error:", err)
	} else {
		fmt.Println("User deleted successfully")
	}

	// 最終確認
	fmt.Println("\n=== 最終確認 ===")
	users, _ = getAllUsers(db)
	fmt.Printf("Total users: %d\n", len(users))
	for _, u := range users {
		fmt.Printf("User: ID=%d, Name=%s, Email=%s\n", u.ID, u.Name, u.Email)
	}
}
