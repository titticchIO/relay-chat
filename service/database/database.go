package database

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

// AppDatabase is the high level interface for the DB
type AppDatabase interface {
	// CreateUser(username string, file multipart.File, ext string) (User, error)
	GetUsers() ([]User, error)
	GetUsersByUsername(username string) ([]User, error)
	GetConversation(authId int, id int) (Conversation, error)
	GetMessageByID(id int) (Message, error)
	IsUserInConversation(authId int, conversationId int) (bool, error)
	SendMessage(cid int, mess string, file multipart.File, ext string, authId int) (Message, error)
	GetMyConversations(authId int) ([]ConversationPreview, error)
	NewPrivateConversation(authId int, otherId int) (PrivateConversation, error)
	NewGroupConversation(authId int, userIds []int, groupName string, groupPhoto string) (GroupConversation, error)
	SetMyUserName(authId int, newUsername string) (User, error)
	SetMyPhoto(authId int, file multipart.File, ext string) (User, error)
	LeaveGroup(authId int, cid int) (GroupConversation, error)
	SetGroupName(authId int, cid int, newName string) (GroupConversation, error)
	AddToGroup(authId int, cid int, userIds []int) (GroupConversation, error)
	CommentMessage(authId int, mId int, emoji string) (Comment, error)
	DeleteMessage(authId int, mId int) error
	ForwardMessage(authId int, mId int, cIds []int) (ForwardedMessage, error)
	DeleteComment(authId int, commId int, mId int) error
	SeeReactions(authId int, mId int) ([]Comment, error)
	SetGroupPhoto(authId int, cid int, file multipart.File, ext string) (GroupConversation, error)
	ReplyMessage(authId int, mId int, mess string, media multipart.File, ext string) (Message, error)
	DoLogin(username string) (User, error)
	Ping() error
}

type appdbimpl struct {
	c *sql.DB
}

// New returns a new instance of AppDatabase based on the SQLite connection `db`.
// `db` is required - an error will be returned if `db` is `nil`.
func New(db *sql.DB) (AppDatabase, error) {
	if db == nil {
		return nil, errors.New("database is required when building a AppDatabase")
	}

	// Check if table exists. If not, the database is empty, and we need to create the structure
	var tableName string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND
	name='users';`).Scan(&tableName)
	if errors.Is(err, sql.ErrNoRows) {
		sqlStmt := `
		CREATE TABLE users (
			id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT, 
			username TEXT NOT NULL UNIQUE,
			photoProfile TEXT NOT NULL DEFAULT 'standard/profile_photo.png'
		);
		CREATE TABLE conversations (
			id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL,
			groupName TEXT,
			groupPhoto TEXT
		);
		CREATE TABLE users_conversations (
			user INTEGER NOT NULL,
			conversation INTEGER NOT NULL,
			last_read_message INTEGER,
			PRIMARY KEY (user, conversation),
			FOREIGN KEY (user) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (conversation) REFERENCES conversations(id) ON DELETE CASCADE,
			FOREIGN KEY (last_read_message) REFERENCES messages(id) ON DELETE SET NULL
		);
		CREATE TABLE messages (
			id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			message TEXT,
			media TEXT,
			conversation INTEGER NOT NULL,
			replied_to INTEGER,
			is_forwarded INTEGER NOT NULL DEFAULT 0,
			user INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (conversation) REFERENCES conversations(id) ON DELETE CASCADE,
			FOREIGN KEY (user) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (replied_to) REFERENCES messages(id) ON DELETE SET NULL,
		CHECK (message IS NOT NULL OR media IS NOT NULL)
		);
			CREATE TABLE comments (
				id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
				text TEXT NOT NULL,
				message INTEGER NOT NULL,
				user INTEGER NOT NULL,
				username TEXT NOT NULL,
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY (message) REFERENCES messages(id) ON DELETE CASCADE,
				FOREIGN KEY (user) REFERENCES users(id) ON DELETE CASCADE,
				UNIQUE(message, user)
		);
		`
		_, err = db.Exec(sqlStmt)
		if err != nil {
			return nil, fmt.Errorf("error creating database structure: %w", err)
		}
	}

	indexStmt := `
		CREATE INDEX IF NOT EXISTS idx_messages_conversation ON messages(conversation, created_at, id);
		CREATE INDEX IF NOT EXISTS idx_comments_message ON comments(message);
		CREATE INDEX IF NOT EXISTS idx_users_conversations_conversation ON users_conversations(conversation);
	`
	if _, err = db.Exec(indexStmt); err != nil {
		return nil, fmt.Errorf("error creating database indexes: %w", err)
	}

	if err := ensureDefaultStorageAssets(); err != nil {
		return nil, fmt.Errorf("error ensuring default storage assets: %w", err)
	}

	if err := ensureDefaultUserPhotos(db); err != nil {
		return nil, fmt.Errorf("error ensuring default profile photos: %w", err)
	}

	if err := ensureDefaultGroupPhotos(db); err != nil {
		return nil, fmt.Errorf("error ensuring default group photos: %w", err)
	}

	return &appdbimpl{
		c: db,
	}, nil
}

func ensureDefaultStorageAssets() error {
	for _, relPath := range []string{DefaultProfilePhotoPath, DefaultGroupPhotoPath} {
		if err := ensureDefaultStorageAsset(relPath); err != nil {
			return err
		}
	}
	return nil
}

func ensureDefaultStorageAsset(relPath string) error {
	normalizedRelPath := filepath.FromSlash(relPath)
	dstPath := filepath.Join("storage", normalizedRelPath)
	if _, err := os.Stat(dstPath); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat %s: %w", dstPath, err)
	}

	srcPath, err := findFirstExistingPath(
		filepath.Join("default-storage", normalizedRelPath),
		filepath.Join("storage", normalizedRelPath),
	)
	if err != nil {
		return fmt.Errorf("locating default asset %s: %w", relPath, err)
	}

	if err := copyFile(srcPath, dstPath); err != nil {
		return fmt.Errorf("copying %s to %s: %w", srcPath, dstPath, err)
	}

	return nil
}

func findFirstExistingPath(paths ...string) (string, error) {
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return "", os.ErrNotExist
}

func copyFile(srcPath string, dstPath string) error {
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}

	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return err
	}

	return nil
}

func ensureDefaultUserPhotos(db *sql.DB) error {
	_, err := db.Exec(`
		UPDATE users
		SET photoProfile = ?
		WHERE photoProfile IS NULL OR TRIM(photoProfile) = ''
	`, DefaultProfilePhotoPath)
	return err
}

func ensureDefaultGroupPhotos(db *sql.DB) error {
	_, err := db.Exec(`
		UPDATE conversations
		SET groupPhoto = ?
		WHERE type = 'group' AND (groupPhoto IS NULL OR TRIM(groupPhoto) = '')
	`, DefaultGroupPhotoPath)
	return err
}

func (db *appdbimpl) Ping() error {
	return db.c.Ping()
}
