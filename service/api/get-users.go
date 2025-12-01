package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// searchUsers handles GET /users?q=...
func (rt *_router) searchUsers(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// autentication
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if _, err := strconv.Atoi(tokenString); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// get query param
	q := r.URL.Query().Get("q")
	if q == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// validate according to API: alphanumeric, underscores, 1-32 chars
	validQ := regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)
	if !validQ.MatchString(q) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// optional limit param
	limit := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if lv, err := strconv.Atoi(l); err == nil {
			limit = lv
		}
	}

	// search users in the database
	users, err := rt.db.SearchUsers(q, limit)
	if err != nil {
		ctx.Logger.WithError(err).Error("searchUsers: db error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// response
	resp := map[string]interface{}{"users": users}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
