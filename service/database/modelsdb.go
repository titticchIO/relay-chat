package database

import "time"

type Message struct {
	Id             int
	Message        string
	Media          string
	Replied_to     int
	ReactionsCount int
	Is_forwarded   bool
	IsRead         bool
	Timestamp      time.Time
	Sender         User
}

// da fare una struct unica dove mettere tutti i campi poi nell'api conversations
// verranno create due struct diverse

type Conversation struct {
	Id           int
	Messages     []Message
	Type         string
	GroupName    string
	GroupPhoto   string
	Participants []User
}

type ConversationPreview struct {
	Id                int
	LastMessage       string
	LastSender        string
	ConversationPhoto string
	Name              string
	Timestamp         time.Time
}

type User struct {
	Id           int    `json:"id"`
	Username     string `json:"username"`
	PhotoProfile string `json:"photoProfile"`
}

type PrivateConversation struct {
	Id           int
	Messages     []Message
	TypeC        string
	Participants []User
}

type GroupConversation struct {
	Id           int
	Messages     []Message
	TypeC        string
	GroupName    string
	GroupPhoto   string
	Participants []User
}

type Comment struct {
	Id       int
	Emoticon string
	Message  int
	User     int
	Username string
}

type ForwardedMessage struct {
	Items []ForwardedMessageItem
}

type ForwardedMessageItem struct {
	ConversationID int
	MessageID      int
}
