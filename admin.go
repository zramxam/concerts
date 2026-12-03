package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
)

// adminOnly - "обёртка" над обработчиком.
// Она принимает функцию-обработчик и возвращает новую функцию,
// которая сначала проверяет права, а потом (если всё хорошо) вызывает исходную.
// В Lua это привычный приём: функция, которая принимает функцию и возвращает функцию:
//
//	function adminOnly(next) return function(w, r) ... next(w, r) end end
func adminOnly(next http.HandlerFunc) http.HandlerFunc {
	// Возвращаем новую функцию. Она "помнит" переменную next (это замыкание, как в Lua).
	return func(w http.ResponseWriter, r *http.Request) {
		user := currentUser(r)

		// Гость (nil): отправляем на страницу входа.
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Вошёл, но не админ: показываем ошибку 403 ("доступ запрещён").
		if user.Role != "admin" {
			http.Error(w, "Доступ запрещён: нужны права администратора", http.StatusForbidden)
			return
		}

		// Всё в порядке, это админ. Вызываем настоящий обработчик.
		next(w, r)
	}
}

// AdminArtistsPage - данные для страницы со списком артистов.
type AdminArtistsPage struct {
	User    *User
	Artists []Artist
}

// ArtistForm - данные для формы добавления/редактирования.
// Одна и та же форма (один шаблон) служит и для создания, и для правки.
type ArtistForm struct {
	Title  string // заголовок страницы
	Action string // адрес, куда форма отправит данные
	Artist Artist // значения для полей (пустые при создании)
	Error  string // текст ошибки (пустой, если ошибки нет)
}

// adminArtistsPage показывает таблицу всех артистов.
func adminArtistsPage(w http.ResponseWriter, r *http.Request) {
	artists, err := getArtists()
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	page := AdminArtistsPage{
		// Для проверки прав мы уже вызывали currentUser в adminOnly.
		// Здесь вызываем повторно: это лишний запрос к базе, но для учебного проекта проще.
		User:    currentUser(r),
		Artists: artists,
	}

	err = tmpl.ExecuteTemplate(w, "admin_artists.html", page)
	if err != nil {
		log.Println(err)
	}
}

// adminArtistNewPage показывает пустую форму добавления артиста.
func adminArtistNewPage(w http.ResponseWriter, r *http.Request) {
	form := ArtistForm{
		Title:  "Новый артист",
		Action: "/admin/artists", // форма отправится на POST /admin/artists
	}
	tmpl.ExecuteTemplate(w, "admin_artist_form.html", form)
}

// adminArtistCreate принимает форму добавления и создаёт артиста.
func adminArtistCreate(w http.ResponseWriter, r *http.Request) {
	// Достаём значения полей формы. TrimSpace убирает пробелы по краям,
	// чтобы нельзя было создать артиста с именем из одних пробелов.
	name := strings.TrimSpace(r.FormValue("name"))
	genre := strings.TrimSpace(r.FormValue("genre"))

	// Имя обязательно. Если пусто, показываем форму снова с сообщением.
	// Введённый жанр возвращаем в форму, чтобы пользователю не печатать заново.
	if name == "" {
		form := ArtistForm{
			Title:  "Новый артист",
			Action: "/admin/artists",
			Artist: Artist{Name: name, Genre: genre},
			Error:  "Укажите имя артиста",
		}
		tmpl.ExecuteTemplate(w, "admin_artist_form.html", form)
		return
	}

	// Вставляем в базу. Значения подставляются вместо знаков ?.
	_, err := db.Exec("INSERT INTO artists (name, genre) VALUES (?, ?)", name, genre)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	// Возвращаемся к списку (303, как при регистрации: защита от повторной отправки по F5).
	http.Redirect(w, r, "/admin/artists", http.StatusSeeOther)
}

// adminArtistEditPage показывает форму правки с текущими данными артиста.
func adminArtistEditPage(w http.ResponseWriter, r *http.Request) {
	// r.PathValue("id") достаёт кусок адреса, который в роуте обозначен как {id}.
	// Например, для /admin/artists/3/edit это будет строка "3".
	// Atoi превращает её в число (если там не число, вернётся ошибка).
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r) // 404: такой страницы нет
		return
	}

	// Ищем артиста в базе. Если не нашёлся, тоже 404.
	artist, err := getArtist(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	form := ArtistForm{
		Title: "Редактирование артиста",
		// Itoa превращает число обратно в строку, чтобы склеить адрес через +.
		Action: "/admin/artists/" + strconv.Itoa(id),
		Artist: artist,
	}
	tmpl.ExecuteTemplate(w, "admin_artist_form.html", form)
}

// adminArtistUpdate принимает форму правки и обновляет артиста.
func adminArtistUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	genre := strings.TrimSpace(r.FormValue("genre"))

	if name == "" {
		form := ArtistForm{
			Title:  "Редактирование артиста",
			Action: "/admin/artists/" + strconv.Itoa(id),
			Artist: Artist{ID: id, Name: name, Genre: genre},
			Error:  "Укажите имя артиста",
		}
		tmpl.ExecuteTemplate(w, "admin_artist_form.html", form)
		return
	}

	// UPDATE меняет существующую строку. WHERE id = ? говорит, какую именно.
	// Без WHERE изменились бы вообще все артисты!
	_, err = db.Exec("UPDATE artists SET name = ?, genre = ? WHERE id = ?", name, genre, id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/artists", http.StatusSeeOther)
}

// adminArtistDelete удаляет артиста.
func adminArtistDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Благодаря ON DELETE CASCADE в схеме базы вместе с артистом
	// автоматически удалятся его концерты (и записи на них).
	_, err = db.Exec("DELETE FROM artists WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/artists", http.StatusSeeOther)
}
