package api

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/titticchIO/relay-chat/service/database"
)

var imageBaseURL = strings.TrimRight(os.Getenv("API_PUBLIC_URL"), "/")

func setImageBaseURL(base string) {
	trimmed := strings.TrimRight(strings.TrimSpace(base), "/")
	if trimmed != "" {
		imageBaseURL = trimmed
	}
}

type UserInput struct {
	Username     string `json:"username"`
	PhotoProfile string `json:"photoProfile"`
}

type ImageURI struct {
	Image string `json:"image"`
}

type UserResponse struct {
	Id           int       `json:"id"`
	Username     string    `json:"username"`
	PhotoProfile *ImageURI `json:"photoProfile,omitempty"`
}

type usersListResponse struct {
	Users []UserResponse `json:"users"`
}

type conversationsListResponse struct {
	ConversationsPreview []ConversationPreviewResponse `json:"conversationsPreview"`
}

type NewConversation struct {
	Type       string `json:"type"`
	UserIds    []int  `json:"userIds"`
	GroupName  string `json:"groupName,omitempty"`
	GroupPhoto string `json:"groupPhoto,omitempty"`
}

type MessageResponse struct {
	Id             int                   `json:"id"`
	Message        string                `json:"message,omitempty"`
	Media          []ImageURI            `json:"media,omitempty"`
	Reply          *ReplyPreviewResponse `json:"reply,omitempty"`
	ReactionsCount int                   `json:"reactionsCount"`
	IsForwarded    bool                  `json:"isForwarded"`
	IsRead         bool                  `json:"isRead"`
	Timestamp      time.Time             `json:"timestamp"`
	Sender         UserResponse          `json:"sender"`
}

type ReplyPreviewResponse struct {
	Id      int           `json:"id"`
	Message string        `json:"message,omitempty"`
	Media   []ImageURI    `json:"media,omitempty"`
	Sender  *UserResponse `json:"sender,omitempty"`
}

type PrivateConversationResponse struct {
	Id           int               `json:"id"`
	Messages     []MessageResponse `json:"messages,omitempty"`
	Type         string            `json:"type"`
	Participants []UserResponse    `json:"participants"`
}

type GroupConversationResponse struct {
	Id         int               `json:"id"`
	Messages   []MessageResponse `json:"messages,omitempty"`
	Type       string            `json:"type"`
	GroupName  string            `json:"groupName"`
	GroupPhoto *ImageURI         `json:"groupPhoto,omitempty"`
	Members    []UserResponse    `json:"members"`
}

type ConversationPreviewResponse struct {
	Id                int        `json:"id"`
	LastMessage       string     `json:"lastMessage,omitempty"`
	LastSender        string     `json:"lastSender,omitempty"`
	ConversationPhoto *ImageURI  `json:"conversationPhoto,omitempty"`
	Name              string     `json:"name"`
	Timestamp         *time.Time `json:"timestamp,omitempty"`
}

type CommentResponse struct {
	Id        int    `json:"id"`
	Emoticon  string `json:"emoticon"`
	MessageID int    `json:"messageId"`
	User      int    `json:"user"`
	Username  string `json:"username"`
}

type ForwardedMessageItemResponse struct {
	ConversationID int `json:"conversationId"`
	MessageID      int `json:"messageId"`
}

type forwardedMessagesResponse struct {
	ForwardedMessages []ForwardedMessageItemResponse `json:"forwardedMessages"`
}

type commentsListResponse struct {
	Comments []CommentResponse `json:"comments"`
}

type LoginResponse struct {
	UserResponse
	Token string `json:"token"`
}

func toImageURL(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/storage/") {
		path = "/storage/" + strings.TrimPrefix(path, "/")
	}
	if imageBaseURL == "" {
		return path
	}
	return imageBaseURL + path
}

func mapUserResponse(u database.User) UserResponse {
	resp := UserResponse{
		Id:       u.Id,
		Username: u.Username,
	}
	if u.PhotoProfile != "" {
		resp.PhotoProfile = &ImageURI{
			Image: toImageURL(u.PhotoProfile),
		}
	}
	return resp
}

func mapUsersResponse(users []database.User) []UserResponse {
	out := make([]UserResponse, 0, len(users))
	for _, u := range users {
		out = append(out, mapUserResponse(u))
	}
	return out
}

func mapReplyPreviewResponse(replyID int, messagesByID map[int]database.Message) *ReplyPreviewResponse {
	if replyID == 0 {
		return nil
	}

	preview := &ReplyPreviewResponse{
		Id: replyID,
	}

	repliedMessage, ok := messagesByID[replyID]
	if !ok {
		return preview
	}

	preview.Message = repliedMessage.Message
	if repliedMessage.Media != "" {
		preview.Media = []ImageURI{{Image: toImageURL(repliedMessage.Media)}}
	}
	sender := mapUserResponse(repliedMessage.Sender)
	preview.Sender = &sender
	return preview
}

