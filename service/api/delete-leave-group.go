package api

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// leaveGroup handles DELETE /conversations/:conversationId/members/me
func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// get conversation ID from path
	convID := ps.ByName("conversationId")
	if convID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// leave group conversation
	if err := rt.db.LeaveGroup(convID, GetUserID(r)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Group not found or access denied", http.StatusNotFound)
			return
		}
		ctx.Logger.WithError(err).Error("leaveGroup: db error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// respond with 204 No Content
	w.WriteHeader(http.StatusNoContent)
}
