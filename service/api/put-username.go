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

// setMyUserName manages PUT /me/name
func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// Get user Id from the token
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

	// Body parsing
	type SetNameReq struct {
		Name string `json:"name"`
	}
	var req SetNameReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Validation
	validName := regexp.MustCompile(`^[A-Za-z0-9_]{3,16}$`)
	if !validName.MatchString(req.Name) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Update DB
	err = rt.db.SetUserName(userID, req.Name)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "constraint") {
			w.WriteHeader(http.StatusConflict)
			return
		}
		ctx.Logger.WithError(err).Error("SetUserName: db error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Get updated user
	user, err := rt.db.GetUser(userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("SetUserName: get user error")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
