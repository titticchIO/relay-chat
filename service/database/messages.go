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
	"time"

	"github.com/gofrs/uuid"
)

const queryCountUserConversationMembership = `SELECT COUNT(*) FROM users_conversations WHERE user = ? AND conversation = ?`

var (
	ErrConversationNotFound  = errors.New("conversation not found")
	ErrConversationForbidden = errors.New("user is not a participant of this conversation")
)

func (db *appdbimpl) SendMessage(cid int, mess string, file multipart.File, ext string, authId int) (Message, error) {
	var exists int
	queryConv := `SELECT COUNT(*) FROM conversations WHERE id = ?`
	err := db.c.QueryRow(queryConv, cid).Scan(&exists)
	if err != nil {
		return Message{}, err
	}
	if exists == 0 {
		return Message{}, errors.New("conversation not found")
	}

	err = db.c.QueryRow(queryCountUserConversationMembership, authId, cid).Scan(&exists)
	if err != nil {
		return Message{}, err
	}
	if exists == 0 {
		return Message{}, errors.New("user is not a participant of this conversation")
	}

	if strings.TrimSpace(mess) == "" && file == nil {
		return Message{}, errors.New("at least one of message or media is required")
	}

	relPath := ""
	if file != nil {
		dir := filepath.Join("storage", "conversations", strconv.Itoa(cid))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return Message{}, err
		}
		uname, err := uuid.NewV4()
		if err != nil {
			return Message{}, err
		}
		name := uname.String() + ext
		absPath := filepath.Join(dir, name)
		dst, err := os.Create(absPath)
		if err != nil {
			return Message{}, err
		}
		defer dst.Close()
		if _, err := io.Copy(dst, file); err != nil {
			return Message{}, err
		}
		relPath = filepath.ToSlash(filepath.Join("conversations", strconv.Itoa(cid), name))
	}

	query := `INSERT INTO messages(message, media, conversation, user)
	VALUES (?, ?, ?, ?)`
	var mediaValue interface{}
	if relPath == "" {
		mediaValue = nil
	} else {
		mediaValue = relPath
	}
	res, err := db.c.Exec(query, mess, mediaValue, cid, authId)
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
	ms.Media = relPath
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

func (db *appdbimpl) GetConversation(authId int, id int) (Conversation, error) {
	var c Conversation
	var groupName, groupPhoto sql.NullString

	queryC := `SELECT id, type, groupName, groupPhoto
	FROM conversations WHERE id = ?`
	err := db.c.QueryRow(queryC, id).Scan(&c.Id, &c.Type, &groupName, &groupPhoto)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Conversation{}, ErrConversationNotFound
		}
		return Conversation{}, err
	}

	inConversation, err := db.IsUserInConversation(authId, id)
	if err != nil {
		return Conversation{}, err
	}
	if !inConversation {
		return Conversation{}, ErrConversationForbidden
	}

	if groupName.Valid {
		c.GroupName = groupName.String
	}
	if groupPhoto.Valid {
		c.GroupPhoto = normalizeGroupPhotoPath(groupPhoto.String)
	} else if c.Type == ConversationTypeGroup {
		c.GroupPhoto = DefaultGroupPhotoPath
	}

	var lastIncomingMessageID sql.NullInt64
	queryLastIncoming := `SELECT MAX(id)
	FROM messages
	WHERE conversation = ? AND user != ?`
	if err = db.c.QueryRow(queryLastIncoming, id, authId).Scan(&lastIncomingMessageID); err != nil {
		return Conversation{}, err
	}
	if lastIncomingMessageID.Valid {
		updateReadQuery := `UPDATE users_conversations
		SET last_read_message = CASE
			WHEN COALESCE(last_read_message, 0) < ? THEN ?
			ELSE last_read_message
		END
		WHERE user = ? AND conversation = ?`
		if _, err = db.c.Exec(updateReadQuery, lastIncomingMessageID.Int64, lastIncomingMessageID.Int64, authId, id); err != nil {
			return Conversation{}, err
		}
	}

	var minOtherParticipantsLastRead sql.NullInt64
	var otherParticipantsCount int
	queryOtherRead := `SELECT COUNT(*), MIN(COALESCE(last_read_message, 0))
	FROM users_conversations
	WHERE conversation = ? AND user != ?`
	err = db.c.QueryRow(queryOtherRead, id, authId).Scan(&otherParticipantsCount, &minOtherParticipantsLastRead)
	if err != nil {
		return Conversation{}, err
	}

	queryM := `SELECT m.id, m.message, m.media, m.created_at, m.replied_to, m.is_forwarded,
		u.id, u.username, u.photoProfile,
		(SELECT COUNT(*) FROM comments c WHERE c.message = m.id) AS reactions_count
	FROM messages m
	JOIN users u ON u.id = m.user
	WHERE m.conversation = ?
	ORDER BY m.created_at ASC, m.id ASC`
	rows, err := db.c.Query(queryM, id)
	if err != nil {
		return Conversation{}, err
	}
	defer rows.Close()
	var ms []Message

	for rows.Next() {
		var m Message
		var messageString sql.NullString
		var mediaString sql.NullString
		var repliedTo sql.NullInt64
		var senderPhoto sql.NullString
		var isForwarded int
		err2 := rows.Scan(
			&m.Id,
			&messageString,
			&mediaString,
			&m.Timestamp,
			&repliedTo,
			&isForwarded,
			&m.Sender.Id,
			&m.Sender.Username,
			&senderPhoto,
			&m.ReactionsCount,
		)
		if err2 != nil {
			return Conversation{}, err2
		}
		if messageString.Valid {
			m.Message = messageString.String
		} else {
			m.Message = ""
		}
		if repliedTo.Valid {
			m.Replied_to = int(repliedTo.Int64)
		}
		m.Is_forwarded = isForwarded == 1

		if mediaString.Valid && mediaString.String != "" {
			m.Media = mediaString.String
		} else {
			m.Media = ""
		}

		if senderPhoto.Valid {
			m.Sender.PhotoProfile = senderPhoto.String
		}
		m.IsRead = m.Sender.Id == authId && otherParticipantsCount > 0 && minOtherParticipantsLastRead.Valid && int64(m.Id) <= minOtherParticipantsLastRead.Int64
		ms = append(ms, m)
	}
	if err = rows.Err(); err != nil {
		return Conversation{}, err
	}
	c.Messages = ms

	var participants []User

	queryPart := `SELECT u.id, u.username, u.photoProfile
	FROM users u
	JOIN users_conversations uc ON uc.user = u.id
	WHERE uc.conversation = ?`
	rowsP, errP := db.c.Query(queryPart, c.Id)
	if errP != nil {
		return Conversation{}, errP
	}
	defer rowsP.Close()
	for rowsP.Next() {
		var participant User
		err2P := rowsP.Scan(&participant.Id, &participant.Username, &participant.PhotoProfile)
		if err2P != nil {
			return Conversation{}, err2P
		}
		participants = append(participants, participant)
	}
	if err = rowsP.Err(); err != nil {
		return Conversation{}, err
	}

	c.Participants = participants
	return c, nil
}

