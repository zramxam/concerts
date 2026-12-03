package main

import (
	"html/template"
	"log"
	"net/http"
)

// ParseGlob загружает сразу все файлы по маске: templates/*.html
// (то есть index.html, login.html и register.html).
// Каждый шаблон получает имя по имени файла, например "login.html".
// Переменная tmpl теперь хранит "набор" шаблонов, а не один.
var tmpl = template.Must(template.ParseGlob("templates/*.html"))

// IndexPage - всё, что нужно главной странице: кто смотрит и что показывать.
// В шаблоне мы обращаемся к этим полям как .User и .Concerts.
type IndexPage struct {
	User     *User
	Concerts []Concert
}

func main() {
	initDB()

	// Главная страница.
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		concerts, err := getConcerts()
		if err != nil {
			http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
			log.Println(err)
			return
		}

		// Собираем данные для страницы. currentUser(r) вернёт пользователя или nil для гостя.
		page := IndexPage{
			User:     currentUser(r),
			Concerts: concerts,
		}

		// ExecuteTemplate выбирает шаблон по имени из набора.
		err = tmpl.ExecuteTemplate(w, "index.html", page)
		if err != nil {
			log.Println(err)
		}
	})

	// Регистрация и вход. Для каждого адреса по два обработчика:
	// GET показывает форму, POST принимает отправленные данные.
	http.HandleFunc("GET /register", registerPage)
	http.HandleFunc("POST /register", registerSubmit)
	http.HandleFunc("GET /login", loginPage)
	http.HandleFunc("POST /login", loginSubmit)
	http.HandleFunc("GET /logout", logout)
	// Админка: каждый обработчик обёрнут в adminOnly,
	// поэтому сначала проверяется роль, и только потом выполняется сам обработчик.
	http.HandleFunc("GET /admin/artists", adminOnly(adminArtistsPage))
	http.HandleFunc("GET /admin/artists/new", adminOnly(adminArtistNewPage))
	http.HandleFunc("POST /admin/artists", adminOnly(adminArtistCreate))
	http.HandleFunc("GET /admin/artists/{id}/edit", adminOnly(adminArtistEditPage))
	http.HandleFunc("POST /admin/artists/{id}", adminOnly(adminArtistUpdate))
	http.HandleFunc("POST /admin/artists/{id}/delete", adminOnly(adminArtistDelete))
	// Админка концертов. Всё так же обёрнуто в adminOnly.
	http.HandleFunc("GET /admin/concerts", adminOnly(adminConcertsPage))
	http.HandleFunc("GET /admin/concerts/new", adminOnly(adminConcertNewPage))
	http.HandleFunc("POST /admin/concerts", adminOnly(adminConcertCreate))
	http.HandleFunc("GET /admin/concerts/{id}/edit", adminOnly(adminConcertEditPage))
	http.HandleFunc("POST /admin/concerts/{id}", adminOnly(adminConcertUpdate))
	http.HandleFunc("POST /admin/concerts/{id}/delete", adminOnly(adminConcertDelete))

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
