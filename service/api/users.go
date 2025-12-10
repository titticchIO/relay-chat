package api

import (
	"encoding/json"
	"net/http"

	"github.com/titticchIO/relay-chat/service/api/reqcontext"
	"github.com/titticchIO/relay-chat/service/database"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) createUser(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	var input UserInput
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	id, err := rt.db.CreateUser(input.Username, input.PhotoProfile)
	if err != nil {
		http.Error(w, "Error creating user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	user := UserResponse{
		Id:           id,
		Username:     input.Username,
		PhotoProfile: input.PhotoProfile,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(user); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) getUsers(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	username := r.URL.Query().Get("username")
	var users []database.User
	var err error
	if username != "" {
		users, err = rt.db.GetUsersByUsername(username)

	} else {
		users, err = rt.db.GetUsers()
	}
	if err != nil {
		http.Error(w, "Error fetching users: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}

}

func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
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
	var u User
	u, err = rt.db.SetMyUserName(id, input.Username)
	if err != nil {
		http.Error(w, "Error changing username: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(u); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) setMyPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	var input struct {
		PhotoProfile string `json:"photo"`
	}
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	if err = validatePhoto(input.PhotoProfile); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var u User
	u, err = rt.db.SetMyPhoto(id, input.PhotoProfile)
	if err != nil {
		http.Error(w, "Error changing profile photo: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(u); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}

}
