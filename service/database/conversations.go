package database

import (
	"database/sql"
	"errors"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/gofrs/uuid"
)

const (
	ConversationTypePrivate = "private"
	ConversationTypeGroup   = "group"
	queryGetParticipants    = `
        SELECT u.id, u.username, u.photoProfile
        FROM users u
        JOIN users_conversations uc ON uc.user = u.id
        WHERE uc.conversation = ?`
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
		switch t {
		case ConversationTypeGroup:
			p.Name = groupName.String
			p.ConversationPhoto = groupPhoto.String
		case ConversationTypePrivate:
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
	if err = rows.Err(); err != nil {
		return nil, err
	}

	sort.SliceStable(cp, func(i, j int) bool {
		leftHasMessage := cp[i].LastMessage != ""
		rightHasMessage := cp[j].LastMessage != ""

		if leftHasMessage != rightHasMessage {
			return leftHasMessage
		}

		if !leftHasMessage && !rightHasMessage {
			return cp[i].Id > cp[j].Id
		}

		return cp[i].Timestamp.After(cp[j].Timestamp)
	})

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
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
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
	if groupPhoto == "" {
		groupPhoto = "standard/group_photo.png"
	}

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
	ul := make([]User, 0, len(userIds))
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

func (db *appdbimpl) LeaveGroup(authId int, cid int) (GroupConversation, error) {
	var typeC string
	var groupName, groupPhoto sql.NullString
	query := `SELECT type, groupName, groupPhoto
	FROM conversations WHERE id = ?`
	err := db.c.QueryRow(query, cid).Scan(&typeC, &groupName, &groupPhoto)
	if err != nil {
		return GroupConversation{}, err
	}
	if typeC != `group` {
		return GroupConversation{}, errors.New("cannot leave a private conversation")
	}

	var exists int
	memberQuery := `SELECT COUNT(*) FROM users_conversations 
                    WHERE user = ? AND conversation = ?`
	err = db.c.QueryRow(memberQuery, authId, cid).Scan(&exists)
	if err != nil {
		return GroupConversation{}, err
	}
	if exists == 0 {
		return GroupConversation{}, errors.New("user is not a member of this group")
	}

	query = `DELETE FROM users_conversations
	WHERE user = ? AND conversation = ?`
	_, err = db.c.Exec(query, authId, cid)
	if err != nil {
		return GroupConversation{}, err
	}
	var participants []User

	rows, err := db.c.Query(queryGetParticipants, cid)
	if err != nil {
		return GroupConversation{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Id, &u.Username, &u.PhotoProfile); err != nil {
			return GroupConversation{}, err
		}
		participants = append(participants, u)
	}
	if err = rows.Err(); err != nil {
		return GroupConversation{}, err
	}

	// 5. (Opzionale) Se il gruppo è vuoto, eliminalo
	if len(participants) == 0 {
		_, err = db.c.Exec(`DELETE FROM conversations WHERE id = ?`, cid)
		if err != nil {
			return GroupConversation{}, err
		}
	}

	// 6. Costruisci e restituisci GroupConversation
	gc := GroupConversation{
		Id:           cid,
		TypeC:        "group",
		GroupName:    groupName.String,
		GroupPhoto:   groupPhoto.String,
		Participants: participants,
	}

	return gc, nil

}

func (db *appdbimpl) SetGroupName(authId int, cid int, newName string) (GroupConversation, error) {
	var exists int
	memberQuery := `SELECT COUNT(*) FROM users_conversations 
                    WHERE user = ? AND conversation = ?`
	err := db.c.QueryRow(memberQuery, authId, cid).Scan(&exists)
	if err != nil {
		return GroupConversation{}, err
	}
	if exists == 0 {
		return GroupConversation{}, errors.New("user is not a member of this group")
	}
	query := `SELECT COUNT(*) FROM conversations
	WHERE id = ? and type = "group"`
	err = db.c.QueryRow(query, cid).Scan(&exists)
	if err != nil {
		return GroupConversation{}, err
	}
	if exists == 0 {
		return GroupConversation{}, errors.New("this is not a group")
	}
	query = `UPDATE conversations
	SET groupName = ?
	WHERE id = ?`
	_, err = db.c.Exec(query, newName, cid)
	if err != nil {
		return GroupConversation{}, err
	}
	var participants []User
	rows, err := db.c.Query(queryGetParticipants, cid)
	if err != nil {
		return GroupConversation{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Id, &u.Username, &u.PhotoProfile); err != nil {
			return GroupConversation{}, err
		}
		participants = append(participants, u)
	}
	if err = rows.Err(); err != nil {
		return GroupConversation{}, err
	}
	var gphoto sql.NullString
	query = `SELECT groupPhoto FROM conversations WHERE id = ?`
	err = db.c.QueryRow(query, cid).Scan(&gphoto)
	if err != nil {
		return GroupConversation{}, err
	}
	gc := GroupConversation{
		Id:           cid,
		TypeC:        "group",
		GroupName:    newName,
		GroupPhoto:   gphoto.String,
		Participants: participants,
	}
	return gc, nil
}

func (db *appdbimpl) AddToGroup(authId int, cid int, userIds []int) (GroupConversation, error) {
	query := `SELECT COUNT(*) FROM users_conversations
	WHERE user = ? AND conversation = ?`
	var exists int
	err := db.c.QueryRow(query, authId, cid).Scan(&exists)
	if err != nil {
		return GroupConversation{}, nil
	}
	if exists == 0 {
		return GroupConversation{}, errors.New("the user is not in the group")
	}
	for _, userId := range userIds {
		queryUA := `SELECT COUNT(*)
		FROM users_conversations WHERE user = ? and conversation = ?`
		err = db.c.QueryRow(queryUA, userId, cid).Scan(&exists)
		if err != nil {
			return GroupConversation{}, nil
		}
		if exists != 0 {
			return GroupConversation{}, errors.New("the user is already in the group")
		}

		query = `INSERT INTO users_conversations(user, conversation)
		VALUES (?, ?)`
		_, err = db.c.Exec(query, userId, cid)
		if err != nil {
			return GroupConversation{}, nil
		}
	}
	var participants []User
	rows, err := db.c.Query(queryGetParticipants, cid)
	if err != nil {
		return GroupConversation{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Id, &u.Username, &u.PhotoProfile); err != nil {
			return GroupConversation{}, err
		}
		participants = append(participants, u)
	}
	if err = rows.Err(); err != nil {
		return GroupConversation{}, err
	}
	var gName, gphoto sql.NullString
	query = `SELECT groupName, groupPhoto FROM conversations WHERE id = ?`
	err = db.c.QueryRow(query, cid).Scan(&gName, &gphoto)
	if err != nil {
		return GroupConversation{}, err
	}
	gc := GroupConversation{
		Id:           cid,
		TypeC:        "group",
		GroupName:    gName.String,
		GroupPhoto:   gphoto.String,
		Participants: participants,
	}
	return gc, nil
}

func (db *appdbimpl) SetGroupPhoto(authId int, cid int, file multipart.File, ext string) (GroupConversation, error) {
	var exists int
	memberQuery := `SELECT COUNT(*) FROM users_conversations
	WHERE user = ? AND conversation = ?`
	err := db.c.QueryRow(memberQuery, authId, cid).Scan(&exists)
	if err != nil {
		return GroupConversation{}, err
	}
	if exists == 0 {
		return GroupConversation{}, errors.New("user is not a member of this group")
	}
	groupQuery := `SELECT COUNT(*) FROM conversations
	WHERE id = ? AND type = "group"`
	err = db.c.QueryRow(groupQuery, cid).Scan(&exists)
	if err != nil {
		return GroupConversation{}, err
	}
	if exists == 0 {
		return GroupConversation{}, errors.New("this is not a group")
	}

	dir := filepath.Join("storage", "groups", strconv.Itoa(cid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return GroupConversation{}, err
	}
	u, err := uuid.NewV4()
	if err != nil {
		return GroupConversation{}, err
	}
	name := u.String() + ext
	absPath := filepath.Join(dir, name)
	dst, err := os.Create(absPath)
	if err != nil {
		return GroupConversation{}, err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, file); err != nil {
		return GroupConversation{}, err
	}
	relPath := filepath.ToSlash(filepath.Join("groups", strconv.Itoa(cid), name))
	query := "UPDATE conversations SET groupPhoto = ? WHERE id = ?"
	_, err = db.c.Exec(query, relPath, cid)
	if err != nil {
		return GroupConversation{}, err
	}
	var participants []User
	rows, err := db.c.Query(queryGetParticipants, cid)
	if err != nil {
		return GroupConversation{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Id, &u.Username, &u.PhotoProfile); err != nil {
			return GroupConversation{}, err
		}
		participants = append(participants, u)
	}
	if err = rows.Err(); err != nil {
		return GroupConversation{}, err
	}
	var gName, gphoto sql.NullString
	query = `SELECT groupName, groupPhoto FROM conversations WHERE id = ?`
	err = db.c.QueryRow(query, cid).Scan(&gName, &gphoto)
	if err != nil {
		return GroupConversation{}, err
	}
	gc := GroupConversation{
		Id:           cid,
		TypeC:        "group",
		GroupName:    gName.String,
		GroupPhoto:   gphoto.String,
		Participants: participants,
	}
	return gc, nil
}
