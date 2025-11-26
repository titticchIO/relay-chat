package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/titticchIO/relay-chat/service/database"
	"github.com/julienschmidt/httprouter"
)

type messSent struct {
	Message string   `json:"message"`
	Media   []string `json:"media"`
}

func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	cidString := ps.ByName("conversationId")
	cid, _ := strconv.Atoi(cidString)
	var mess messSent
	err := json.NewDecoder(r.Body).Decode(&mess)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	var m database.Message
	m, err = rt.db.SendMessage(cid, mess.Message, mess.Media)
	if err != nil {
		http.Error(w, "Error sending message: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(m)
}
