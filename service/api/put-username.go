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
	// autentication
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
	// Decode request body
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

	// Check if the requested username is already in use by another user.
	if idOwner, err := rt.db.GetUserIDByName(req.Name); err == nil {
		if idOwner != userID {
			// Name belongs to someone else
			http.Error(w, "Username already in use", http.StatusConflict)
			return
		}
	} else {
		if !errors.Is(err, sql.ErrNoRows) {
			ctx.Logger.WithError(err).Error("SetUserName: checking existing username")
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		// err == sql.ErrNoRows -> no existing user with that name, proceed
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
		// If the user was not found, return 404 Not Found.
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		ctx.Logger.WithError(err).Error("SetUserName: get user error")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}
