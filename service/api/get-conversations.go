package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// getMyConversations handles GET /conversations?pageToken=&pageSize=
func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// autentication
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

	// pagination
	pageSize := 20
	if ps := r.URL.Query().Get("pageSize"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil {
			pageSize = v
		}
	}

	// min and max number of conversations showed
	if pageSize < 1 {
		pageSize = 1
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := 0
	if pt := r.URL.Query().Get("pageToken"); pt != "" {
		if v, err := strconv.Atoi(pt); err == nil {
			offset = v
		}
	}

	// Fetch conversations from the database
	convs, err := rt.db.ListConversations(userID, pageSize, offset)
	if err != nil {
		ctx.Logger.WithError(err).Error("getMyConversations: db error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Response
	resp := map[string]interface{}{"conversations": convs}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
