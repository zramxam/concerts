package main

import (
	"html/template"
	"log"
	"net/http"
)

// Шаблон загружается один раз при старте программы.
var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func main() {
	initDB()

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		concerts, err := getConcerts()
		if err != nil {
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			log.Println(err)
			return
		}
		tmpl.Execute(w, concerts)
	})

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
