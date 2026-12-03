package main

// Concert - один концерт.
// ArtistID нужен форме правки, чтобы выбрать нужного артиста в выпадающем списке.
// ArtistName и Genre берутся из таблицы artists и нужны для показа.
type Concert struct {
	ID         int
	ArtistID   int
	Title      string
	Venue      string
	Date       string
	ArtistName string
	Genre      string
}

// getConcerts достаёт все концерты вместе с данными артиста.
func getConcerts() ([]Concert, error) {
	// JOIN склеивает таблицы: к каждому концерту "подцепляется" его артист.
	// Появилась новая колонка c.artist_id, поэтому ниже в Scan появился &c.ArtistID.
	rows, err := db.Query(`
		SELECT c.id, c.artist_id, c.title, c.venue, c.date, a.name, a.genre
		FROM concerts c
		JOIN artists a ON a.id = c.artist_id
		ORDER BY c.date
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Concert
	for rows.Next() {
		var c Concert
		// Порядок переменных обязан совпадать с порядком колонок в SELECT.
		err := rows.Scan(&c.ID, &c.ArtistID, &c.Title, &c.Venue, &c.Date, &c.ArtistName, &c.Genre)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// getConcert достаёт один концерт по id.
// Если такого нет, вернётся ошибка (мы превратим её в страницу 404).
func getConcert(id int) (Concert, error) {
	var c Concert
	err := db.QueryRow(`
		SELECT c.id, c.artist_id, c.title, c.venue, c.date, a.name, a.genre
		FROM concerts c
		JOIN artists a ON a.id = c.artist_id
		WHERE c.id = ?
	`, id).Scan(&c.ID, &c.ArtistID, &c.Title, &c.Venue, &c.Date, &c.ArtistName, &c.Genre)
	return c, err
}