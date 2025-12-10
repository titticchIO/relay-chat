package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

func (db *appdbimpl) SendMessage(cid int, mess string, media []string, authId int) (Message, error) {
	mediaJSON, err := json.Marshal(media)
	if err != nil {
		return Message{}, err
	}
	query := `INSERT INTO messages(message, media, conversation, user)
	VALUES (?, ?, ?, ?) ` // da rimpiazzare l'1 con l'id dello user (da implementare bearer)
	res, err := db.c.Exec(query, mess, mediaJSON, cid, authId)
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

	var u User
	queryU := "SELECT id, username, photoProfile FROM users WHERE id = ?"
	err = db.c.QueryRow(queryU, authId).Scan(&u.Id, &u.Username, &u.PhotoProfile)
	if err != nil {
		return Message{}, err
	}
	ms.Sender = u

	return ms, nil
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

	for rows.Next() { // scorre tutti i messaggi della conversazione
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

		var u User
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

	var participants []User

	queryPart := `SELECT u.id, u.username, u.photoProfile
	FROM users u, users_conversations uc, conversations c
	WHERE uc.user = u.id AND uc.conversation = ?`
	rowsP, errP := db.c.Query(queryPart, c.Id)
	if errP != nil {
		return Conversation{}, err
	}
	for rowsP.Next() {
		var participant User
		err2P := rowsP.Scan(&participant.Id, &participant.Username, &participant.PhotoProfile)
		if err2P != nil {
			return Conversation{}, err
		}
		participants = append(participants, participant)
	}

	c.Participants = participants
	return c, nil
}

func (db *appdbimpl) CommentMessage(authId int, mId int, emoji string) (Comment, error) {
	query := `SELECT COUNT(*)
	FROM messages m, conversations c, users_conversations uc
	WHERE m.conversation = c.id AND m.id = ? AND uc.conversation = c.id AND uc.user = ?`
	var exists int
	err := db.c.QueryRow(query, mId, authId).Scan(&exists)
	if err != nil {
		return Comment{}, err
	}
	if exists == 0 {
		return Comment{}, errors.New("message not found or user not authorized")
	}
	query = `SELECT COUNT(*)
	FROM comments WHERE message = ? AND user = ?`
	err = db.c.QueryRow(query, mId, authId).Scan(&exists)
	if err != nil {
		return Comment{}, err
	}
	if exists != 0 {
		return Comment{}, errors.New("user has already commented this message")
	}
	query = `INSERT INTO comments (text, message, user)
	VALUES (?, ?, ?)`
	res, err := db.c.Exec(query, emoji, mId, authId)
	if err != nil {
		return Comment{}, err
	}
	commId, err := res.LastInsertId()
	if err != nil {
		return Comment{}, err
	}

	var comm Comment
	comm.Id = int(commId)
	comm.Emoticon = emoji
	comm.Message = mId
	comm.User = authId
	return comm, nil

}

func (db *appdbimpl) DeleteMessage(authId int, mId int) error {
	query := `SELECT COUNT(*)
	FROM messages WHERE user = ? AND id = ?`
	var exists int
	err := db.c.QueryRow(query, authId, mId).Scan(&exists)
	if err != nil {
		return err
	}
	if exists == 0 {
		return errors.New("the authenticated user is not the sender of the message or the message doesn't exist")
	}

	query = `DELETE FROM messages WHERE id = ?`
	_, err = db.c.Exec(query, mId)
	if err != nil {
		return err
	}
	return nil
}

func (db *appdbimpl) ForwardMessage(authId int, mId int, cIds []int) (ForwardedMessage, error) {
	query := `SELECT COUNT(*)
	FROM messages m, conversations c, users_conversations uc
	WHERE m.conversation = c.id AND m.id = ? AND uc.conversation = c.id AND uc.user = ?`
	var exists int
	err := db.c.QueryRow(query, mId, authId).Scan(&exists)
	if err != nil {
		return ForwardedMessage{}, err
	}
	if exists == 0 {
		return ForwardedMessage{}, errors.New("the authenticated user is not in the conversation of the message")
	}
	query = `SELECT COUNT(*)
	FROM users_conversations WHERE user = ? AND conversation = ?`
	for _, cId := range cIds {
		var exists int
		err := db.c.QueryRow(query, authId, cId).Scan(&exists)
		if err != nil {
			return ForwardedMessage{}, err
		}
		if exists == 0 {
			return ForwardedMessage{}, errors.New("the user is not in one of the selected conversation")
		}
	}
	query = `SELECT message, media
	FROM messages WHERE id = ?`
	var message sql.NullString
	var media []byte

	err = db.c.QueryRow(query, mId).Scan(&message, &media)
	if err != nil {
		return ForwardedMessage{}, err
	}

	queryIns := `INSERT INTO messages(message, media, conversation, user)
    VALUES (?, ?, ?, ?)`

	for _, cId := range cIds {
		_, err = db.c.Exec(queryIns, message, media, cId, authId)
		if err != nil {
			return ForwardedMessage{}, err
		}
	}
	var mf ForwardedMessage
	mf.MId = mId
	mf.CId = cIds
	return mf, nil

}

func (db *appdbimpl) DeleteComment(authId int, commId int, mId int) error {
	var dbMessageId int
	query := `SELECT message FROM comments WHERE id = ? AND user = ?`
	err := db.c.QueryRow(query, commId, authId).Scan(&dbMessageId)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return errors.New("comment not found or user not authorized to delete it")
		}
		return err
	}

	if dbMessageId != mId {
		return errors.New("comment does not belong to the specified message")
	}

	// 2. Verifica che l'utente faccia parte della conversazione del messaggio
	query = `SELECT COUNT(*)
    FROM messages m, users_conversations uc
    WHERE m.id = ? AND m.conversation = uc.conversation AND uc.user = ?`

	var exists int
	err = db.c.QueryRow(query, mId, authId).Scan(&exists)
	if err != nil {
		return err
	}
	if exists == 0 {
		return errors.New("user is not in the conversation associated with this message")
	}

	query = `DELETE FROM comments WHERE id = ?`
	_, err = db.c.Exec(query, commId)
	if err != nil {
		return err
	}
	return nil
}

// func (db *appdbimpl) ReplyMessage(authId int, mId int, mess string, media []string) (Message, error) {
// 	query := `SELECT COUNT(*)
// 	FROM messages m, conversations c, users_conversations uc
// 	WHERE m.conversation = c.id AND m.id = ? AND uc.conversation = c.id AND uc.user = ?`
// 	var exists int
// 	err := db.c.QueryRow(query, mId, authId).Scan(&exists)
// 	if err != nil {
// 		return Message{}, err
// 	}
// 	if exists == 0 {
// 		return Message{}, errors.New("the authenticated user is not in the conversation of the message")
// 	}
// 	query = `SELECT c.id
// 	FROM conversations c, messages m
// 	WHERE m.id = ? AND m.conversation = c.id`
// 	var cId string
// 	err = db.c.QueryRow(query, mId).Scan(&cId)
// 	if err != nil {
// 		return Message{}, err
// 	}

// }
// DA CAMBIARE FUNZIONI E COSE PERCHE' E' STATO AGGIUNTO REPLY_TO
