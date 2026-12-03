package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	initDB()

	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Афиша концертов")
	})
	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
