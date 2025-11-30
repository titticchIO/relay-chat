package database

import (
	"database/sql"
	"errors"
)

func (db *appdbimpl) GetMyConversations(authId int) ([]ConversationPreview, error) {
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

func (db *appdbimpl) NewPrivateConversation(authId int, otherId int) (PrivateConversation, error) {
	if authId == otherId {
		return PrivateConversation{}, errors.New("cannot create conversation with yourself")
	}

	// Controlla se esiste già una conversazione privata tra questi due utenti
	var existingId int
	checkQuery := `
        SELECT c.id 
        FROM conversations c
        JOIN users_conversations uc1 ON uc1.conversation = c.id AND uc1.user = ?
        JOIN users_conversations uc2 ON uc2.conversation = c.id AND uc2.user = ?
        WHERE c.type = 'private'
        LIMIT 1`
	err := db.c.QueryRow(checkQuery, authId, otherId).Scan(&existingId)
	if err == nil && existingId > 0 {
		return PrivateConversation{}, errors.New("conversation already exists")
	}
	if err != nil && err != sql.ErrNoRows {
		return PrivateConversation{}, err
	}
	queryC := `INSERT INTO conversations(type)
	VALUES ("private")`
	res, err := db.c.Exec(queryC)
	if err != nil {
		return PrivateConversation{}, err
	}
	cid, err := res.LastInsertId()
	if err != nil {
		return PrivateConversation{}, err
	}
	queryauthUC := `INSERT INTO users_conversations(user, conversation)
	VALUES (?, ?)`
	_, err = db.c.Exec(queryauthUC, authId, cid)
	if err != nil {
		return PrivateConversation{}, err
	}
	_, err = db.c.Exec(queryauthUC, otherId, cid)
	if err != nil {
		return PrivateConversation{}, err
	}
	var user1, user2 User
	queryU := `SELECT id, username, photoProfile
	FROM users WHERE id = ?`
	err = db.c.QueryRow(queryU, authId).Scan(&user1.Id, &user1.Username, &user1.PhotoProfile)
	if err != nil {
		return PrivateConversation{}, err
	}
	err = db.c.QueryRow(queryU, otherId).Scan(&user2.Id, &user2.Username, &user2.PhotoProfile)
	if err != nil {
		return PrivateConversation{}, err
	}
	var newConv PrivateConversation
	newConv.Id = int(cid)
	newConv.TypeC = "private"
	newConv.Participants = []User{user1, user2}
	return newConv, nil
}

func (db *appdbimpl) NewGroupConversation(authId int, userIds []int, groupName string, groupPhoto string) (GroupConversation, error) {
	queryC := `INSERT INTO conversations(type, groupName, groupPhoto)
	VALUES("group", ?, ?)`
	res, err := db.c.Exec(queryC, groupName, groupPhoto)
	if err != nil {
		return GroupConversation{}, err
	}
	cid, err := res.LastInsertId()
	if err != nil {
		return GroupConversation{}, err
	}
	queryUC := `INSERT INTO users_conversations(user, conversation)
	VALUES (?, ?)`
	_, err = db.c.Exec(queryUC, authId, cid)
	if err != nil {
		return GroupConversation{}, err
	}
	var ul []User
	for _, userId := range userIds {
		_, err := db.c.Exec(queryUC, userId, cid)
		if err != nil {
			return GroupConversation{}, err
		}
		var u User
		queryU := `SELECT id, username, photoProfile
		FROM users WHERE id = ?`
		err = db.c.QueryRow(queryU, userId).Scan(&u.Id, &u.Username, &u.PhotoProfile)
		if err != nil {
			return GroupConversation{}, err
		}
		ul = append(ul, u)
	}
	var gc GroupConversation
	gc.Id = int(cid)
	gc.TypeC = "group"
	gc.GroupName = groupName
	gc.GroupPhoto = groupPhoto
	gc.Participants = ul
	return gc, nil
}
