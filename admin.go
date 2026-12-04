package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"
)

func adminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := currentUser(r)

		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if user.Role != "admin" {
			http.Error(w, "Доступ запрещён: нужны права администратора", http.StatusForbidden)
			return
		}

		next(w, r)
	}
}

type AdminArtistsPage struct {
	User    *User
	Artists []Artist
}

type ArtistForm struct {
	Title  string
	Action string
	Artist Artist
	Error  string
}


func adminArtistsPage(w http.ResponseWriter, r *http.Request) {
	artists, err := getArtists()
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	page := AdminArtistsPage{
		User:    currentUser(r),
		Artists: artists,
	}

	err = tmpl.ExecuteTemplate(w, "admin_artists.html", page)
	if err != nil {
		log.Println(err)
	}
}

func adminArtistNewPage(w http.ResponseWriter, r *http.Request) {
	form := ArtistForm{
		Title:  "Новый артист",
		Action: "/admin/artists",
	}
	tmpl.ExecuteTemplate(w, "admin_artist_form.html", form)
}

func adminArtistCreate(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	genre := strings.TrimSpace(r.FormValue("genre"))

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

	_, err := db.Exec("INSERT INTO artists (name, genre) VALUES (?, ?)", name, genre)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/artists", http.StatusSeeOther)
}

func adminArtistEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	artist, err := getArtist(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	form := ArtistForm{
		Title: "Редактирование артиста",
		Action: "/admin/artists/" + strconv.Itoa(id),
		Artist: artist,
	}

	tmpl.ExecuteTemplate(w, "admin_artist_form.html", form)
}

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

	_, err = db.Exec("UPDATE artists SET name = ?, genre = ? WHERE id = ?", name, genre, id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/artists", http.StatusSeeOther)
}

func adminArtistDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	_, err = db.Exec("DELETE FROM artists WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		log.Println(err)
		return
	}

	http.Redirect(w, r, "/admin/artists", http.StatusSeeOther)
}
