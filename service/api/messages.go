package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/titticchIO/relay-chat/service/database"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	authId, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	idString := ps.ByName("conversationId")
	id, _ := strconv.Atoi(idString)
	var c database.Conversation
	c, err = rt.db.GetConversation(id)
	if err != nil {
		http.Error(w, "Error fetching conversation: "+err.Error(), http.StatusInternalServerError)
		return
	}
	isParticipant := false
	for _, p := range c.Participants {
		if p.Id == authId {
			isParticipant = true
		}
	}
	if !isParticipant {
		http.Error(w, "Forbidden - You are not a participant of this conversation", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	switch c.Type {
	case ConversationTypePrivate:
		var pc privateConversation
		pc.Id = c.Id
		pc.Messages = c.Messages
		pc.TypeC = c.Type
		pc.Participants = c.Participants
		if err = json.NewEncoder(w).Encode(pc); err != nil {
			http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
			return
		}

	case ConversationTypeGroup:
		var gc groupConversation
		gc.Id = c.Id
		gc.Messages = c.Messages
		gc.TypeC = c.Type
		gc.GroupName = c.GroupName
		gc.GroupPhoto = c.GroupPhoto
		gc.Participants = c.Participants
		if err = json.NewEncoder(w).Encode(gc); err != nil {
			http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
			return
		}

	}
}

func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	cidString := ps.ByName("conversationId")
	cid, _ := strconv.Atoi(cidString)
	var mess messSent
	err = json.NewDecoder(r.Body).Decode(&mess)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err = mess.Validate(); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	var m database.Message
	m, err = rt.db.SendMessage(cid, mess.Message, mess.Media, id)
	if err != nil {
		http.Error(w, "Error sending message: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err = json.NewEncoder(w).Encode(m); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, _ := strconv.Atoi(midString)
	var input struct {
		Emoticon string `json:"emoticon"`
	}
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err = validateEmoji(input.Emoticon); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	comm, err := rt.db.CommentMessage(id, mId, input.Emoticon)
	if err != nil {
		http.Error(w, "Error commenting message: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(comm); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}

}

func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, _ := strconv.Atoi(midString)
	err = rt.db.DeleteMessage(id, mId)
	if err != nil {
		http.Error(w, "Error deleting message: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, _ := strconv.Atoi(midString)
	var input struct {
		ConversationIds []int `json:"conversationIds"`
	}
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusInternalServerError)
	}
	if err := validateConversationIDs(input.ConversationIds); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	fm, err := rt.db.ForwardMessage(id, mId, input.ConversationIds)
	if err != nil {
		http.Error(w, "Error forwarding message: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(fm); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) deleteComment(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, _ := strconv.Atoi(midString)
	comIdString := ps.ByName("commentId")
	comId, _ := strconv.Atoi(comIdString)
	err = rt.db.DeleteComment(id, comId, mId)
	if err != nil {
		http.Error(w, "Error deleting comment: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// func (rt *_router) replyMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
// 	id, err := GetAuthenticatedId(r)
// 	if err != nil {
// 		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
// 		return
// 	}
// 	midString := ps.ByName("messageId")
// 	mId, _ := strconv.Atoi(midString)

// 	var mess messSent
// 	err = json.NewDecoder(r.Body).Decode(&mess)
// 	if err != nil {
// 		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
// 		return
// 	}
// 	if err = mess.Validate(); err != nil {
// 		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
// 		return
// 	}
// }

// DA CAMBIARE FUNZIONI E COSE PERCHE' E' STATO AGGIUNTO REPLY_TO
