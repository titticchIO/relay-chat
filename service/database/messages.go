package database

import (
	"encoding/json"
	"time"
)

func (db *appdbimpl) SendMessage(cid int, mess string, media []string) (Message, error) {
	authenticatedUser := 1 //da rimpiazzare l'1 con l'id dello user (da implementare bearer)
	mediaJSON, err := json.Marshal(media)
	if err != nil {
		return Message{}, err
	}
	query := `INSERT INTO messages(message, media, conversation, user)
	VALUES (?, ?, ?, ?) ` //da rimpiazzare l'1 con l'id dello user (da implementare bearer)
	res, err := db.c.Exec(query, mess, mediaJSON, cid, authenticatedUser)
	if err != nil {
		return Message{}, err
	}
	lastInsertID, err := res.LastInsertId()
	if err != nil {
		return Message{}, err
	}

	var ms Message
	ms.Id = int(lastInsertID)
	ms.Message = mess
	ms.Media = media
	var timestamp time.Time
	err = db.c.QueryRow("SELECT created_at FROM messages WHERE id = ?", lastInsertID).Scan(&timestamp)
	if err != nil {
		return Message{}, err
	}
	ms.Timestamp = timestamp

	var u UserInfo
	queryU := "SELECT id, username, photoProfile FROM users WHERE id = ?"
	err = db.c.QueryRow(queryU, authenticatedUser).Scan(&u.Id, &u.Username, &u.PhotoProfile)
	if err != nil {
		return Message{}, err
	}
	ms.Sender = u

	return ms, nil
}
