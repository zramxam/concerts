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
}
