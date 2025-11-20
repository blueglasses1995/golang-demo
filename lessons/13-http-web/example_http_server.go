package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// JSONレスポンス用の構造体
type Response struct {
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

// ハンドラー関数
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
}

// JSONレスポンス
func jsonHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Message: "Hello, JSON!",
		Time:    time.Now(),
	}

	json.NewEncoder(w).Encode(response)
}

// パスパラメータ
func userHandler(w http.ResponseWriter, r *http.Request) {
	// URLパスから情報を取得
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Guest"
	}

	fmt.Fprintf(w, "Hello, %s!", name)
}

// POSTリクエストの処理
func postHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var data map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"received": data,
		"status":   "success",
	})
}

// ミドルウェア - ロギング
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("Started %s %s", r.Method, r.URL.Path)

		next(w, r)

		log.Printf("Completed in %v", time.Since(start))
	}
}

func main() {
	// ルートの設定
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/json", loggingMiddleware(jsonHandler))
	http.HandleFunc("/user", loggingMiddleware(userHandler))
	http.HandleFunc("/post", loggingMiddleware(postHandler))

	// サーバーの起動
	port := ":8080"
	fmt.Printf("Server starting on http://localhost%s\n", port)
	fmt.Println("Endpoints:")
	fmt.Println("  GET  /")
	fmt.Println("  GET  /json")
	fmt.Println("  GET  /user?name=YourName")
	fmt.Println("  POST /post")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
