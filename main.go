package main

import (
	"html/template"
	"log"
	"net/http"
)

// Загружаем сразу все шаблоны из папки templates.
var tmpl = template.Must(template.ParseGlob("templates/*.html"))

// IndexPage - всё, что нужно главной странице.
// Registered - "множество" id концертов, на которые записан пользователь.
// Для гостя оно будет пустым.
type IndexPage struct {
	User       *User
	Concerts   []Concert
	Registered map[int]bool
}

func main() {
	initDB()
	// Отдаём файлы из папки static по адресам /static/...
	// FileServer сам читает файл с диска, а StripPrefix отрезает "/static/" от адреса:
	// запрос /static/style.css превращается в поиск файла style.css внутри папки static.
	// Это как string.gsub(path, "^/static/", "") в Lua перед чтением файла.
	http.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Главная страница.
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		concerts, err := getConcerts()
		if err != nil {
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			log.Println(err)
			return
		}

		user := currentUser(r)

		// Для гостя оставляем пустую map, для вошедшего заполняем из базы.
		// Здесь = (а не :=), потому что обе переменные уже объявлены выше.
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

	// Регистрация и вход.
	http.HandleFunc("GET /register", registerPage)
	http.HandleFunc("POST /register", registerSubmit)
	http.HandleFunc("GET /login", loginPage)
	http.HandleFunc("POST /login", loginSubmit)
	http.HandleFunc("GET /logout", logout)

	// Механизм "Иду на концерт": доступен любому вошедшему пользователю (loginOnly).
	http.HandleFunc("GET /my", loginOnly(myConcertsPage))
	http.HandleFunc("POST /concerts/{id}/join", loginOnly(joinConcert))
	http.HandleFunc("POST /concerts/{id}/leave", loginOnly(leaveConcert))

	// Админка артистов (только для админа).
	http.HandleFunc("GET /admin/artists", adminOnly(adminArtistsPage))
	http.HandleFunc("GET /admin/artists/new", adminOnly(adminArtistNewPage))
	http.HandleFunc("POST /admin/artists", adminOnly(adminArtistCreate))
	http.HandleFunc("GET /admin/artists/{id}/edit", adminOnly(adminArtistEditPage))
	http.HandleFunc("POST /admin/artists/{id}", adminOnly(adminArtistUpdate))
	http.HandleFunc("POST /admin/artists/{id}/delete", adminOnly(adminArtistDelete))

	// Админка концертов (только для админа).
	http.HandleFunc("GET /admin/concerts", adminOnly(adminConcertsPage))
	http.HandleFunc("GET /admin/concerts/new", adminOnly(adminConcertNewPage))
	http.HandleFunc("POST /admin/concerts", adminOnly(adminConcertCreate))
	http.HandleFunc("GET /admin/concerts/{id}/edit", adminOnly(adminConcertEditPage))
	http.HandleFunc("POST /admin/concerts/{id}", adminOnly(adminConcertUpdate))
	http.HandleFunc("POST /admin/concerts/{id}/delete", adminOnly(adminConcertDelete))

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
