package main

import (
	"go-htmx-tutorial/internal/database"
	"go-htmx-tutorial/internal/handlers"
	"log"
	"net/http"
)

func main() {
	// データベースを初期化します。
	database.InitDB()

	// HTTPハンドラを登録します。
	http.HandleFunc("/", handlers.HandleIndex)
	http.HandleFunc("/submit", handlers.HandleSubmit)
	http.HandleFunc("/data", handlers.HandleData)

	// サーバーを起動します。
	log.Println("Server starting on :9090...")
	if err := http.ListenAndServe(":9090", nil); err != nil {
		log.Fatal(err)
	}
}
