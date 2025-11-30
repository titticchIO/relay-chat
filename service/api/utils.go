package api

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func GetAuthenticatedId(r *http.Request) (int, error) {
	authHeader := r.Header.Get("Authorization")
	// 1. Controlla che l'header esista e inizi con "Bearer "
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return 0, errors.New("token missing or invalid format")
	}

	// 2. Estrai il token vero e proprio
	token := strings.TrimPrefix(authHeader, "Bearer ")
	token = strings.TrimSpace(token)

	// 3. Converti in intero e gestisci l'errore
	id, err := strconv.Atoi(token)
	if err != nil {
		return 0, errors.New("token is not a valid user ID")
	}

	return id, nil
}

func sanitizeMessage(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (m *messSent) Validate() error {
	if m.Message == "" && len(m.Media) == 0 {
		return errors.New("at least one of message or media required")
	}
	if m.Message != "" {
		m.Message = sanitizeMessage(m.Message)
		if len(m.Message) < 1 || len(m.Message) > 5000 {
			return errors.New("invalid message length")
		}
	}
	if len(m.Media) > 0 {
		if len(m.Media) < 1 || len(m.Media) > 10 {
			return errors.New("invalid media items count")
		}
		for i, item := range m.Media {
			if len(item) == 0 {
				return errors.New("empty media item at index " + strconv.Itoa(i))
			}
			if len(item) > 10485760 {
				return errors.New("media item too large at index " + strconv.Itoa(i))
			}
		}
	}
	return nil
}

var reGroupName = regexp.MustCompile(`^[a-zA-Z0-9 _-]+$`)

func (nc *NewConversation) Validate() error {
	// type
	if nc.Type != "private" && nc.Type != "group" {
		return errors.New("invalid type")
	}

	// userIds
	if len(nc.UserIds) < 1 || len(nc.UserIds) > 100 {
		return errors.New("invalid userIds length")
	}
	for _, id := range nc.UserIds {
		if id <= 0 {
			return errors.New("invalid user id in userIds")
		}
	}

	// Regole specifiche per i casi (oneOf)
	switch nc.Type {
	case "private":
		// almeno 2 utenti (tu + almeno un altro, se nel payload includi anche te)
		if len(nc.UserIds) != 1 {
			return errors.New("private conversation requires 1 userIds")
		}
	case "group":
		// groupName obbligatorio, 1..100 e pattern
		if len(nc.GroupName) < 1 || len(nc.GroupName) > 100 {
			return errors.New("invalid groupName length")
		}
		if !reGroupName.MatchString(nc.GroupName) {
			return errors.New("invalid groupName pattern")
		}
		// almeno 2 utenti
		if len(nc.UserIds) < 2 {
			return errors.New("group conversation requires at least 2 userIds")
		}
	}

	// Nota: groupPhoto nello schema è PhotoUpload (multipart/form-data).
	// Qui è string/placeholder: valida separatamente nell’endpoint dedicato se usi upload.

	return nil
}

var reUsername = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func validateUsername(username string) error {
	if len(username) < 3 || len(username) > 50 {
		return errors.New("username must be between 3 and 50 characters")
	}
	if !reUsername.MatchString(username) {
		return errors.New("username can only contain alphanumeric characters, underscores and hyphens")
	}
	return nil
}
