package main

import (
	"log"
	"net/http"
	"strconv"
)

func loginOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r) == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func backURL(r *http.Request) string {
	if r.FormValue("back") == "/my" {
		return "/my"
	}
	return "/"
}

func getRegisteredSet(userID int) (map[int]bool, error) {
	rows, err := db.Query("SELECT concert_id FROM registrations WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	set := make(map[int]bool)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		set[id] = true
	}
	return set, rows.Err()
}

func getMyConcerts(userID int) ([]Concert, error) {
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

func joinConcert(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	_, err = getConcert(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	_, err = db.Exec("INSERT OR IGNORE INTO registrations (user_id, concert_id) VALUES (?, ?)", user.ID, id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, backURL(r), http.StatusSeeOther)
}

func leaveConcert(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	_, err = db.Exec("DELETE FROM registrations WHERE user_id = ? AND concert_id = ?", user.ID, id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, backURL(r), http.StatusSeeOther)
}

type MyConcertsPage struct {
	User     *User
	Concerts []Concert
}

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
