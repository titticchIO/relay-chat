package api

import "github.com/titticchIO/relay-chat/service/database"

type messSent struct {
	Message string   `json:"message"`
	Media   []string `json:"media"`
}

type UserInput struct {
	Username     string `json:"username"`
	PhotoProfile string `json:"photoProfile"`
}

type UserResponse = database.User

type NewConversation struct {
	Type       string
	UserIds    []int
	GroupName  string
	GroupPhoto string
}

type privateConversation = database.PrivateConversation
type groupConversation = database.GroupConversation
type User = database.User
type Comment = database.Comment
type ForwardedMessage = database.ForwardedMessage
