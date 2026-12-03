package main

// Artist - один музыкант или группа.
type Artist struct {
	ID    int
	Name  string
	Genre string
}

// getArtists достаёт всех артистов из базы, отсортированных по имени.
func getArtists() ([]Artist, error) {
	// Query выполняет SELECT, который возвращает много строк.
	rows, err := db.Query("SELECT id, name, genre FROM artists ORDER BY name")
	if err != nil {
		return nil, err // сообщаем об ошибке тому, кто нас вызвал
	}
	// defer: "закрой результат запроса, когда выйдешь из функции".
	defer rows.Close()

	var list []Artist // пустой список, будем наполнять
	// rows.Next() переходит к следующей строке и возвращает false, когда строки кончились.
	for rows.Next() {
		var a Artist
		// Scan записывает значения колонок в переменные.
		// &a.ID означает "адрес поля ID": Scan кладёт значение прямо туда.
		// Порядок обязан совпадать с порядком колонок в SELECT.
		err := rows.Scan(&a.ID, &a.Name, &a.Genre)
		if err != nil {
			return nil, err
		}
		list = append(list, a) // как table.insert(list, a)
	}
	return list, rows.Err()
}

// getArtist достаёт одного артиста по id.
// Если такого нет, вернётся ошибка (её мы потом превратим в страницу 404).
func getArtist(id int) (Artist, error) {
	var a Artist
	// QueryRow - это Query для случая, когда нужна ровно одна строка.
	// Знак ? заменяется значением id (так безопасно, SQL-инъекции невозможны).
	err := db.QueryRow("SELECT id, name, genre FROM artists WHERE id = ?", id).
		Scan(&a.ID, &a.Name, &a.Genre)
	return a, err
}