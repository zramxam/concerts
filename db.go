package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB() {
	var err error

	db, err = sql.Open("sqlite", "file:concerts.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatal(err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id       INTEGER PRIMARY KEY AUTOINCREMENT,
		login    TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		role     TEXT NOT NULL DEFAULT 'user'
	);

	CREATE TABLE IF NOT EXISTS artists (
		id    INTEGER PRIMARY KEY AUTOINCREMENT,
		name  TEXT NOT NULL,
		genre TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS concerts (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		artist_id INTEGER NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
		title     TEXT NOT NULL,
		venue     TEXT NOT NULL,
		date      TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS registrations (
		user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		concert_id INTEGER NOT NULL REFERENCES concerts(id) ON DELETE CASCADE,
		PRIMARY KEY (user_id, concert_id)
	);
	`

	_, err = db.Exec(schema)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("База данных готова")
	seedData()
	ensureAdmin()
}

func seedData() {
	var count int // количество артистов в бд
	err := db.QueryRow("SELECT COUNT(*) FROM artists").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}

	if count > 0 {
		return
	}

	_, err = db.Exec(`
	INSERT INTO artists (name, genre) VALUES
		('Северный ветер', 'Рок'),
		('Нейтрино', 'Электроника'),
		('Ночной трамвай', 'Джаз');

	INSERT INTO concerts (artist_id, title, venue, date) VALUES
		(1, 'Зимний тур', 'Клуб Арена', '2026-12-20'),
		(2, 'Новогодний сет', 'Дом культуры', '2026-12-31'),
		(3, 'Джазовый вечер', 'Кафе Метроном', '2027-01-15'),
		(1, 'Акустика при свечах', 'Театр на набережной', '2027-02-14');
	`)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Тестовые данные добавлены")
}

// ensureAdmin создаёт администратора, если в базе нет ни одного.
// Логин и пароль: admin / admin (для учебного проекта этого достаточно).
func ensureAdmin() {
	// Считаем, сколько в базе администраторов.
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}

	// Если хотя бы один есть, ничего не делаем.
	if count > 0 {
		return
	}

	_, err = db.Exec("INSERT INTO users (login, password, role) VALUES ('admin', 'admin', 'admin')")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Создан администратор: admin / admin")
}
