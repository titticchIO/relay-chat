package api

import (
	"net/http"
)

// Handler returns an instance of httprouter.Router that handle APIs registered here
func (rt *_router) Handler() http.Handler {
	// Register routes
	// rt.router.GET("/", rt.getHelloWorld)
	// rt.router.GET("/context", rt.wrap(rt.getContextReply))
	rt.router.POST("/users", rt.createUser)
	rt.router.GET("/users", rt.getUsers)
	rt.router.GET("/me/conversations/:conversationId/messages", rt.getConversation)
	rt.router.GET("/me/conversations", rt.getMyConversations)
	rt.router.POST("/me/conversations/:conversationId/messages", rt.sendMessage)
	rt.router.POST("/me/conversations", rt.newConversation)
	rt.router.PUT("/me/username", rt.setMyUserName)
	rt.router.PUT("/me/profile_photo", rt.setMyPhoto)
	rt.router.DELETE("/me/conversations/:conversationId/leave", rt.leaveGroup)
	rt.router.PUT("/me/conversations/:conversationId/group_name", rt.setGroupName)
	rt.router.PUT("/me/conversations/:conversationId/members", rt.addToGroup)
	rt.router.POST("/me/messages/:messageId/comment", rt.commentMessage)
	rt.router.DELETE("/me/messages/:messageId", rt.deleteMessage)
	rt.router.POST("/me/messages/:messageId/forward", rt.forwardMessage)
	// Special routes
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
