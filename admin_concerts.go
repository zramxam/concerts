package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
)

type AdminConcertsPage struct {
	User     *User
	Concerts []Concert
}

type ConcertForm struct {
	Title   string 
	Action  string  
	Concert Concert 
	Artists []Artist
	Error   string 
}

func renderConcertForm(w http.ResponseWriter, title, action string, c Concert, errText string) {
	artists, err := getArtists()
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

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

func parseConcertForm(r *http.Request) (Concert, string) {
	c := Concert{
		Title: strings.TrimSpace(r.FormValue("title")),
		Venue: strings.TrimSpace(r.FormValue("venue")),
		Date:  strings.TrimSpace(r.FormValue("date")),
	}

	artistID, err := strconv.Atoi(r.FormValue("artist_id"))
	if err != nil {
		return c, "Выберите артиста"
	}
	c.ArtistID = artistID

	if c.Title == "" || c.Venue == "" || c.Date == "" {
		return c, "Заполните название, место и дату"
	}

	return c, ""
}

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

func adminConcertNewPage(w http.ResponseWriter, r *http.Request) {
	renderConcertForm(w, "Новый концерт", "/admin/concerts", Concert{}, "")
}

func adminConcertCreate(w http.ResponseWriter, r *http.Request) {
	c, errText := parseConcertForm(r)

	if errText != "" {
		renderConcertForm(w, "Новый концерт", "/admin/concerts", c, errText)
		return
	}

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

func adminConcertEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	c, err := getConcert(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	renderConcertForm(w, "Редактирование концерта", "/admin/concerts/"+strconv.Itoa(id), c, "")
}

func adminConcertUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	c, errText := parseConcertForm(r)
	c.ID = id

	if errText != "" {
		renderConcertForm(w, "Редактирование концерта", "/admin/concerts/"+strconv.Itoa(id), c, errText)
		return
	}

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

func adminConcertDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	_, err = db.Exec("DELETE FROM concerts WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/concerts", http.StatusSeeOther)
}