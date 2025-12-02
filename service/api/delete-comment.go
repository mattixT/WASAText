package api

import (
	"net/http"
	"database/sql"
	"regexp"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// uncommentMessage handles DELETE /messages/:messageId/reactions/:reactionId
func (rt *_router) uncommentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// extract userID, messageID and reactionID
	userID := GetUserID(r)
	messageID := ps.ByName("messageId")
	reactionID := ps.ByName("reactionId")

	// different validations
	if messageID == "" || reactionID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	validMsg := regexp.MustCompile(`^m_[A-Za-z0-9]{2,24}$`)
	validReact := regexp.MustCompile(`^r_[A-Za-z0-9]{2,24}$`)
	if !validMsg.MatchString(messageID) || !validReact.MatchString(reactionID) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// call database method to remove the reaction
	err := rt.db.RemoveReaction(messageID, reactionID, userID)
	if err != nil {
        if err == sql.ErrNoRows {
            http.Error(w, "Reaction not found or not owned by the user", http.StatusNotFound)
            return
        }
        ctx.Logger.WithError(err).Error("uncommentMessage: db error")
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }

	// return 204 No Content on success
	w.WriteHeader(http.StatusNoContent)
}