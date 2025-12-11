package api

import (
	"net/http"
)

// Handler returns an instance of httprouter.Router that handle APIs registered here
func (rt *_router) Handler() http.Handler {
	// Register routes
	rt.router.GET("/", rt.getHelloWorld)
	rt.router.GET("/context", rt.wrap(rt.getContextReply))

	// ---- SESSION (LOGIN) ----
	rt.router.POST("/session", rt.wrap(rt.doLogin))

	// ---- PROTECTED ROUTES ----
	rt.router.PUT("/me/name", rt.wrap(rt.AuthHandler(rt.setMyUserName)))
	rt.router.PUT("/me/photo", rt.wrap(rt.AuthHandler(rt.setMyPhoto)))
	rt.router.GET("/users", rt.wrap(rt.AuthHandler(rt.searchUsers)))
	rt.router.POST("/conversations", rt.wrap(rt.AuthHandler(rt.createConversation)))
	rt.router.GET("/conversations", rt.wrap(rt.AuthHandler(rt.getMyConversations)))
	rt.router.GET("/conversations/:conversationId", rt.wrap(rt.AuthHandler(rt.getConversation)))
	rt.router.GET("/conversations/:conversationId/messages", rt.wrap(rt.AuthHandler(rt.getConversationMessages)))
	rt.router.POST("/conversations/:conversationId/messages", rt.wrap(rt.AuthHandler(rt.sendMessage)))
	rt.router.PUT("/conversations/:conversationId/name", rt.wrap(rt.AuthHandler(rt.setGroupName)))
	rt.router.PUT("/conversations/:conversationId/photo", rt.wrap(rt.AuthHandler(rt.setGroupPhoto)))
	rt.router.GET("/conversations/:conversationId/group", rt.wrap(rt.AuthHandler(rt.getGroup)))
	rt.router.POST("/messages/:messageId/forward", rt.wrap(rt.AuthHandler(rt.forwardMessage)))
	rt.router.POST("/messages/:messageId/reactions", rt.wrap(rt.AuthHandler(rt.commentMessage)))
	rt.router.DELETE("/messages/:messageId/reactions/:reactionId", rt.wrap(rt.AuthHandler(rt.uncommentMessage)))
	rt.router.DELETE("/messages/:messageId", rt.wrap(rt.AuthHandler(rt.deleteMessage)))
	rt.router.POST("/conversations/:conversationId/members", rt.wrap(rt.AuthHandler(rt.addToGroup)))
	rt.router.DELETE("/conversations/:conversationId/members/me", rt.wrap(rt.AuthHandler(rt.leaveGroup)))
	// -------------------------
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
