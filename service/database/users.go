package database

func (db *appdbimpl) CreateUser(username string, photoProfile string) (int, error) {
	res, err := db.c.Exec("INSERT INTO users (username, photoProfile) VALUES (?, ?)", username, photoProfile)
	if err != nil {
		return 0, err
	}

	lastInsertID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(lastInsertID), nil
}

func (db *appdbimpl) GetUsers() ([]User, error) {
	rows, err := db.c.Query("SELECT id, username, photoProfile FROM users")
	if err != nil {
		return nil, err
	}

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.Id, &u.Username, &u.PhotoProfile)
		if err != nil {
			return nil, err
		}
		// Aggiungi l'utente alla lista
		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (db *appdbimpl) GetUsersByUsername(username string) ([]User, error) {
	rows, err := db.c.Query("SELECT id, username, photoProfile FROM users WHERE username = ? ", username)
	if err != nil {
		return nil, err
	}
	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.Id, &u.Username, &u.PhotoProfile)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (db *appdbimpl) SetMyUserName(authId int, newUsername string) (User, error) {
	query := `UPDATE users
	SET username = ?
	WHERE id = ?`
	_, err := db.c.Exec(query, newUsername, authId)
	if err != nil {
		return User{}, err
	}
	var u User
	queryU := `SELECT id, username, photoProfile
	FROM users WHERE id = ?`
	err = db.c.QueryRow(queryU, authId).Scan(&u.Id, &u.Username, &u.PhotoProfile)
	if err != nil {
		return User{}, err
	}
	return u, nil
}

func (db *appdbimpl) SetMyPhoto(authId int, photo string) (User, error) {
	query := `UPDATE users
	SET photoProfile = ?
	WHERE id = ?`
	_, err := db.c.Exec(query, photo, authId)
	if err != nil {
		return User{}, err
	}
	var u User
	queryU := `SELECT id, username, photoProfile
	FROM users WHERE id = ?`
	err = db.c.QueryRow(queryU, authId).Scan(&u.Id, &u.Username, &u.PhotoProfile)
	if err != nil {
		return User{}, err
	}
	return u, nil
}
