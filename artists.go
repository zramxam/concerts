package main

type Artist struct {
	ID    int
	Name  string
	Genre string
}

func getArtists() ([]Artist, error) {
	rows, err := db.Query("SELECT id, name, genre FROM artists ORDER BY name")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []Artist
	for rows.Next() {
		var a Artist
		err := rows.Scan(&a.ID, &a.Name, &a.Genre)
		if err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func getArtist(id int) (Artist, error) {
	var a Artist
	err := db.QueryRow("SELECT id, name, genre FROM artists WHERE id = ?", id).
		Scan(&a.ID, &a.Name, &a.Genre)
	return a, err
}