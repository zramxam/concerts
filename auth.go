package main

import (
	"log"
	"net/http"
	"strconv"
)

// User - пользователь сайта. Пароль сюда специально не кладём:
// он нужен только при входе, а на страницах нам он ни к чему.
type User struct {
	ID    int
	Login string
	Role  string // "user" или "admin"
}

// currentUser определяет, кто сейчас смотрит страницу.
// Возвращает *User (указатель на пользователя) или nil, если это гость.
// Указатель здесь нужен именно ради nil: обычная структура "пустой" быть не может,
// а указатель может ни на что не указывать. Как в Lua: либо таблица, либо nil.
func currentUser(r *http.Request) *User {
	// r.Cookie ищет в запросе cookie с именем "user_id".
	// Возвращает два значения: сам cookie и ошибку (если его нет).
	cookie, err := r.Cookie("user_id")
	if err != nil {
		return nil // cookie нет, значит гость
	}

	// В cookie всё хранится как текст, а нам нужно число.
	// strconv.Atoi - это аналог tonumber(), только вместо nil при неудаче
	// он возвращает ошибку вторым значением.
	// Здесь := допустим, потому что переменная id новая (err уже есть, ей просто присвоят значение).
	id, err := strconv.Atoi(cookie.Value)
	if err != nil {
		return nil // в cookie лежит мусор, считаем гостем
	}

	// Ищем пользователя с таким id в базе.
	// Знак ? - это место для значения, которое подставит сама библиотека.
	// Никогда не склеивай SQL из строк вручную: так делаются взломы (SQL-инъекции).
	var u User
	err = db.QueryRow("SELECT id, login, role FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Login, &u.Role)
	if err != nil {
		return nil // пользователя с таким id нет (например, удалён)
	}

	return &u // & означает "верни адрес этой структуры"
}

// setLoginCookie запоминает в браузере, что пользователь с этим id вошёл.
func setLoginCookie(w http.ResponseWriter, userID int) {
	http.SetCookie(w, &http.Cookie{
		Name:  "user_id",
		Value: strconv.Itoa(userID), // Itoa - число в строку (как tostring)
		// Path "/" значит "действует на всём сайте".
		// Без этого cookie работал бы только на странице, где его поставили (например /login).
		Path: "/",
		// HttpOnly запрещает JavaScript на странице читать этот cookie.
		HttpOnly: true,
	})
}

// registerPage показывает пустую форму регистрации.
// Это обработчик: функция, которую сервер вызывает, когда приходит нужный запрос.
// w - "куда писать ответ", r - "что прислал браузер".
func registerPage(w http.ResponseWriter, r *http.Request) {
	// Третий аргумент - данные для шаблона. Здесь это текст ошибки; пустой текст = ошибки нет.
	tmpl.ExecuteTemplate(w, "register.html", "")
}

// registerSubmit обрабатывает отправленную форму регистрации.
func registerSubmit(w http.ResponseWriter, r *http.Request) {
	// FormValue достаёт значение поля формы по его имени (атрибут name в HTML).
	// Это как params.login в Lua-веб-фреймворках.
	login := r.FormValue("login")
	password := r.FormValue("password")

	// Проверяем, что оба поля заполнены.
	if login == "" || password == "" {
		tmpl.ExecuteTemplate(w, "register.html", "Заполните логин и пароль")
		return // выходим, дальше ничего делать не нужно
	}

	// Добавляем пользователя. Роль не указываем: в таблице для неё
	// стоит значение по умолчанию 'user'. Так что админом через форму стать нельзя.
	result, err := db.Exec("INSERT INTO users (login, password) VALUES (?, ?)", login, password)
	if err != nil {
		// Самая вероятная причина ошибки - логин уже занят (в таблице он UNIQUE).
		// Саму ошибку пишем в консоль для себя, а пользователю показываем понятный текст.
		log.Println("ошибка регистрации:", err)
		tmpl.ExecuteTemplate(w, "register.html", "Не удалось зарегистрироваться: возможно, логин уже занят")
		return
	}

	// База сама присвоила пользователю id. Узнаём, какой именно.
	// Вторым значением идёт ошибка, она здесь невозможна, поэтому выбрасываем её через _.
	id, _ := result.LastInsertId()

	// Сразу "входим" за пользователя, чтобы не просить его вводить данные второй раз.
	// int(id) - преобразование типа: LastInsertId даёт int64, а наша функция ждёт int.
	setLoginCookie(w, int(id))

	// Перенаправляем на главную. Код 303 говорит браузеру: "теперь иди по этому адресу обычным GET-запросом".
	// Если бы мы просто показали страницу, то при обновлении (F5) форма отправилась бы повторно.
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// loginPage показывает пустую форму входа.
func loginPage(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "login.html", "")
}

// loginSubmit обрабатывает отправленную форму входа.
func loginSubmit(w http.ResponseWriter, r *http.Request) {
	login := r.FormValue("login")
	password := r.FormValue("password")

	// Ищем пользователя, у которого совпадают и логин, и пароль.
	var id int
	err := db.QueryRow("SELECT id FROM users WHERE login = ? AND password = ?", login, password).
		Scan(&id)
	if err != nil {
		// Если строка не нашлась, Scan вернёт ошибку. Это и значит "неверные данные".
		// Специально не уточняем, что именно неверно: логин или пароль.
		tmpl.ExecuteTemplate(w, "login.html", "Неверный логин или пароль")
		return
	}

	setLoginCookie(w, id)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// logout выходит из аккаунта: просто стирает cookie.
func logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:  "user_id",
		Value: "",
		Path:  "/", // Path должен быть тем же, что при создании, иначе браузер не найдёт нужный cookie
		// MaxAge -1 значит "удали этот cookie прямо сейчас".
		MaxAge: -1,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
