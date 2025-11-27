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

type ConversationPreview struct {
	Id                int
	LastMessage       string
	LastSender        string
	ConversationPhoto string
	Name              string
	Timestamp         time.Time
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

func (db *appdbimpl) GetMyConversations(authId int) ([]ConversationPreview, error) {
	// query := `SELECT c.id, m.id, m.message, m.media, m.timestamp,
	// um.id, um.username, um.photoProfile, c.type, c.groupName, c.groupPhoto
	// FROM conversations c, users_conversations uc, messages m, users um
	// WHERE uc.conversation = c.id AND uc.user = ? AND m.conversation = c.id AND m.user = um.id
	// ORDER BY m.timestamp DESC
	// LIMIT 1`
	query := `SELECT c.id, c.type, c.groupName, c.groupPhoto
	FROM conversations c, users_conversations uc
	WHERE uc.conversation = c.id AND uc.user = ?`
	rows, err := db.c.Query(query, authId)
	if err != nil {
		return nil, err
	}
	var cp []ConversationPreview
	for rows.Next() {
		var p ConversationPreview
		var t string
		var groupName, groupPhoto sql.NullString
		err := rows.Scan(&p.Id, &t, &groupName, &groupPhoto)
		if err != nil {
			return nil, err
		}

		// 2. Logica per assegnare Nome e Foto
		if t == "group" {
			// Se è un gruppo, usa i dati letti (se validi)
			p.Name = groupName.String
			p.ConversationPhoto = groupPhoto.String
		} else if t == "private" {
			queryU := `SELECT u.username, u.photoProfile
			FROM users u, users_conversations uc
			WHERE u.id = uc.user AND uc.conversation = ? AND uc.user != ?`
			err = db.c.QueryRow(queryU, p.Id, authId).Scan(&p.Name, &p.ConversationPhoto)
		}
		if err != nil {
			return nil, err
		}
		var mediaString, lastMess sql.NullString
		queryM := `SELECT m.message, m.media, m.created_at, u.username
		FROM messages m, users u
		WHERE m.conversation = ? AND m.user = u.id
		ORDER BY created_at DESC
		LIMIT 1`
		err = db.c.QueryRow(queryM, p.Id).Scan(&lastMess, &mediaString, &p.Timestamp, &p.LastSender)
		if err != nil {
			// Gestisci il caso in cui non ci sono messaggi (es. chat vuota)
			p.LastMessage = ""
			// return nil, err // O continua senza errore
		} else {
			// Logica di concatenazione
			if mediaString.Valid && mediaString.String != "[]" && mediaString.String != "" {
				prefix := "📷 " // Emoji macchina fotografica

				if lastMess.Valid && lastMess.String != "" {
					// CONCATENAZIONE QUI:
					p.LastMessage = prefix + lastMess.String
				} else {
					p.LastMessage = "📷 Foto"
				}
			} else {
				p.LastMessage = lastMess.String
			}
		}

		cp = append(cp, p)
	}
	return cp, nil

}
