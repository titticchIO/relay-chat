package api

import (
	"encoding/base64"
	"errors"
	"io"
	"mime/multipart"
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

var reURL = regexp.MustCompile(`^https?://.+`)
var reDataURL = regexp.MustCompile(`^data:image/(jpeg|jpg|png|gif|webp);base64,`)

func validatePhoto(photo string) error {
	if photo == "" {
		return nil // Photo opzionale
	}

	// Caso 1: URL normale (http/https)
	if reURL.MatchString(photo) {
		if len(photo) < 1 || len(photo) > 2048 {
			return errors.New("photo URL must be between 1 and 2048 characters")
		}
		return nil
	}

	// Caso 2: Data URL (base64)
	if strings.HasPrefix(photo, "data:image/") {
		if !reDataURL.MatchString(photo) {
			return errors.New("invalid data URL format, must be: data:image/{jpeg|png|gif|webp};base64")
		}

		// Estrai la parte base64
		parts := strings.Split(photo, ",")
		if len(parts) != 2 {
			return errors.New("invalid data URL structure")
		}

		base64Data := parts[1]

		// Valida base64
		decoded, err := base64.StdEncoding.DecodeString(base64Data)
		if err != nil {
			return errors.New("invalid base64 encoding")
		}

		// Limita dimensione (es. 5MB)
		if len(decoded) > 5*1024*1024 {
			return errors.New("image size exceeds 5MB limit")
		}

		// Verifica magic bytes per tipo immagine
		if err := validateImageMagicBytes(decoded); err != nil {
			return err
		}

		return nil
	}

	// Caso 3: Base64 puro (senza data URL prefix)
	decoded, err := base64.StdEncoding.DecodeString(photo)
	if err != nil {
		return errors.New("photo must be a valid URL or base64 encoded image")
	}

	// Limita dimensione
	if len(decoded) > 5*1024*1024 {
		return errors.New("image size exceeds 5MB limit")
	}

	// Verifica magic bytes
	if err := validateImageMagicBytes(decoded); err != nil {
		return err
	}

	return nil
}

// validateImageMagicBytes verifica che i byte corrispondano a un'immagine valida
func validateImageMagicBytes(data []byte) error {
	if len(data) < 4 {
		return errors.New("image data too short")
	}

	// JPEG: FF D8 FF
	if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return nil
	}

	// PNG: 89 50 4E 47
	if data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
		return nil
	}

	// GIF: 47 49 46 38
	if data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x38 {
		return nil
	}

	// WebP: 52 49 46 46 ... 57 45 42 50
	if len(data) >= 12 &&
		data[0] == 0x52 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x46 &&
		data[8] == 0x57 && data[9] == 0x45 && data[10] == 0x42 && data[11] == 0x50 {
		return nil
	}

	return errors.New("unsupported image format (must be JPEG, PNG, GIF, or WebP)")
}

func validateGroupName(name string) error {
	if name == "" {
		return errors.New("group name cannot be empty")
	}

	// Rimuovi spazi bianchi all'inizio e alla fine
	name = strings.TrimSpace(name)

	if len(name) < 1 || len(name) > 100 {
		return errors.New("group name must be between 1 and 100 characters")
	}

	if !reGroupName.MatchString(name) {
		return errors.New("group name can only contain alphanumeric characters, spaces, underscores and hyphens")
	}

	return nil
}

func validateUserIds(userIds []int) error {
	if len(userIds) == 0 {
		return errors.New("userIds cannot be empty")
	}

	if len(userIds) > 50 {
		return errors.New("cannot add more than 50 users at once")
	}

	// Verifica che tutti gli ID siano validi (positivi)
	for i, id := range userIds {
		if id <= 0 {
			return errors.New("invalid user ID at index " + strconv.Itoa(i))
		}
	}

	// Verifica che non ci siano duplicati
	seen := make(map[int]bool)
	for i, id := range userIds {
		if seen[id] {
			return errors.New("duplicate user ID " + strconv.Itoa(id) + " at index " + strconv.Itoa(i))
		}
		seen[id] = true
	}

	return nil
}

var emojiRegex = regexp.MustCompile(`^(\p{So}|\p{Sk}|\x{200D}|\x{FE0F})+$`)

func validateEmoji(emoji string) error {
	if emoji == "" {
		return errors.New("emoji cannot be empty")
	}

	// Rimuovi spazi bianchi
	emoji = strings.TrimSpace(emoji)

	if len(emoji) < 1 || len(emoji) > 10 {
		return errors.New("emoji must be between 1 and 10 characters")
	}

	if !emojiRegex.MatchString(emoji) {
		return errors.New("invalid emoji: only emoji characters are allowed")
	}

	return nil
}

func validateConversationIDs(ids []int) error {
	if len(ids) == 0 {
		return errors.New("conversationIds must not be empty")
	}
	if len(ids) > 20 {
		return errors.New("too many conversationIds (max 20)")
	}

	seen := make(map[int]struct{}, len(ids))
	for i, id := range ids {
		if id <= 0 {
			return errors.New("conversationIds must be positive integers (index " + strconv.Itoa(i) + ")")
		}
		if _, dup := seen[id]; dup {
			return errors.New("duplicate conversationId " + strconv.Itoa(id))
		}
		seen[id] = struct{}{}
	}
	return nil
}

var allowedImageContentTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

func parseAndValidateMultipartImage(w http.ResponseWriter, r *http.Request, fieldName string, maxFileSize int64) (multipart.File, *multipart.FileHeader, string, error) {
	contentType := r.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "multipart/form-data") {
		return nil, nil, "", errors.New("content type must be multipart/form-data")
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxFileSize)
	if err := r.ParseMultipartForm(maxFileSize); err != nil {
		return nil, nil, "", errors.New("invalid multipart payload or file too large")
	}

	file, header, err := r.FormFile(fieldName)
	if err != nil {
		return nil, nil, "", errors.New("missing file field: " + fieldName)
	}

	sniff := make([]byte, 512)
	n, err := io.ReadFull(file, sniff)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		file.Close()
		return nil, nil, "", errors.New("cannot read uploaded file")
	}

	detectedType := http.DetectContentType(sniff[:n])
	ext, ok := allowedImageContentTypes[detectedType]
	if !ok {
		file.Close()
		return nil, nil, "", errors.New("unsupported image format (must be JPEG, PNG, GIF, or WebP)")
	}

	if _, err = file.Seek(0, io.SeekStart); err != nil {
		file.Close()
		return nil, nil, "", errors.New("cannot rewind uploaded file")
	}

	return file, header, ext, nil
}
