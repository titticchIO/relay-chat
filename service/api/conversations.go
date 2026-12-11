package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/titticchIO/relay-chat/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "getMyConversations").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "getMyConversations", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	conversations, err := rt.db.GetMyConversations(id)
	if err != nil {
		// Gestione errore Database
		http.Error(w, "Error fetching conversations: "+err.Error(), http.StatusInternalServerError)
		return
	}
	resp := conversationsListResponse{
		ConversationsPreview: mapConversationsPreviewResponse(conversations),
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}

}

const (
	ConversationTypePrivate = "private"
	ConversationTypeGroup   = "group"
)

func (rt *_router) newConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "newConversation").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "newConversation", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	var newConv NewConversation
	err = json.NewDecoder(r.Body).Decode(&newConv)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err = newConv.Validate(); err != nil {
		http.Error(w, "Invalid payload: "+err.Error(), http.StatusBadRequest)
		return
	}
	switch newConv.Type {
	case ConversationTypePrivate:
		newPriv, err := rt.db.NewPrivateConversation(id, newConv.UserIds[0])
		if err != nil {
			http.Error(w, "Error creating private conversation: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err = json.NewEncoder(w).Encode(mapPrivateConversationResponse(newPriv)); err != nil {
			http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
			return
		}

	case ConversationTypeGroup:
		newGroup, err := rt.db.NewGroupConversation(id, newConv.UserIds, newConv.GroupName, newConv.GroupPhoto)
		if err != nil {
			http.Error(w, "Error creating group conversation: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err = json.NewEncoder(w).Encode(mapGroupConversationResponse(newGroup)); err != nil {
			http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

}

func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "leaveGroup").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "leaveGroup", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	cidString := ps.ByName("conversationId")
	cid, err := strconv.Atoi(cidString)
	if err != nil || cid <= 0 {
		http.Error(w, "Invalid conversationId", http.StatusBadRequest)
		return
	}
	gc, err := rt.db.LeaveGroup(id, cid)
	if err != nil {
		http.Error(w, "Error leaving group: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(mapGroupConversationResponse(gc)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) setGroupName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "setGroupName").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "setGroupName", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	cidString := ps.ByName("conversationId")
	cid, err := strconv.Atoi(cidString)
	if err != nil || cid <= 0 {
		http.Error(w, "Invalid conversationId", http.StatusBadRequest)
		return
	}
	var input struct {
		Name string `json:"groupName"`
	}
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	err = validateGroupName(input.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	gc, err := rt.db.SetGroupName(id, cid, input.Name)
	if err != nil {
		http.Error(w, "Error changing name of the group: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(mapGroupConversationResponse(gc)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) addToGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "addToGroup").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "addToGroup", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	cidString := ps.ByName("conversationId")
	cid, err := strconv.Atoi(cidString)
	if err != nil || cid <= 0 {
		http.Error(w, "Invalid conversationId", http.StatusBadRequest)
		return
	}
	var input struct {
		UserIds []int `json:"userIds"`
	}
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	err = validateUserIds(input.UserIds)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	gc, err := rt.db.AddToGroup(id, cid, input.UserIds)
	if err != nil {
		http.Error(w, "Error adding members to the group: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(mapGroupConversationResponse(gc)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) setGroupPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "setGroupPhoto").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "setGroupPhoto", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	cidString := ps.ByName("conversationId")
	cid, err := strconv.Atoi(cidString)
	if err != nil || cid <= 0 {
		http.Error(w, "Invalid conversationId", http.StatusBadRequest)
		return
	}
	file, _, ext, err := parseAndValidateMultipartImage(w, r, "photo", 5<<20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()
	gc, err := rt.db.SetGroupPhoto(id, cid, file, ext)
	if err != nil {
		http.Error(w, "Error setting group photo: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(mapGroupConversationResponse(gc)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
