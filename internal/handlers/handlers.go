package handlers

import (
	"bytes"
	"go-htmx-tutorial/internal/database"
	"html/template"
	"log"
	"net/http"
)

// HandleIndex 関数: "/"へのリクエストを処理します。
func HandleIndex(w http.ResponseWriter, r *http.Request) {
	// パッケージ分割に伴い、テンプレートのパスをプロジェクトルートからの相対パスに修正
	tmpl, err := template.ParseFiles("internal/templates/index.html")
	if err != nil {
		http.Error(w, "Could not parse template", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Could not execute template", http.StatusInternalServerError)
	}
}

// HandleSubmit 関数: "/submit"へのPOSTリクエストを処理します。
func HandleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Could not parse form", http.StatusBadRequest)
		return
	}

	message := r.FormValue("message")
	// ハンドラが呼び出され、メッセージを受け取ったことをログに出力
	log.Printf("HandleSubmit called with message: '%s'", message)

	if message == "" {
		w.WriteHeader(http.StatusOK)
		return
	}

	go database.CreateUserData(message)

	// HX-Trigger-After-Settleは、htmxのDOM処理が完了した後にイベントを発火させます。
	// これにより、タイミングの問題が起きにくくなります。
	w.Header().Set("HX-Trigger-After-Settle", "newData")
	w.WriteHeader(http.StatusNoContent)
}

// HandleData 関数: "/data"へのGETリクエストを処理し、現在のデータを返します。
func HandleData(w http.ResponseWriter, r *http.Request) {
	allData, err := database.GetRecentUserData()
	if err != nil {
		http.Error(w, "Could not retrieve data", http.StatusInternalServerError)
		return
	}

	const tmplString = `
{{range .}}
    <div class="alert alert-info">{{.CreatedAt.Format "2006-01-02 15:04:05"}}: {{.Message}}</div>
{{end}}
`
	tmpl := template.Must(template.New("data").Parse(tmplString))

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, allData); err != nil {
		http.Error(w, "Could not execute template", http.StatusInternalServerError)
		return
	}

	buf.WriteTo(w)
}