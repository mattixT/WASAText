package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// getConversation handles GET /conversations/:conversationId
func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// get conversation ID from path
	convID := ps.ByName("conversationId")
	if convID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// limit the number of messages returned
	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if lv, err := strconv.Atoi(l); err == nil {
			limit = lv
		}
	}
	if limit < 1 {
		limit = 1
	} else if limit > 200 {
		limit = 200
	}

	// before param (optional)
	var beforePtr *time.Time
	if b := r.URL.Query().Get("before"); b != "" {
		if t, err := time.Parse(time.RFC3339, b); err == nil {
			beforePtr = &t
		} else {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}

	// fetch messages from the database
	msgs, err := rt.db.ListMessages(convID, GetUserID(r), limit, beforePtr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Conversation not found or access denied", http.StatusNotFound)
			return
		}
		ctx.Logger.WithError(err).Error("getConversation: db error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// mark messages as read
	if err := rt.db.MarkConversationMessagesAsRead(convID, GetUserID(r)); err != nil {
		ctx.Logger.WithError(err).Warn("getConversation: failed to mark messages as read")
	}

	// response
	resp := map[string]interface{}{"messages": msgs}
	// if conversation has become empty, also clear its preview metadata
	if len(msgs) == 0 {
		// attempt best-effort cleanup; ignore errors to avoid blocking response
		_ = rt.db.ClearConversationPreview(convID)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
