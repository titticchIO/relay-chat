package api

import (
	"net/http"
	"os"
)

type noDirListingFS struct {
	fs http.FileSystem
}

func (n noDirListingFS) Open(name string) (http.File, error) {
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	stat, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if stat.IsDir() {
		_ = f.Close()
		return nil, os.ErrNotExist
	}
	return f, nil
}

// Handler returns an instance of httprouter.Router that handle APIs registered here
func (rt *_router) Handler() http.Handler {
	// Register routes
	// rt.router.POST("/users", rt.wrap(rt.createUser))
	rt.router.GET("/users", rt.wrap(rt.getUsers))
	rt.router.GET("/me/conversations/:conversationId/messages", rt.wrap(rt.getConversation))
	rt.router.GET("/me/conversations", rt.wrap(rt.getMyConversations))
	rt.router.POST("/me/conversations/:conversationId/messages", rt.wrap(rt.sendMessage))
	rt.router.POST("/me/conversations", rt.wrap(rt.newConversation))
	rt.router.PUT("/me/username", rt.wrap(rt.setMyUserName))
	rt.router.PUT("/me/profile_photo", rt.wrap(rt.setMyPhoto))
	rt.router.DELETE("/me/conversations/:conversationId/members/me", rt.wrap(rt.leaveGroup))
	rt.router.PUT("/me/conversations/:conversationId/group_name", rt.wrap(rt.setGroupName))
	rt.router.POST("/me/conversations/:conversationId/members", rt.wrap(rt.addToGroup))
	rt.router.POST("/me/messages/:messageId/comments", rt.wrap(rt.commentMessage))
	rt.router.DELETE("/me/messages/:messageId", rt.wrap(rt.deleteMessage))
	rt.router.POST("/me/messages/:messageId/forward", rt.wrap(rt.forwardMessage))
	rt.router.DELETE("/me/messages/:messageId/comments/:commentId", rt.wrap(rt.deleteComment))
	rt.router.PUT("/me/conversations/:conversationId/group_photo", rt.wrap(rt.setGroupPhoto))
	rt.router.GET("/me/messages/:messageId/comments", rt.wrap(rt.seeReactions))
	rt.router.POST("/me/messages/:messageId/reply", rt.wrap(rt.replyMessage))
	rt.router.POST("/session/login", rt.wrap(rt.doLogin))
	// Special routes
	rt.router.ServeFiles("/storage/*filepath", noDirListingFS{fs: http.Dir("storage")})
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