func (db *appdbimpl) GetMessageByID(id int) (Message, error) {
	var m Message
	var messageString, mediaString sql.NullString
	var repliedTo sql.NullInt64
	var senderID int

	query := `SELECT id, message, media, created_at, replied_to, is_forwarded, user,
		(SELECT COUNT(*) FROM comments c WHERE c.message = messages.id) AS reactions_count
	FROM messages WHERE id = ?`
	var isForwarded int
	err := db.c.QueryRow(query, id).Scan(&m.Id, &messageString, &mediaString, &m.Timestamp, &repliedTo, &isForwarded, &senderID, &m.ReactionsCount)
	if err != nil {
		return Message{}, err
	}
	if messageString.Valid {
		m.Message = messageString.String
	}
	if mediaString.Valid {
		m.Media = mediaString.String
	}
	if repliedTo.Valid {
		m.Replied_to = int(repliedTo.Int64)
	}
	m.Is_forwarded = isForwarded == 1

	queryU := `SELECT id, username, photoProfile
	FROM users WHERE id = ?`
	err = db.c.QueryRow(queryU, senderID).Scan(&m.Sender.Id, &m.Sender.Username, &m.Sender.PhotoProfile)
	if err != nil {
		return Message{}, err
	}

	return m, nil
}

func (db *appdbimpl) IsUserInConversation(authId int, conversationId int) (bool, error) {
	var count int
	if err := db.c.QueryRow(queryCountUserConversationMembership, authId, conversationId).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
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
	var username string
	queryUser := `SELECT username FROM users WHERE id = ?`
	if err := db.c.QueryRow(queryUser, authId).Scan(&username); err != nil {
		return Comment{}, err
	}

	query = `INSERT INTO comments (text, message, user, username)
	VALUES (?, ?, ?, ?)`
	res, err := db.c.Exec(query, emoji, mId, authId, username)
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
	comm.Username = username
	return comm, nil
}

