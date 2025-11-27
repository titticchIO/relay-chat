package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/titticchIO/relay-chat/service/database"
	"github.com/julienschmidt/httprouter"
)

type privateConversation struct {
	Id           int
	Messages     []database.Message
	TypeC        string
	Participants []database.UserInfo
}

type groupConversation struct {
	Id         int
	Messages   []database.Message
	TypeC      string
	GroupName  string
	GroupPhoto string
}

func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
	}
	c, err := rt.db.GetMyConversations(id)
	if err != nil {
		// Gestione errore Database
		http.Error(w, "Error fetching conversations: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)

}

func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	// var typeC ConversationType
	idString := ps.ByName("conversationId")
	id, _ := strconv.Atoi(idString)
	// forse da fare il controllo se l'id della conversation e'
	// collegato a quello dello user autenticato
	var c database.Conversation
	c, err := rt.db.GetConversation(id)
	if err != nil {
		http.Error(w, "Error fetching conversation: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch c.Type {
	case "private":
		var pc privateConversation
		pc.Id = c.Id
		pc.Messages = c.Messages
		pc.TypeC = c.Type
		pc.Participants = c.Participants
		json.NewEncoder(w).Encode(pc)
	case "group":
		var gc groupConversation
		gc.Id = c.Id
		gc.Messages = c.Messages
		gc.TypeC = c.Type
		gc.GroupName = c.GroupName
		gc.GroupPhoto = c.GroupPhoto
		json.NewEncoder(w).Encode(gc)
	}
}
