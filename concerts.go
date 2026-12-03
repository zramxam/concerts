package main

type Concert struct {
	ID         int
	Title      string
	Venue      string
	Date       string
	ArtistName string
	Genre      string
}

func getConcerts() ([]Concert, error) {
	rows, err := db.Query(`
		SELECT c.id, c.title, c.venue, c.date, a.name, a.genre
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
		err := rows.Scan(&c.ID, &c.Title, &c.Venue, &c.Date, &c.ArtistName, &c.Genre)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	
	return list, rows.Err()
}