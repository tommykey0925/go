# Go + htmx + GORM Tutorial

これは、Go言語の基本的なWebアプリケーションのチュートリアルです。
htmxを使ってフロントエンドとのインタラクションを、GORM（ORマッパー）を使ってPostgreSQLデータベースへの接続と操作を実装しています。

## 概要

このアプリケーションは、ユーザーがメッセージを入力すると、それが非同期でサーバーに送信され、データベースとログファイルの両方に保存されます。
保存されたメッセージは、ページ上でリアルタイムに更新・表示されます。

このチュートリアルを通して、以下のGo言語の概念を学ぶことができます。

1.  **基本的なWebサーバーの構築** (`net/http`)
2.  **HTMLテンプレートの利用** (`html/template`)
3.  **ファイルI/O** (`os`, `fmt`)
4.  **非同期処理** (Goroutines)
5.  **ORマッパーの利用** (GORM) と **データベース操作**
6.  **変数宣言とポインタ**
7.  **エラーハンドリング**
8.  **defer文**

## セットアップ方法

1.  **DockerとDocker Composeをインストールします。**
2.  **リポジトリをクローンします。**
3.  **VSCode Dev Containers (Remote - Containers) 拡張機能を使って、コンテナ内でプロジェクトを開きます。**
    -   コンテナのビルドと起動が自動的に行われます。
    -   PostgreSQLデータベースも同時に起動します。
4.  **ターミナルでアプリケーションを起動します。**
    ```bash
    go run ./cmd/app
    ```
5.  **ブラウザで `http://localhost:9090` を開きます。**

## コード解説 (`main.go`)

### 1. 構造体 (struct)

Goでは `struct` を使って、関連するデータフィールドをグループ化し、独自の型を定義します。オブジェクト指向言語のクラスに似ていますが、メソッドは別に定義します。

`gorm.Model` を構造体に埋め込む（Embedding）と、`ID`, `CreatedAt`, `UpdatedAt`, `DeletedAt` フィールドが自動的に追加され、GORMによって管理されます。

```go
// UserData 構造体: データベースのテーブルと対応します。
type UserData struct {
	gorm.Model
	Message string
}
```

### 2. 変数宣言 (`var` vs `:=`) と ポインタ (`*`, `&`)

Goには変数を宣言する方法がいくつかあります。

-   `var db *gorm.DB`: `var`キーワードは変数を宣言します。ここでは `db` という名前の変数を、`*gorm.DB` 型として宣言しています。
-   `*` は**ポインタ型**を示します。`*gorm.DB` は「`gorm.DB` 型の値が格納されているメモリアドレスを指すポインタ」を意味します。ポインタを使うと、大きなデータ構造をコピーせずに、その参照（メモリアドレス）だけを関数に渡すことができ、効率的です。
-   `:=` は**短い変数宣言**で、型を推論して宣言と代入を同時に行います。関数内でのみ使用できます。
    ```go
    // file, err は新しい変数として宣言され、os.OpenFileの結果が代入される
    file, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    ```
-   `&` は**アドレス演算子**で、変数のメモリアドレス（ポインタ）を取得します。
    ```go
    // UserData型の新しいインスタンスを作成し、そのポインタをdb.Createに渡す
    newData := UserData{Message: message}
    db.Create(&newData) 
    ```

### 3. データベース接続と自動マイグレーション

`initDB` 関数でアプリケーションの起動時にデータベース接続を初期化します。

```go
var db *gorm.DB // グローバル変数としてDB接続のポインタを保持

func initDB() {
    var err error
	dsn := "..." // 接続文字列
	
    // gorm.Openは*gorm.DBとerrorを返す
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// AutoMigrateは構造体のポインタを受け取り、テーブルを自動生成する
	err = db.AutoMigrate(&UserData{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
}
```

### 4. エラーハンドリング

Goには例外処理（try-catch）がありません。多くの関数は、通常の結果と一緒に `error` 型の値を返します。エラーが発生したかどうかは、`error` が `nil` かどうかで判断します。これはGoの非常に重要なイディオムです。

```go
// os.OpenFileは*os.Fileとerrorを返す
file, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
// errがnilでなければ、エラーが発生したと判断
if err != nil {
    log.Printf("Error opening file: %v", err)
    return // エラーが発生したら処理を中断
}
```

### 5. `defer`文

`defer` は、そのキーワードが含まれる関数が終了する直前に実行される処理を予約します。リソース（ファイル、DB接続など）を確実に解放するために非常に便利です。`defer` はスタック（LIFO）順で実行されます。

```go
func processAndSaveData(message string) {
    file, err := os.OpenFile(...)
    if err != nil { ... }
    
    // この関数がどのような形で終了しても（returnしても、panicしても）、
    // file.Close()が最後に必ず呼び出される
    defer file.Close()

    // ... ファイルへの書き込み処理 ...
}
```

### 6. 非同期処理 (Goroutine)

`go` キーワードを関数の呼び出しの前につけると、その関数は新しい **Goroutine**（軽量なスレッド）で非同期に実行されます。これにより、時間のかかる処理（DBやファイルへの書き込みなど）をバックグラウンドで行い、メインの処理（ユーザーへのレスポンス返却など）をブロックしません。

```go
func handleSubmit(w http.ResponseWriter, r *http.Request) {
    message := r.FormValue("message")
    
    // processAndSaveDataを非同期で実行
	go processAndSaveData(message)

    // すぐにユーザーにレスポンスを返す
	w.WriteHeader(http.StatusOK)
}
```

### 7. ファイルI/O と DB操作

`processAndSaveData` 関数では、GORMを使ったDB操作と、標準ライブラリを使ったファイルI/Oの両方を行っています。

```go
func processAndSaveData(message string) {
	// --- ORマッパーによるデータ作成 ---
	newData := UserData{Message: message}
	if result := db.Create(&newData); result.Error != nil {
		log.Printf("Error saving data to DB: %v", result.Error)
	}

	// --- ファイルI/O ---
	file, err := os.OpenFile("data.log", os.O_APPEND|os.O_CREATE|O_WRONLY, 0644)
	if err != nil {
		log.Printf("Error opening file: %v", err)
		return
	}
	defer file.Close()

	if _, err := fmt.Fprintf(file, "%s: %s\n", newData.CreatedAt.Format("2006-01-02 15:04:05"), message); err != nil {
		log.Printf("Error writing to file: %v", err)
	}
}
```