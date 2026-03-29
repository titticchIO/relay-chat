package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/titticchIO/relay-chat/service/api/reqcontext"
	"github.com/titticchIO/relay-chat/service/database"
	"github.com/julienschmidt/httprouter"
)

// func (rt *_router) createUser(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
// 	contentType := r.Header.Get("Content-Type")
// 	if !strings.HasPrefix(contentType, "multipart/form-data") {
// 		http.Error(w, "content type must be multipart/form-data", http.StatusBadRequest)
// 		return
// 	}

// 	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
// 	err := r.ParseMultipartForm(10 << 20)
// 	if err != nil {
// 		http.Error(w, "invalid multipart payload or file too large", http.StatusBadRequest)
// 		return
// 	}

// 	username := r.FormValue("username")
// 	if err = validateUsername(username); err != nil {
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}

// 	var file multipart.File
// 	var ext string
// 	file, _, ferr := r.FormFile("photoProfile")
// 	switch {
// 	case ferr == nil:
// 		sniff := make([]byte, 512)
// 		n, readErr := io.ReadFull(file, sniff)
// 		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
// 			file.Close()
// 			http.Error(w, "cannot read uploaded file", http.StatusBadRequest)
// 			return
// 		}

// 		detectedType := http.DetectContentType(sniff[:n])
// 		var ok bool
// 		ext, ok = allowedImageContentTypes[detectedType]
// 		if !ok {
// 			file.Close()
// 			http.Error(w, "unsupported image format (must be JPEG, PNG, GIF, or WebP)", http.StatusBadRequest)
// 			return
// 		}
// 		if _, err = file.Seek(0, io.SeekStart); err != nil {
// 			file.Close()
// 			http.Error(w, "cannot rewind uploaded file", http.StatusBadRequest)
// 			return
// 		}
// 	case errors.Is(ferr, http.ErrMissingFile):
// 		// Foto opzionale in creazione utente.
// 	default:
// 		http.Error(w, "invalid photoProfile field", http.StatusBadRequest)
// 		return
// 	}
// 	if file != nil {
// 		defer file.Close()
// 	}

// 	user, err := rt.db.CreateUser(username, file, ext)
// 	if err != nil {
// 		http.Error(w, "Error creating user: "+err.Error(), http.StatusInternalServerError)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusCreated)
// 	if err = json.NewEncoder(w).Encode(mapUserResponse(user)); err != nil {
// 		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// }

func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "doLogin").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "doLogin", r, rw.statusCode) }()

	var input struct {
		Username string `json:"username"`
	}
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	if err = validateUsername(input.Username); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	u, err := rt.db.DoLogin(input.Username)
	if err != nil {
		http.Error(w, "Error during login: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(mapLoginResponse(u)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) getUsers(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "getUsers").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "getUsers", r, rw.statusCode) }()

	authId, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}

	username := r.URL.Query().Get("username")
	var users []database.User
	if username != "" {
		users, err = rt.db.GetUsersByUsername(username)

	} else {
		users, err = rt.db.GetUsers()
	}
	if err != nil {
		http.Error(w, "Error fetching users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	filteredUsers := make([]database.User, 0, len(users))
	for _, user := range users {
		if user.Id == authId {
			continue
		}
		filteredUsers = append(filteredUsers, user)
	}

	resp := usersListResponse{
		Users: mapUsersResponse(filteredUsers),
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}

}

func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "setMyUserName").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "setMyUserName", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	var input struct {
		Username string `json:"username"`
	}
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	if err = validateUsername(input.Username); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var u database.User
	u, err = rt.db.SetMyUserName(id, input.Username)
	if err != nil {
		if errors.Is(err, database.ErrUsernameAlreadyInUse) {
			http.Error(w, "Nome utente già in uso", http.StatusConflict)
			return
		}
		http.Error(w, "Error changing username: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(mapUserResponse(u)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) setMyPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "setMyPhoto").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "setMyPhoto", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	file, _, ext, err := parseAndValidateMultipartImage(w, r, "photo", 5<<20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()
	var u database.User
	u, err = rt.db.SetMyPhoto(id, file, ext)
	if err != nil {
		http.Error(w, "Error changing profile photo: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(mapUserResponse(u)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}

}
