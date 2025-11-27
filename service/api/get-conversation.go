package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// getConversation handles GET /conversations/:conversationId
func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// Auth
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	userID, err := strconv.Atoi(tokenString)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	convID := ps.ByName("conversationId")
	if convID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Limit
	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if lv, err := strconv.Atoi(l); err == nil {
			limit = lv
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 200 {
		limit = 200
	}

	// before param (RFC3339)
	var beforePtr *time.Time
	if b := r.URL.Query().Get("before"); b != "" {
		if t, err := time.Parse(time.RFC3339, b); err == nil {
			beforePtr = &t
		} else {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}

	msgs, err := rt.db.ListMessages(convID, userID, limit, beforePtr)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Conversation not found or access denied", http.StatusNotFound)
			return
		}
		ctx.Logger.WithError(err).Error("getConversation: db error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{"messages": msgs}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
