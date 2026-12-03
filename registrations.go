package main

import (
	"log"
	"net/http"
	"strconv"
)

// loginOnly - обёртка вроде adminOnly, только проще:
// пропускает любого вошедшего пользователя, а гостя отправляет на страницу входа.
func loginOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// currentUser вернёт nil, если это гость.
		if currentUser(r) == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return // без return код пошёл бы дальше и вызвал next
		}
		next(w, r) // это вошедший пользователь, пропускаем
	}
}

// backURL решает, куда вернуть пользователя после нажатия кнопки.
// Форма присылает скрытое поле "back": "/" (главная) или "/my" (мои концерты).
// Любое другое значение заменяем на "/": нельзя слепо доверять тому, что прислал браузер,
// иначе кто-то подставит в форму адрес чужого сайта и мы отправим туда пользователя.
func backURL(r *http.Request) string {
	if r.FormValue("back") == "/my" {
		return "/my"
	}
	return "/"
}

// getRegisteredSet возвращает "множество" id концертов, на которые записан пользователь.
// Тип map[int]bool - это таблица, где ключ - id концерта, а значение - true.
// В Lua так обычно и делают множества: set[id] = true, а проверка if set[id] then.
func getRegisteredSet(userID int) (map[int]bool, error) {
	rows, err := db.Query("SELECT concert_id FROM registrations WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// make создаёт пустую map. Просто объявить "var set map[int]bool" нельзя:
	// такая map равна nil, и запись в неё вызовет панику.
	set := make(map[int]bool)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		set[id] = true // отмечаем: на этот концерт пользователь записан
	}
	return set, rows.Err()
}

// getMyConcerts возвращает полные данные концертов, на которые записан пользователь.
func getMyConcerts(userID int) ([]Concert, error) {
	// Здесь склеиваются три таблицы: registrations -> concerts -> artists.
	// Колонки в SELECT идут в том же порядке, что и в getConcerts, поэтому Scan такой же.
	rows, err := db.Query(`
		SELECT c.id, c.artist_id, c.title, c.venue, c.date, a.name, a.genre
		FROM registrations r
		JOIN concerts c ON c.id = r.concert_id
		JOIN artists a ON a.id = c.artist_id
		WHERE r.user_id = ?
		ORDER BY c.date
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Concert
	for rows.Next() {
		var c Concert
		err := rows.Scan(&c.ID, &c.ArtistID, &c.Title, &c.Venue, &c.Date, &c.ArtistName, &c.Genre)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// joinConcert записывает текущего пользователя на концерт.
func joinConcert(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r) // гарантированно не nil: сюда пускает только loginOnly

	// id концерта берём из адреса: для /concerts/3/join это "3".
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Проверяем, что такой концерт существует (его могли удалить, пока страница была открыта).
	// Сами данные концерта нам не нужны, поэтому первое значение выбрасываем через _.
	_, err = getConcert(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// INSERT OR IGNORE - "вставь, а если такая пара уже есть, молча ничего не делай".
	// Так двойное нажатие кнопки или повторная отправка формы не вызовут ошибку.
	_, err = db.Exec("INSERT OR IGNORE INTO registrations (user_id, concert_id) VALUES (?, ?)", user.ID, id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, backURL(r), http.StatusSeeOther)
}

// leaveConcert отменяет запись текущего пользователя на концерт.
func leaveConcert(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Удаляем строку именно этого пользователя на именно этот концерт.
	// Условие user_id = ? важно: оно не даст отменить чужую запись.
	// Если такой записи нет, DELETE просто ничего не удалит, и это не ошибка.
	_, err = db.Exec("DELETE FROM registrations WHERE user_id = ? AND concert_id = ?", user.ID, id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, backURL(r), http.StatusSeeOther)
}

// MyConcertsPage - данные для страницы "Мои концерты".
type MyConcertsPage struct {
	User     *User
	Concerts []Concert
}

// myConcertsPage показывает концерты, на которые записан пользователь.
func myConcertsPage(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	concerts, err := getMyConcerts(user.ID)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	page := MyConcertsPage{User: user, Concerts: concerts}

	err = tmpl.ExecuteTemplate(w, "my_concerts.html", page)
	if err != nil {
		log.Println(err)
	}
}