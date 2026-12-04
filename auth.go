package main

import (
	"log"
	"net/http"
	"strconv"
)

type User struct {
	ID    int
	Login string
	Role  string
}

func currentUser(r *http.Request) *User {
	cookie, err := r.Cookie("user_id")
	if err != nil {
		return nil // cookie нет, значит гость
	}

	id, err := strconv.Atoi(cookie.Value)
	if err != nil {
		return nil
	}

	var u User
	err = db.QueryRow("SELECT id, login, role FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Login, &u.Role)
	if err != nil {
		return nil
	}

	return &u
}


func setLoginCookie(w http.ResponseWriter, userID int) {
	http.SetCookie(w, &http.Cookie{
		Name:  "user_id",
		Value: strconv.Itoa(userID),
		Path: "/",
		HttpOnly: true,
	})
}

func registerPage(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "register.html", "")
}

func registerSubmit(w http.ResponseWriter, r *http.Request) {
	login := r.FormValue("login")
	password := r.FormValue("password")

	if login == "" || password == "" {
		tmpl.ExecuteTemplate(w, "register.html", "Заполните логин и пароль")
		return
	}

	result, err := db.Exec("INSERT INTO users (login, password) VALUES (?, ?)", login, password)
	if err != nil {
		log.Println("Ошибка регистрации:", err)
		tmpl.ExecuteTemplate(w, "register.html", "Не удалось зарегистрироваться: возможно, логин уже занят")
		return
	}

	id, _ := result.LastInsertId()
	setLoginCookie(w, int(id))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func loginPage(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "login.html", "")
}

func loginSubmit(w http.ResponseWriter, r *http.Request) {
	login := r.FormValue("login")
	password := r.FormValue("password")

	var id int
	err := db.QueryRow("SELECT id FROM users WHERE login = ? AND password = ?", login, password).
		Scan(&id)
	if err != nil {
		tmpl.ExecuteTemplate(w, "login.html", "Неверный логин или пароль")
		return
	}

	setLoginCookie(w, id)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:  "user_id",
		Value: "",
		Path:  "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
