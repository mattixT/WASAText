package api

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// deleteMessage handles DELETE /messages/:messageId
func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	messageID := ps.ByName("messageId")
	if messageID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// validate message ID format m_<alnum>
	validMsg := regexp.MustCompile(`^m_[A-Za-z0-9]{2,24}$`)
	if !validMsg.MatchString(messageID) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := rt.db.DeleteMessage(messageID, GetUserID(r)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Message not found or not owned by the user", http.StatusNotFound)
			return
		}
		ctx.Logger.WithError(err).Error("deleteMessage: db error")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
