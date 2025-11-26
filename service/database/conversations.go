package database

import (
	"database/sql"
	"encoding/json"
	"time"
)

type Message struct {
	Id        int
	Message   string
	Media     []string
	Timestamp time.Time
	Sender    UserInfo
}

type UserInfo struct {
	Id           int
	Username     string
	PhotoProfile string
}

// da fare una struct unica dove mettere tutti i campi poi nell'api conversations
// verranno create due struct diverse

type Conversation struct {
	Id           int
	Messages     []Message
	Type         string
	GroupName    string
	GroupPhoto   string
	Participants []UserInfo
}

func (db *appdbimpl) GetConversation(id int) (Conversation, error) {
	var c Conversation
	var groupName, groupPhoto sql.NullString

	queryC := `SELECT id, type, groupName, groupPhoto
	FROM conversations WHERE id = ?`
	err := db.c.QueryRow(queryC, id).Scan(&c.Id, &c.Type, &groupName, &groupPhoto)
	if err != nil {
		return Conversation{}, err
	}
	if groupName.Valid {
		c.GroupName = groupName.String
	}
	if groupPhoto.Valid {
		c.GroupPhoto = groupPhoto.String
	}
	queryM := `SELECT id, message, media, created_at
	FROM messages WHERE conversation = ?`
	rows, err := db.c.Query(queryM, id)
	if err != nil {
		return Conversation{}, err
	}
	var ms []Message

	for rows.Next() { //scorre tutti i messaggi della conversazione
		var m Message
		var mediaString sql.NullString
		err2 := rows.Scan(&m.Id, &m.Message, &mediaString, &m.Timestamp)
		if err2 != nil {
			return Conversation{}, err
		}

		if mediaString.Valid && mediaString.String != "" {
			errJson := json.Unmarshal([]byte(mediaString.String), &m.Media)
			if errJson != nil {
				// Se il JSON è corrotto, possiamo decidere se ignorare o ritornare errore.
				// Qui inizializziamo a slice vuota per sicurezza
				m.Media = []string{}
			}
		} else {
			m.Media = []string{} // Inizializza slice vuota se NULL
		}

		var u UserInfo
		queryU := `SELECT u.id, u.username, u.photoProfile
		FROM users u JOIN messages m ON m.id = ?`
		err3 := db.c.QueryRow(queryU, m.Id).Scan(&u.Id, &u.Username, &u.PhotoProfile)
		if err3 != nil {
			return Conversation{}, err
		}
		m.Sender = u
		ms = append(ms, m)
	}
	c.Messages = ms

	var participants []UserInfo

	queryPart := `SELECT u.id, u.username, u.photoProfile
	FROM users u, users_conversations uc, conversations c
	WHERE uc.user = u.id AND uc.conversation = ?`
	rowsP, errP := db.c.Query(queryPart, c.Id)
	if errP != nil {
		return Conversation{}, err
	}
	for rowsP.Next() {
		var participant UserInfo
		err2P := rowsP.Scan(&participant.Id, &participant.Username, &participant.PhotoProfile)
		if err2P != nil {
			return Conversation{}, err
		}
		participants = append(participants, participant)
	}

	c.Participants = participants
	return c, nil
}