func mapMessageResponseWithReplyLookup(m database.Message, messagesByID map[int]database.Message) MessageResponse {
	resp := MessageResponse{
		Id:             m.Id,
		Message:        m.Message,
		Timestamp:      m.Timestamp,
		Reply:          mapReplyPreviewResponse(m.Replied_to, messagesByID),
		ReactionsCount: m.ReactionsCount,
		IsForwarded:    m.Is_forwarded,
		IsRead:         m.IsRead,
		Sender:         mapUserResponse(m.Sender),
	}
	if m.Media != "" {
		resp.Media = []ImageURI{{Image: toImageURL(m.Media)}}
	}
	return resp
}

func mapMessageResponse(m database.Message) MessageResponse {
	return mapMessageResponseWithReplyLookup(m, map[int]database.Message{})
}

func mapMessagesResponse(messages []database.Message) []MessageResponse {
	messagesByID := make(map[int]database.Message, len(messages))
	for _, m := range messages {
		messagesByID[m.Id] = m
	}

	out := make([]MessageResponse, 0, len(messages))
	for _, m := range messages {
		out = append(out, mapMessageResponseWithReplyLookup(m, messagesByID))
	}
	return out
}

func mapPrivateConversationFromConversation(c database.Conversation) PrivateConversationResponse {
	return PrivateConversationResponse{
		Id:           c.Id,
		Messages:     mapMessagesResponse(c.Messages),
		Type:         c.Type,
		Participants: mapUsersResponse(c.Participants),
	}
}

func mapGroupConversationFromConversation(c database.Conversation) GroupConversationResponse {
	resp := GroupConversationResponse{
		Id:        c.Id,
		Messages:  mapMessagesResponse(c.Messages),
		Type:      c.Type,
		GroupName: c.GroupName,
		Members:   mapUsersResponse(c.Participants),
	}
	if c.GroupPhoto != "" {
		resp.GroupPhoto = &ImageURI{
			Image: toImageURL(c.GroupPhoto),
		}
	}
	return resp
}

func mapPrivateConversationResponse(c database.PrivateConversation) PrivateConversationResponse {
	return PrivateConversationResponse{
		Id:           c.Id,
		Messages:     mapMessagesResponse(c.Messages),
		Type:         c.TypeC,
		Participants: mapUsersResponse(c.Participants),
	}
}

func mapGroupConversationResponse(c database.GroupConversation) GroupConversationResponse {
	resp := GroupConversationResponse{
		Id:        c.Id,
		Messages:  mapMessagesResponse(c.Messages),
		Type:      c.TypeC,
		GroupName: c.GroupName,
		Members:   mapUsersResponse(c.Participants),
	}
	if c.GroupPhoto != "" {
		resp.GroupPhoto = &ImageURI{
			Image: toImageURL(c.GroupPhoto),
		}
	}
	return resp
}

func mapConversationPreviewResponse(c database.ConversationPreview) ConversationPreviewResponse {
	resp := ConversationPreviewResponse{
		Id:          c.Id,
		LastMessage: c.LastMessage,
		LastSender:  c.LastSender,
		Name:        c.Name,
	}
	if !c.Timestamp.IsZero() {
		ts := c.Timestamp
		resp.Timestamp = &ts
	}
	if c.ConversationPhoto != "" {
		resp.ConversationPhoto = &ImageURI{
			Image: toImageURL(c.ConversationPhoto),
		}
	}
	return resp
}

func mapConversationsPreviewResponse(conversations []database.ConversationPreview) []ConversationPreviewResponse {
	out := make([]ConversationPreviewResponse, 0, len(conversations))
	for _, c := range conversations {
		out = append(out, mapConversationPreviewResponse(c))
	}
	return out
}

func mapCommentResponse(c database.Comment) CommentResponse {
	return CommentResponse{
		Id:        c.Id,
		Emoticon:  c.Emoticon,
		MessageID: c.Message,
		User:      c.User,
		Username:  c.Username,
	}
}

func mapCommentsResponse(comments []database.Comment) []CommentResponse {
	out := make([]CommentResponse, 0, len(comments))
	for _, c := range comments {
		out = append(out, mapCommentResponse(c))
	}
	return out
}

func mapLoginResponse(u database.User) LoginResponse {
	return LoginResponse{
		UserResponse: mapUserResponse(u),
		Token:        strconv.Itoa(u.Id),
	}
}

func mapForwardedMessageResponse(f database.ForwardedMessage) forwardedMessagesResponse {
	out := make([]ForwardedMessageItemResponse, 0, len(f.Items))
	for _, item := range f.Items {
		out = append(out, ForwardedMessageItemResponse{
			ConversationID: item.ConversationID,
			MessageID:      item.MessageID,
		})
	}
	return forwardedMessagesResponse{
		ForwardedMessages: out,
	}
}
