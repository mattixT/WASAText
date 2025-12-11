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

// getConversationMessages handles GET /conversations/:conversationId/messages
func (rt *_router) getConversationMessages(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// get conversation id from path params
	convID := ps.ByName("conversationId")
	if convID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// limit query param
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

	// fetch messages from the database using authenticated user id
	msgs, err := rt.db.ListMessages(convID, GetUserID(r), limit, beforePtr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Conversation not found or access denied", http.StatusNotFound)
			return
		}
		ctx.Logger.WithError(err).Error("getConversationMessages: db error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// response
	resp := map[string]interface{}{"messages": msgs}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
