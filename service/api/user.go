package api

import (
	"encoding/json"
	"net/http"

	"github.com/titticchIO/relay-chat/service/database"
	"github.com/julienschmidt/httprouter"
)

type UserInput struct {
	Username     string `json:"username"`
	PhotoProfile string `json:"photoProfile"`
}

type UserResponse struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	PhotoProfile string `json:"photoProfile"`
}

func (rt *_router) createUser(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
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
		ID:           id,
		Username:     input.Username,
		PhotoProfile: input.PhotoProfile,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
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
	json.NewEncoder(w).Encode(users)

}
