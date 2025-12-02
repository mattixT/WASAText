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
	rt.router.PUT("/me/name", rt.wrap(rt.setMyUserName))
	rt.router.PUT("/me/photo", rt.wrap(rt.setMyPhoto))
	rt.router.GET("/users", rt.wrap(rt.searchUsers))
	rt.router.GET("/conversations", rt.wrap(rt.getMyConversations))
	rt.router.GET("/conversations/:conversationId", rt.wrap(rt.getConversation))
	rt.router.POST("/conversations/:conversationId/messages", rt.wrap(rt.sendMessage))
	rt.router.POST("/messages/:messageId/forward", rt.wrap(rt.forwardMessage))
	// -------------------------
	rt.router.GET("/liveness", rt.liveness)

	return rt.router
}
