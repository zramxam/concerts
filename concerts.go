package main

type Concert struct {
	ID         int
	ArtistID   int
	Title      string
	Venue      string
	Date       string
	ArtistName string
	Genre      string
}

func getConcerts() ([]Concert, error) {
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
		err := rows.Scan(&c.ID, &c.ArtistID, &c.Title, &c.Venue, &c.Date, &c.ArtistName, &c.Genre)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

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