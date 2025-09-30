package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// UserData 構造体: データベースのテーブルと対応します。
type UserData struct {
	gorm.Model
	Message string
}

// DB はデータベース接続を保持するためのエクスポートされた変数です。
var DB *gorm.DB

// InitDB 関数: データベースへの接続と初期化を行います。
func InitDB() {
	var err error
	dsn := fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=5432 sslmode=disable TimeZone=Asia/Tokyo",
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"))

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("failed to get database instance: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	err = DB.AutoMigrate(&UserData{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
	log.Println("Database migration completed.")
}

// CreateUserData 関数: データをDBとファイルに保存します。
func CreateUserData(message string) {
	newData := UserData{Message: message}
	if result := DB.Create(&newData); result.Error != nil {
		log.Printf("Error saving data to DB: %v", result.Error)
		return
	}
	log.Printf("Successfully saved to DB: %s", message)

	file, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Error opening file: %v", err)
		return
	}
	defer file.Close()

	if _, err := fmt.Fprintf(file, "%s: %s\n", newData.CreatedAt.Format("2006-01-02 15:04:05"), message); err != nil {
		log.Printf("Error writing to file: %v", err)
	} else {
		log.Printf("Successfully wrote to data.log: %s", message)
	}
}

// GetRecentUserData 関数: DBから最新のデータを取得します。
func GetRecentUserData() ([]UserData, error) {
	var allData []UserData
	result := DB.Order("created_at desc").Limit(20).Find(&allData)
	if result.Error != nil {
		return nil, result.Error
	}
	return allData, nil
}
