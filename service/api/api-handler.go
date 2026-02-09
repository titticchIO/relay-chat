package api

import (
	"net/http"
)

// Handler returns an instance of httprouter.Router that handle APIs registered here
func (rt *_router) Handler() http.Handler {
	// Register routes
	// rt.router.POST("/users", rt.wrap(rt.createUser))
	rt.router.GET("/users", rt.getUsers)
	rt.router.GET("/me/conversations/:conversationId/messages", rt.getConversation)
	rt.router.GET("/me/conversations", rt.getMyConversations)
	rt.router.POST("/me/conversations/:conversationId/messages", rt.sendMessage)
	rt.router.POST("/me/conversations", rt.newConversation)
	rt.router.PUT("/me/username", rt.wrap(rt.setMyUserName))
	rt.router.PUT("/me/profile_photo", rt.setMyPhoto)
	rt.router.DELETE("/me/conversations/:conversationId/members/me", rt.leaveGroup)
	rt.router.PUT("/me/conversations/:conversationId/group_name", rt.setGroupName)
	rt.router.POST("/me/conversations/:conversationId/members", rt.addToGroup)
	rt.router.POST("/me/messages/:messageId/comments", rt.commentMessage)
	rt.router.DELETE("/me/messages/:messageId", rt.deleteMessage)
	rt.router.POST("/me/messages/:messageId/forward", rt.forwardMessage)
	rt.router.DELETE("/me/messages/:messageId/comments/:commentId", rt.deleteComment)
	rt.router.PUT("/me/conversations/:conversationId/group_photo", rt.setGroupPhoto)
	rt.router.GET("/me/messages/:messageId/comments", rt.seeReactions)
	rt.router.POST("/me/messages/:messageId/reply", rt.replyMessage)
	rt.router.POST("/session/login", rt.doLogin)
	// Special routes
	rt.router.ServeFiles("/storage/*filepath", http.Dir("storage"))
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