func (db *appdbimpl) DeleteMessage(authId int, mId int) error {
	tx, err := db.c.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	query := `SELECT COUNT(*)
	FROM messages WHERE user = ? AND id = ?`
	var exists int
	err = tx.QueryRow(query, authId, mId).Scan(&exists)
	if err != nil {
		return err
	}
	if exists == 0 {
		return errors.New("the authenticated user is not the sender of the message or the message doesn't exist")
	}

	// Sposta last_read_message al messaggio precedente per non azzerare lo storico di lettura
	updateReadQuery := `UPDATE users_conversations
	SET last_read_message = (
		SELECT MAX(m.id)
		FROM messages m
		WHERE m.conversation = users_conversations.conversation
			AND m.id < ?
			AND m.user != users_conversations.user
	)
	WHERE last_read_message = ?`
	if _, err = tx.Exec(updateReadQuery, mId, mId); err != nil {
		return err
	}

	query = `DELETE FROM messages WHERE id = ?`
	if _, err = tx.Exec(query, mId); err != nil {
		return err
	}
	return tx.Commit()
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
	for _, cId := range cIds {
		var exists int
		err := db.c.QueryRow(queryCountUserConversationMembership, authId, cId).Scan(&exists)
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
	var media sql.NullString

	err = db.c.QueryRow(query, mId).Scan(&message, &media)
	if err != nil {
		return ForwardedMessage{}, err
	}

	tx, err := db.c.Begin()
	if err != nil {
		return ForwardedMessage{}, err
	}
	defer func() { _ = tx.Rollback() }()

	queryIns := `INSERT INTO messages(message, media, conversation, user, is_forwarded)
	    VALUES (?, ?, ?, ?, 1)`

	forwarded := ForwardedMessage{
		Items: make([]ForwardedMessageItem, 0, len(cIds)),
	}
	for _, cId := range cIds {
		res, err := tx.Exec(queryIns, message, media, cId, authId)
		if err != nil {
			return ForwardedMessage{}, err
		}
		lastInsertID, err := res.LastInsertId()
		if err != nil {
			return ForwardedMessage{}, err
		}
		forwarded.Items = append(forwarded.Items, ForwardedMessageItem{
			ConversationID: cId,
			MessageID:      int(lastInsertID),
		})
	}
	if err = tx.Commit(); err != nil {
		return ForwardedMessage{}, err
	}
	return forwarded, nil
}

func (db *appdbimpl) DeleteComment(authId int, commId int, mId int) error {
	var dbMessageId int
	query := `SELECT message FROM comments WHERE id = ? AND user = ?`
	err := db.c.QueryRow(query, commId, authId).Scan(&dbMessageId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("comment not found or user not authorized to delete it")
		}
		return err
	}

	if dbMessageId != mId {
		return errors.New("comment does not belong to the specified message")
	}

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

func (db *appdbimpl) SeeReactions(authId int, mId int) ([]Comment, error) {
	var conversationId int
	queryMsg := `SELECT conversation FROM messages WHERE id = ?`
	err := db.c.QueryRow(queryMsg, mId).Scan(&conversationId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("message not found")
		}
		return nil, err
	}

	inConversation, err := db.IsUserInConversation(authId, conversationId)
	if err != nil {
		return nil, err
	}
	if !inConversation {
		return nil, errors.New("the authenticated user is not in the conversation of the message")
	}

	query := `SELECT id, text, message, user, username
		FROM comments
		WHERE message = ?`

	rows, err := db.c.Query(query, mId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		err := rows.Scan(&c.Id, &c.Emoticon, &c.Message, &c.User, &c.Username)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}

func (db *appdbimpl) ReplyMessage(authId int, mId int, mess string, media multipart.File, ext string) (Message, error) {
	var cid int
	queryConv := `SELECT conversation FROM messages WHERE id = ?`
	err := db.c.QueryRow(queryConv, mId).Scan(&cid)
	if err != nil {
		return Message{}, err
	}
	var exists int

	err = db.c.QueryRow(queryCountUserConversationMembership, authId, cid).Scan(&exists)
	if err != nil {
		return Message{}, err
	}
	if exists == 0 {
		return Message{}, errors.New("user is not a participant of this conversation")
	}

	if strings.TrimSpace(mess) == "" && media == nil {
		return Message{}, errors.New("at least one of message or media is required")
	}

	relPath := ""
	if media != nil {
		dir := filepath.Join("storage", "conversations", strconv.Itoa(cid))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return Message{}, err
		}
		uname, err := uuid.NewV4()
		if err != nil {
			return Message{}, err
		}
		name := uname.String() + ext
		absPath := filepath.Join(dir, name)
		dst, err := os.Create(absPath)
		if err != nil {
			return Message{}, err
		}
		defer dst.Close()
		if _, err := io.Copy(dst, media); err != nil {
			return Message{}, err
		}
		relPath = filepath.ToSlash(filepath.Join("conversations", strconv.Itoa(cid), name))
	}

	query := `INSERT INTO messages(message, media, conversation, user, replied_to)
	VALUES (?, ?, ?, ?, ?)`
	var mediaValue interface{}
	if relPath == "" {
		mediaValue = nil
	} else {
		mediaValue = relPath
	}
	res, err := db.c.Exec(query, mess, mediaValue, cid, authId, mId)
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
	ms.Media = relPath
	ms.Replied_to = mId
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
