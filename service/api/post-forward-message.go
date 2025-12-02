package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// forwardMessage handles POST /messages/:messageId/forward
func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// authentication
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	userIDStr := strings.TrimPrefix(authHeader, "Bearer ")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// extract messageId from path parameters
	messageID := ps.ByName("messageId")
	if messageID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// parse JSON body to get targetConversationId
	var reqBody struct {
		TargetConversationId string `json:"targetConversationId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// validate targetConversationId format as "c_<number>"
	if reqBody.TargetConversationId == "" || !strings.HasPrefix(reqBody.TargetConversationId, "c_") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// call database method to forward the message
	forwardedMsg, err := rt.db.ForwardMessage(messageID, reqBody.TargetConversationId, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			// Message not found, or user doesn't have access to source/target conversation
			w.WriteHeader(http.StatusNotFound)
			return
		}
		// Internal server error
		ctx.Logger.WithError(err).Error("error forwarding message")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// return 201 Created with the new forwarded message
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(forwardedMsg)
}
