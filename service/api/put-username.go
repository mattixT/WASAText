package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
	"github.com/mattixT/WASAText/service/api/reqcontext"
)

// setMyUserName manages PUT /me/name
func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// authentication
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

	// body parsing
	type SetNameReq struct {
		Name string `json:"name"`
	}

	// decode request body
	var req SetNameReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// validation
	validName := regexp.MustCompile(`^[A-Za-z0-9_]{3,16}$`)
	if !validName.MatchString(req.Name) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// check if the requested username is already in use by another user.
	if idOwner, err := rt.db.GetUserIDByName(req.Name); err == nil {
		if idOwner != userID {
			// name belongs to someone else
			http.Error(w, "Username already in use", http.StatusConflict)
			return
		}
	} else {
		if !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger.WithError(err).Error("SetUserName: checking existing username")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

	// update DB with new name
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

	// set updated user
	user, err := rt.db.GetUser(userID)
	if err != nil {
		// user not found, impossible to change username
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		ctx.Logger.WithError(err).Error("SetUserName: get user error")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}
