package api

import (
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"github.com/titticchIO/relay-chat/service/api/reqcontext"
	"github.com/titticchIO/relay-chat/service/database"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "getConversation").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "getConversation", r, rw.statusCode) }()

	authId, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	idString := ps.ByName("conversationId")
	id, err := strconv.Atoi(idString)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid conversationId", http.StatusBadRequest)
		return
	}
	var c database.Conversation
	c, err = rt.db.GetConversation(authId, id)
	if err != nil {
		switch {
		case errors.Is(err, database.ErrConversationNotFound):
			http.Error(w, "Error fetching conversation: "+err.Error(), http.StatusNotFound)
		case errors.Is(err, database.ErrConversationForbidden):
			http.Error(w, "Forbidden - You are not a participant of this conversation", http.StatusForbidden)
		default:
			http.Error(w, "Error fetching conversation: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	switch c.Type {
	case ConversationTypePrivate:
		pc := mapPrivateConversationFromConversation(c)
		if err = json.NewEncoder(w).Encode(pc); err != nil {
			http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
			return
		}

	case ConversationTypeGroup:
		gc := mapGroupConversationFromConversation(c)
		if err = json.NewEncoder(w).Encode(gc); err != nil {
			http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
			return
		}

	default:
		http.Error(w, "Error fetching conversation: unsupported conversation type", http.StatusInternalServerError)
		return
	}
}

func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "sendMessage").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "sendMessage", r, rw.statusCode) }()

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
	contentType := r.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "multipart/form-data") {
		http.Error(w, "content type must be multipart/form-data", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err = r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "invalid multipart payload or file too large", http.StatusBadRequest)
		return
	}

	mess := sanitizeMessage(r.FormValue("message"))
	var file multipart.File
	var ext string
	fileProvided := false

	f, _, ferr := r.FormFile("photo")
	switch {
	case ferr == nil:
		file = f
		fileProvided = true
		sniff := make([]byte, 512)
		n, readErr := io.ReadFull(file, sniff)
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
			file.Close()
			http.Error(w, "cannot read uploaded file", http.StatusBadRequest)
			return
		}
		detectedType := http.DetectContentType(sniff[:n])
		var ok bool
		ext, ok = allowedImageContentTypes[detectedType]
		if !ok {
			file.Close()
			http.Error(w, "unsupported image format (must be JPEG, PNG, GIF, or WebP)", http.StatusBadRequest)
			return
		}
		if _, err = file.Seek(0, io.SeekStart); err != nil {
			file.Close()
			http.Error(w, "cannot rewind uploaded file", http.StatusBadRequest)
			return
		}
	case errors.Is(ferr, http.ErrMissingFile):
		// photo opzionale
	default:
		http.Error(w, "invalid photo field", http.StatusBadRequest)
		return
	}

	if mess == "" && !fileProvided {
		http.Error(w, "at least one of message or media required", http.StatusBadRequest)
		return
	}

	if fileProvided {
		defer file.Close()
	}

	var m database.Message
	m, err = rt.db.SendMessage(cid, mess, file, ext, id)
	if err != nil {
		http.Error(w, "Error sending message: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err = json.NewEncoder(w).Encode(mapMessageResponse(m)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "commentMessage").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "commentMessage", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, err := strconv.Atoi(midString)
	if err != nil || mId <= 0 {
		http.Error(w, "Invalid messageId", http.StatusBadRequest)
		return
	}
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
	if err = json.NewEncoder(w).Encode(mapCommentResponse(comm)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}

}

func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "deleteMessage").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "deleteMessage", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, err := strconv.Atoi(midString)
	if err != nil || mId <= 0 {
		http.Error(w, "Invalid messageId", http.StatusBadRequest)
		return
	}
	err = rt.db.DeleteMessage(id, mId)
	if err != nil {
		http.Error(w, "Error deleting message: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "forwardMessage").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "forwardMessage", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, err := strconv.Atoi(midString)
	if err != nil || mId <= 0 {
		http.Error(w, "Invalid messageId", http.StatusBadRequest)
		return
	}
	var input struct {
		ConversationIds []int `json:"conversationIds"`
	}
	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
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
	if err = json.NewEncoder(w).Encode(mapForwardedMessageResponse(fm)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) deleteComment(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "deleteComment").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "deleteComment", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, err := strconv.Atoi(midString)
	if err != nil || mId <= 0 {
		http.Error(w, "Invalid messageId", http.StatusBadRequest)
		return
	}
	comIdString := ps.ByName("commentId")
	comId, err := strconv.Atoi(comIdString)
	if err != nil || comId <= 0 {
		http.Error(w, "Invalid commentId", http.StatusBadRequest)
		return
	}
	err = rt.db.DeleteComment(id, comId, mId)
	if err != nil {
		http.Error(w, "Error deleting comment: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt *_router) seeReactions(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "seeReactions").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "seeReactions", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, err := strconv.Atoi(midString)
	if err != nil || mId <= 0 {
		http.Error(w, "Invalid messageId", http.StatusBadRequest)
		return
	}
	reactions, err2 := rt.db.SeeReactions(id, mId)
	if err2 != nil {
		http.Error(w, "Error getting reactions: "+err2.Error(), http.StatusInternalServerError)
		return
	}
	resp := commentsListResponse{
		Comments: mapCommentsResponse(reactions),
	}
	w.Header().Set("Content-Type", "application/json")
	if err2 = json.NewEncoder(w).Encode(resp); err2 != nil {
		http.Error(w, "Error encoding response: "+err2.Error(), http.StatusInternalServerError)
		return
	}
}

func (rt *_router) replyMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	ctx.Logger.WithField("handler", "replyMessage").WithField("method", r.Method).WithField("path", r.URL.Path).Info("handling request")
	rw := rt.trackHandlerResponse(w)
	w = rw
	defer func() { rt.logHandlerExit(ctx, "replyMessage", r, rw.statusCode) }()

	id, err := GetAuthenticatedId(r)
	if err != nil {
		http.Error(w, "Unauthorized - Bearer token missing", http.StatusUnauthorized)
		return
	}
	midString := ps.ByName("messageId")
	mId, err := strconv.Atoi(midString)
	if err != nil || mId <= 0 {
		http.Error(w, "Invalid messageId", http.StatusBadRequest)
		return
	}
	contentType := r.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "multipart/form-data") {
		http.Error(w, "content type must be multipart/form-data", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err = r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "invalid multipart payload or file too large", http.StatusBadRequest)
		return
	}

	mess := sanitizeMessage(r.FormValue("message"))
	var file multipart.File
	var ext string
	fileProvided := false

	f, _, ferr := r.FormFile("photo")
	switch {
	case ferr == nil:
		file = f
		fileProvided = true
		sniff := make([]byte, 512)
		n, readErr := io.ReadFull(file, sniff)
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
			file.Close()
			http.Error(w, "cannot read uploaded file", http.StatusBadRequest)
			return
		}
		detectedType := http.DetectContentType(sniff[:n])
		var ok bool
		ext, ok = allowedImageContentTypes[detectedType]
		if !ok {
			file.Close()
			http.Error(w, "unsupported image format (must be JPEG, PNG, GIF, or WebP)", http.StatusBadRequest)
			return
		}
		if _, err = file.Seek(0, io.SeekStart); err != nil {
			file.Close()
			http.Error(w, "cannot rewind uploaded file", http.StatusBadRequest)
			return
		}
	case errors.Is(ferr, http.ErrMissingFile):
		// photo opzionale
	default:
		http.Error(w, "invalid photo field", http.StatusBadRequest)
		return
	}

	if mess == "" && !fileProvided {
		http.Error(w, "at least one of message or media required", http.StatusBadRequest)
		return
	}

	if fileProvided {
		defer file.Close()
	}

	var m database.Message
	m, err = rt.db.ReplyMessage(id, mId, mess, file, ext)
	if err != nil {
		http.Error(w, "Error sending message: "+err.Error(), http.StatusInternalServerError)
		return
	}
	replyLookup := map[int]database.Message{}
	if m.Replied_to != 0 {
		repliedMsg, rerr := rt.db.GetMessageByID(m.Replied_to)
		if rerr != nil {
			http.Error(w, "Error loading replied message: "+rerr.Error(), http.StatusInternalServerError)
			return
		}
		replyLookup[repliedMsg.Id] = repliedMsg
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(mapMessageResponseWithReplyLookup(m, replyLookup)); err != nil {
		http.Error(w, "Error encoding response: "+err.Error(), http.StatusInternalServerError)
		return
	}

}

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
