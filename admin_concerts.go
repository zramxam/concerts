package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
)

// AdminConcertsPage - данные для страницы со списком концертов.
type AdminConcertsPage struct {
	User     *User
	Concerts []Concert
}

// ConcertForm - данные для формы добавления и правки концерта.
// Как и с артистами, один шаблон служит и для создания, и для правки.
type ConcertForm struct {
	Title   string   // заголовок страницы
	Action  string   // адрес, куда форма отправит данные
	Concert Concert  // значения для полей (пустые при создании)
	Artists []Artist // артисты для выпадающего списка
	Error   string   // текст ошибки (пустой, если ошибки нет)
}

// renderConcertForm показывает форму концерта.
// Вынесена в отдельную функцию, потому что форму нужно показывать
// в четырёх местах (новая, правка и две ошибки проверки),
// и без неё один и тот же код пришлось бы копировать.
// Запись "title, action string" значит: оба параметра имеют тип string.
func renderConcertForm(w http.ResponseWriter, title, action string, c Concert, errText string) {
	// Артисты нужны для выпадающего списка.
	artists, err := getArtists()
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	// Собираем всё, что нужно шаблону, в одну структуру.
	form := ConcertForm{
		Title:   title,
		Action:  action,
		Concert: c,
		Artists: artists,
		Error:   errText,
	}

	err = tmpl.ExecuteTemplate(w, "admin_concert_form.html", form)
	if err != nil {
		log.Println(err)
	}
}

// parseConcertForm читает поля формы и проверяет их.
// Возвращает ДВА значения: концерт и текст ошибки.
// Пустой текст ошибки значит "всё хорошо". Это как в Lua: return c, "".
func parseConcertForm(r *http.Request) (Concert, string) {
	// TrimSpace убирает пробелы по краям, чтобы нельзя было сохранить название из одних пробелов.
	c := Concert{
		Title: strings.TrimSpace(r.FormValue("title")),
		Venue: strings.TrimSpace(r.FormValue("venue")),
		Date:  strings.TrimSpace(r.FormValue("date")),
	}

	// Из выпадающего списка пришёл id артиста, но как текст. Превращаем в число.
	// Если выбрать нечего (артистов нет), там будет пустая строка, и Atoi вернёт ошибку.
	artistID, err := strconv.Atoi(r.FormValue("artist_id"))
	if err != nil {
		return c, "Выберите артиста"
	}
	c.ArtistID = artistID

	// Все текстовые поля обязательны.
	if c.Title == "" || c.Venue == "" || c.Date == "" {
		return c, "Заполните название, место и дату"
	}

	return c, "" // ошибок нет
}

// adminConcertsPage показывает таблицу всех концертов.
func adminConcertsPage(w http.ResponseWriter, r *http.Request) {
	concerts, err := getConcerts()
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	page := AdminConcertsPage{
		User:     currentUser(r),
		Concerts: concerts,
	}

	err = tmpl.ExecuteTemplate(w, "admin_concerts.html", page)
	if err != nil {
		log.Println(err)
	}
}

// adminConcertNewPage показывает пустую форму добавления концерта.
func adminConcertNewPage(w http.ResponseWriter, r *http.Request) {
	// Concert{} - пустой концерт: все поля нулевые, ArtistID равен 0.
	// Ни один артист не будет выбран заранее, так и должно быть.
	renderConcertForm(w, "Новый концерт", "/admin/concerts", Concert{}, "")
}

// adminConcertCreate принимает форму добавления и создаёт концерт.
func adminConcertCreate(w http.ResponseWriter, r *http.Request) {
	c, errText := parseConcertForm(r)

	// Если проверка нашла ошибку, показываем форму снова.
	// Введённые значения возвращаем в форму, чтобы не печатать всё заново.
	if errText != "" {
		renderConcertForm(w, "Новый концерт", "/admin/concerts", c, errText)
		return
	}

	// Вставляем в базу. Значения подставляются вместо знаков ? по порядку.
	_, err := db.Exec(
		"INSERT INTO concerts (artist_id, title, venue, date) VALUES (?, ?, ?, ?)",
		c.ArtistID, c.Title, c.Venue, c.Date,
	)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/concerts", http.StatusSeeOther)
}

// adminConcertEditPage показывает форму правки с текущими данными концерта.
func adminConcertEditPage(w http.ResponseWriter, r *http.Request) {
	// id берём из адреса: для /admin/concerts/3/edit это будет "3".
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Ищем концерт в базе. Не нашёлся - 404.
	c, err := getConcert(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	renderConcertForm(w, "Редактирование концерта", "/admin/concerts/"+strconv.Itoa(id), c, "")
}

// adminConcertUpdate принимает форму правки и обновляет концерт.
func adminConcertUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	c, errText := parseConcertForm(r)
	c.ID = id // из формы id не приходит, берём из адреса

	if errText != "" {
		renderConcertForm(w, "Редактирование концерта", "/admin/concerts/"+strconv.Itoa(id), c, errText)
		return
	}

	// WHERE id = ? говорит, какой именно концерт менять. Без него изменились бы все!
	_, err = db.Exec(
		"UPDATE concerts SET artist_id = ?, title = ?, venue = ?, date = ? WHERE id = ?",
		c.ArtistID, c.Title, c.Venue, c.Date, id,
	)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/concerts", http.StatusSeeOther)
}

// adminConcertDelete удаляет концерт.
func adminConcertDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Записи пользователей на этот концерт удалятся сами (ON DELETE CASCADE в схеме).
	_, err = db.Exec("DELETE FROM concerts WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/concerts", http.StatusSeeOther)
}