package database

import (
	"database/sql"
	"errors"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofrs/uuid"
)

const (
	DefaultProfilePhotoPath = "standard/profile_photo.png"
	DefaultGroupPhotoPath   = "standard/group_photo.png"

	QueryU = `SELECT id, username, photoProfile
	FROM users WHERE id = ?`
)

var ErrUsernameAlreadyInUse = errors.New("nome utente già in uso")

// func (db *appdbimpl) CreateUser(username string, file multipart.File, ext string) (User, error) {
// 	res, err := db.c.Exec("INSERT INTO users (username, photoProfile) VALUES (?, ?)", username, "")
// 	if err != nil {
// 		return User{}, err
// 	}

// 	lastInsertID, err := res.LastInsertId()
// 	if err != nil {
// 		return User{}, err
// 	}

// 	id := int(lastInsertID)
// 	if file != nil {
// 		return db.SetMyPhoto(id, file, ext)
// 	}

// 	var u User
// 	err = db.c.QueryRow(QueryU, id).Scan(&u.Id, &u.Username, &u.PhotoProfile)
// 	if err != nil {
// 		return User{}, err
// 	}
// 	return u, nil
// }

func (db *appdbimpl) DoLogin(username string) (User, error) {
	query := `INSERT OR IGNORE INTO users (username, photoProfile) VALUES (?, ?)`
	if _, err := db.c.Exec(query, username, DefaultProfilePhotoPath); err != nil {
		return User{}, err
	}
	query = `SELECT id, username, photoProfile
	FROM users WHERE username = ?`
	var u User
	if err := db.c.QueryRow(query, username).Scan(&u.Id, &u.Username, &u.PhotoProfile); err != nil {
		return User{}, err
	}
	return u, nil
}

func (db *appdbimpl) GetUsers() ([]User, error) {
	rows, err := db.c.Query("SELECT id, username, photoProfile FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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
	defer rows.Close()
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
	var existingUserID int
	err := db.c.QueryRow("SELECT id FROM users WHERE username = ?", newUsername).Scan(&existingUserID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		// Username disponibile.
	case err != nil:
		return User{}, err
	case existingUserID != authId:
		return User{}, ErrUsernameAlreadyInUse
	}

	tx, err := db.c.Begin()
	if err != nil {
		return User{}, err
	}
	defer func() { _ = tx.Rollback() }()

	query := `UPDATE users
	SET username = ?
	WHERE id = ?`
	_, err = tx.Exec(query, newUsername, authId)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed: users.username") {
			return User{}, ErrUsernameAlreadyInUse
		}
		return User{}, err
	}

	query = `UPDATE comments
	SET username = ?
	WHERE user = ?`
	if _, err = tx.Exec(query, newUsername, authId); err != nil {
		return User{}, err
	}

	var u User
	err = tx.QueryRow(QueryU, authId).Scan(&u.Id, &u.Username, &u.PhotoProfile)
	if err != nil {
		return User{}, err
	}
	if err = tx.Commit(); err != nil {
		return User{}, err
	}
	return u, nil
}

func (db *appdbimpl) SetMyPhoto(authId int, file multipart.File, ext string) (User, error) {
	dir := filepath.Join("storage", "users", strconv.Itoa(authId))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return User{}, err
	}
	uname, err := uuid.NewV4()
	if err != nil {
		return User{}, err
	}
	name := uname.String() + ext
	absPath := filepath.Join(dir, name)
	dst, err := os.Create(absPath)
	if err != nil {
		return User{}, err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, file); err != nil {
		return User{}, err
	}
	relPath := filepath.ToSlash(filepath.Join("users", strconv.Itoa(authId), name))

	query := `UPDATE users
	SET photoProfile = ?
	WHERE id = ?`
	_, err = db.c.Exec(query, relPath, authId)
	if err != nil {
		return User{}, err
	}
	var u User
	err = db.c.QueryRow(QueryU, authId).Scan(&u.Id, &u.Username, &u.PhotoProfile)
	if err != nil {
		return User{}, err
	}
	return u, nil
}
