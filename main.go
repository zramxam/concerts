package main

import (
	"html/template"
	"log"
	"net/http"
)

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

type IndexPage struct {
	User       *User
	Concerts   []Concert
	Registered map[int]bool
}

func main() {
	initDB()
	http.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Главная страница
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		concerts, err := getConcerts()
		if err != nil {
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			log.Println(err)
			return
		}

		user := currentUser(r)

		registered := map[int]bool{}
		if user != nil {
			registered, err = getRegisteredSet(user.ID)
			if err != nil {
				http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
				log.Println(err)
				return
			}
		}

		page := IndexPage{
			User:       user,
			Concerts:   concerts,
			Registered: registered,
		}

		err = tmpl.ExecuteTemplate(w, "index.html", page)
		if err != nil {
			log.Println(err)
		}
	})

	// Регистрация и вход
	http.HandleFunc("GET /register", registerPage)
	http.HandleFunc("POST /register", registerSubmit)
	http.HandleFunc("GET /login", loginPage)
	http.HandleFunc("POST /login", loginSubmit)
	http.HandleFunc("GET /logout", logout)

	// Запись
	http.HandleFunc("GET /my", loginOnly(myConcertsPage))
	http.HandleFunc("POST /concerts/{id}/join", loginOnly(joinConcert))
	http.HandleFunc("POST /concerts/{id}/leave", loginOnly(leaveConcert))

	// Админка
	http.HandleFunc("GET /admin/artists", adminOnly(adminArtistsPage))
	http.HandleFunc("GET /admin/artists/new", adminOnly(adminArtistNewPage))
	http.HandleFunc("POST /admin/artists", adminOnly(adminArtistCreate))
	http.HandleFunc("GET /admin/artists/{id}/edit", adminOnly(adminArtistEditPage))
	http.HandleFunc("POST /admin/artists/{id}", adminOnly(adminArtistUpdate))
	http.HandleFunc("POST /admin/artists/{id}/delete", adminOnly(adminArtistDelete))
	http.HandleFunc("GET /admin/concerts", adminOnly(adminConcertsPage))
	http.HandleFunc("GET /admin/concerts/new", adminOnly(adminConcertNewPage))
	http.HandleFunc("POST /admin/concerts", adminOnly(adminConcertCreate))
	http.HandleFunc("GET /admin/concerts/{id}/edit", adminOnly(adminConcertEditPage))
	http.HandleFunc("POST /admin/concerts/{id}", adminOnly(adminConcertUpdate))
	http.HandleFunc("POST /admin/concerts/{id}/delete", adminOnly(adminConcertDelete))

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
