package main

import (
	"ascii-art-web/ascii"
	"html/template"
	"log"
	"net/http"
)

type PageData struct {
	Result string
	Banner string
	Text   string
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii", asciiHandler)
	log.Println("run on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	tmpl.Execute(w, nil)
}
func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}
	text := r.FormValue("text")
	banner := r.FormValue("banner")
	if text == "" || banner == "" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	result, err := ascii.Generate(text, banner)
	if err != nil {
		http.Error(w, "500 internal server", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	data := PageData{
		Result: result,
		Text:   text,
		Banner: banner,
	}

	w.WriteHeader(http.StatusOK)
	tmpl.Execute(w, data)

}
